package audio

import "math"

const (
	medianBufSize          = 3
	spreadHistorySize      = 5
	confirmToleranceCents  = 50.0
	pitchJumpResetCents    = 75.0
	centsPerOctave         = 1200.0
	centsPerSemitoneFactor = 100.0
)

type stabilityState uint8

const (
	stateSilent stabilityState = iota
	stateAttackOrUnstable
	stateLocked
	stateDecayHold
)

// StabilityConfig configures temporal smoothing, onset reset, decay hold, and hysteresis.
type StabilityConfig struct {
	MinConfidence           float64
	ConfirmHops             int
	OnsetJumpDB             float64
	DecayHoldHops           int
	MaxSpreadCents          float64
	BoundaryHysteresisCents float64
}

// DefaultStabilityConfig returns guitar-calibrated temporal stabilization defaults.
func DefaultStabilityConfig() StabilityConfig {
	return StabilityConfig{
		MinConfidence:           DefaultMinConfidence,
		ConfirmHops:             DefaultConfirmHops,
		OnsetJumpDB:             DefaultOnsetJumpDB,
		DecayHoldHops:           DefaultDecayHoldHops,
		MaxSpreadCents:          DefaultMaxSpreadCents,
		BoundaryHysteresisCents: DefaultHysteresisCents,
	}
}

// StabilityResult holds the temporally stabilized acoustic pitch state for one hop.
type StabilityResult struct {
	Locked      bool
	FrequencyHz float64
	Confidence  float64
	Stability   float64
}

// StabilityFilter smooths raw pitch estimates in continuous Hz space with zero heap allocations.
type StabilityFilter struct {
	cfg           StabilityConfig
	state         stabilityState
	hasPrevDB     bool
	prevDB        float64
	confirmCount  int
	lastConfirmHz float64
	decayCount    int
	lastLockedHz  float64
	lastConf      float64

	medianBuf   [medianBufSize]float64
	medianCount int
	medianIdx   int

	historyBuf   [spreadHistorySize]float64
	historyCount int
	historyIdx   int
}

// NewStabilityFilter constructs a StabilityFilter with fixed-size ring buffers.
func NewStabilityFilter(cfg StabilityConfig) *StabilityFilter {
	if cfg.MinConfidence <= 0 {
		cfg.MinConfidence = DefaultMinConfidence
	}
	if cfg.ConfirmHops < 1 {
		cfg.ConfirmHops = DefaultConfirmHops
	}
	if cfg.OnsetJumpDB <= 0 {
		cfg.OnsetJumpDB = DefaultOnsetJumpDB
	}
	if cfg.DecayHoldHops < 0 {
		cfg.DecayHoldHops = DefaultDecayHoldHops
	}
	if cfg.MaxSpreadCents <= 0 {
		cfg.MaxSpreadCents = DefaultMaxSpreadCents
	}
	if cfg.BoundaryHysteresisCents < 0 {
		cfg.BoundaryHysteresisCents = DefaultHysteresisCents
	}

	return &StabilityFilter{cfg: cfg}
}

// Reset clears all state and history buffers back to Silent.
func (s *StabilityFilter) Reset() {
	s.state = stateSilent
	s.hasPrevDB = false
	s.prevDB = 0
	s.clearTracking()
}

func (s *StabilityFilter) clearTracking() {
	s.confirmCount = 0
	s.lastConfirmHz = 0
	s.decayCount = 0
	s.lastLockedHz = 0
	s.lastConf = 0
	s.medianCount = 0
	s.medianIdx = 0
	s.historyCount = 0
	s.historyIdx = 0
}

// Process advances the stability state machine with one raw PitchEstimate and hop level.
func (s *StabilityFilter) Process(est PitchEstimate, db float64, gateOpen bool) StabilityResult {
	onsetJump := s.hasPrevDB && (db-s.prevDB >= s.cfg.OnsetJumpDB)
	s.prevDB = db
	s.hasPrevDB = true

	if !gateOpen {
		s.state = stateSilent
		s.clearTracking()
		return StabilityResult{}
	}

	valid := est.Voiced && est.Confidence >= s.cfg.MinConfidence && est.FrequencyHz > 0

	switch s.state {
	case stateSilent:
		s.state = stateAttackOrUnstable
		return s.handleAttack(est, valid)
	case stateAttackOrUnstable:
		return s.handleAttack(est, valid)
	case stateLocked:
		return s.handleLocked(est, valid, onsetJump)
	case stateDecayHold:
		return s.handleDecayHold(est, valid, onsetJump)
	}

	return StabilityResult{}
}

func (s *StabilityFilter) handleAttack(est PitchEstimate, valid bool) StabilityResult {
	if !valid {
		s.clearTracking()
		return StabilityResult{}
	}

	switch {
	case s.confirmCount == 0:
		s.confirmCount = 1
		s.lastConfirmHz = est.FrequencyHz
	case math.Abs(centsBetween(est.FrequencyHz, s.lastConfirmHz)) <= confirmToleranceCents:
		s.confirmCount++
		s.lastConfirmHz = est.FrequencyHz
	default:
		s.confirmCount = 1
		s.lastConfirmHz = est.FrequencyHz
		s.medianCount = 0
		s.medianIdx = 0
		s.historyCount = 0
		s.historyIdx = 0
	}

	s.pushMedian(est.FrequencyHz)
	s.pushHistory(est.FrequencyHz)

	if s.confirmCount < s.cfg.ConfirmHops {
		return StabilityResult{}
	}

	s.state = stateLocked
	s.decayCount = 0
	s.lastLockedHz = s.medianHz()
	s.lastConf = est.Confidence

	return StabilityResult{
		Locked:      true,
		FrequencyHz: s.lastLockedHz,
		Confidence:  s.lastConf,
		Stability:   s.computeStability(),
	}
}

func (s *StabilityFilter) handleLocked(est PitchEstimate, valid, onsetJump bool) StabilityResult {
	if onsetJump {
		s.clearTracking()
		s.state = stateAttackOrUnstable
		return s.handleAttack(est, valid)
	}

	if !valid {
		if s.cfg.DecayHoldHops == 0 {
			s.clearTracking()
			s.state = stateAttackOrUnstable
			return StabilityResult{}
		}
		s.state = stateDecayHold
		s.decayCount = 1
		return StabilityResult{
			Locked:      true,
			FrequencyHz: s.lastLockedHz,
			Confidence:  s.lastConf,
			Stability:   s.computeStability(),
		}
	}

	// Single-frame large jumps are smoothed by the 3-frame median first;
	// if repeated, the median follows cleanly and resets stability tracking.
	if math.Abs(centsBetween(est.FrequencyHz, s.lastLockedHz)) > pitchJumpResetCents {
		s.pushMedian(est.FrequencyHz)
		med := s.medianHz()
		if math.Abs(centsBetween(med, s.lastLockedHz)) > pitchJumpResetCents {
			s.clearTracking()
			s.state = stateAttackOrUnstable
			return s.handleAttack(est, valid)
		}
		return StabilityResult{
			Locked:      true,
			FrequencyHz: s.lastLockedHz,
			Confidence:  s.lastConf,
			Stability:   s.computeStability(),
		}
	}

	s.pushMedian(est.FrequencyHz)
	s.pushHistory(est.FrequencyHz)
	s.lastLockedHz = s.medianHz()
	s.lastConf = est.Confidence

	return StabilityResult{
		Locked:      true,
		FrequencyHz: s.lastLockedHz,
		Confidence:  s.lastConf,
		Stability:   s.computeStability(),
	}
}

func (s *StabilityFilter) handleDecayHold(est PitchEstimate, valid, onsetJump bool) StabilityResult {
	if onsetJump {
		s.clearTracking()
		s.state = stateAttackOrUnstable
		return s.handleAttack(est, valid)
	}

	if valid {
		s.state = stateLocked
		s.decayCount = 0
		return s.handleLocked(est, true, false)
	}

	s.decayCount++
	if s.decayCount > s.cfg.DecayHoldHops {
		s.clearTracking()
		s.state = stateAttackOrUnstable
		return StabilityResult{}
	}

	return StabilityResult{
		Locked:      true,
		FrequencyHz: s.lastLockedHz,
		Confidence:  s.lastConf,
		Stability:   s.computeStability(),
	}
}

// SemitoneHysteresis prevents discrete MIDI note flicker around ±50-cent midpoints.
func (s *StabilityFilter) SemitoneHysteresis(exactMIDI float64, prevMIDI uint8, hasPrev bool) uint8 {
	rounded := math.Round(exactMIDI)
	if rounded < 0 {
		rounded = 0
	} else if rounded > 127 {
		rounded = 127
	}
	if !hasPrev {
		return uint8(rounded)
	}

	threshold := 0.5 + s.cfg.BoundaryHysteresisCents/centsPerSemitoneFactor
	if math.Abs(exactMIDI-float64(prevMIDI)) <= threshold {
		return prevMIDI
	}

	return uint8(rounded)
}

func (s *StabilityFilter) pushMedian(freq float64) {
	s.medianBuf[s.medianIdx] = freq
	s.medianIdx = (s.medianIdx + 1) % medianBufSize
	if s.medianCount < medianBufSize {
		s.medianCount++
	}
}

func (s *StabilityFilter) medianHz() float64 {
	if s.medianCount == 0 {
		return 0
	}
	if s.medianCount == 1 {
		return s.medianBuf[0]
	}
	if s.medianCount == 2 {
		return (s.medianBuf[0] + s.medianBuf[1]) * 0.5
	}

	a, b, c := s.medianBuf[0], s.medianBuf[1], s.medianBuf[2]
	if a > b {
		a, b = b, a
	}
	if b > c {
		b, c = c, b
	}
	if a > b {
		a, b = b, a
	}
	_ = a
	_ = c

	return b
}

func (s *StabilityFilter) pushHistory(freq float64) {
	s.historyBuf[s.historyIdx] = freq
	s.historyIdx = (s.historyIdx + 1) % spreadHistorySize
	if s.historyCount < spreadHistorySize {
		s.historyCount++
	}
}

func (s *StabilityFilter) computeStability() float64 {
	if s.historyCount < 2 {
		return 1.0
	}
	ref := s.lastLockedHz
	if ref <= 0 {
		return 0
	}

	var sum, sumSq float64
	for i := range s.historyCount {
		c := centsBetween(s.historyBuf[i], ref)
		sum += c
		sumSq += c * c
	}
	n := float64(s.historyCount)
	mean := sum / n
	variance := max(sumSq/n-mean*mean, 0)
	stdDev := math.Sqrt(variance)

	return clamp01(1.0 - stdDev/s.cfg.MaxSpreadCents)
}

func centsBetween(a, b float64) float64 {
	if a <= 0 || b <= 0 {
		return 0
	}

	return centsPerOctave * math.Log2(a/b)
}
