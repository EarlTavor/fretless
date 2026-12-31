package audio

import "math"

const (
	defaultMaxSampleRate = 96000
	parabolicDenomEps    = 1e-12
	parabolicDeltaLimit  = 0.5
)

// PitchEstimator estimates a monophonic fundamental frequency from a mono frame.
type PitchEstimator interface {
	Estimate(samples []float32, sampleRate int) PitchEstimate
}

// YINConfig configures time-domain YIN pitch estimation bounds and thresholds.
type YINConfig struct {
	WindowSize        int
	IntegrationWindow int
	MinFreqHz         float64
	MaxFreqHz         float64
	Threshold         float64
	MaxSampleRate     int
}

// DefaultYINConfig returns guitar-calibrated YIN defaults.
func DefaultYINConfig() YINConfig {
	return YINConfig{
		WindowSize:        DefaultWindowSize,
		IntegrationWindow: DefaultIntegrationWindow,
		MinFreqHz:         DefaultMinFreqHz,
		MaxFreqHz:         DefaultMaxFreqHz,
		Threshold:         DefaultYINThreshold,
		MaxSampleRate:     defaultMaxSampleRate,
	}
}

// YINEstimator implements time-domain YIN with CMNDF first-dip selection and parabolic interpolation.
type YINEstimator struct {
	cfg      YINConfig
	diffBuf  []float64
	cmndfBuf []float64
}

// NewYINEstimator constructs a YINEstimator with pre-allocated scratch buffers for zero-alloc steady state.
func NewYINEstimator(cfg YINConfig) *YINEstimator {
	if cfg.WindowSize <= 0 {
		cfg.WindowSize = DefaultWindowSize
	}
	if cfg.IntegrationWindow <= 0 {
		cfg.IntegrationWindow = DefaultIntegrationWindow
	}
	if cfg.MinFreqHz <= 0 {
		cfg.MinFreqHz = DefaultMinFreqHz
	}
	if cfg.MaxFreqHz <= cfg.MinFreqHz {
		cfg.MaxFreqHz = DefaultMaxFreqHz
	}
	if cfg.Threshold <= 0 || cfg.Threshold >= 1 {
		cfg.Threshold = DefaultYINThreshold
	}
	if cfg.MaxSampleRate <= 0 {
		cfg.MaxSampleRate = defaultMaxSampleRate
	}

	bufLen := int(math.Ceil(float64(cfg.MaxSampleRate)/cfg.MinFreqHz)) + 2
	return &YINEstimator{
		cfg:      cfg,
		diffBuf:  make([]float64, bufLen),
		cmndfBuf: make([]float64, bufLen),
	}
}

// Estimate computes a monophonic PitchEstimate for samples at sampleRate.
func (y *YINEstimator) Estimate(samples []float32, sampleRate int) PitchEstimate {
	if sampleRate <= 0 || len(samples) < 4 {
		return PitchEstimate{}
	}

	minLag := max(int(math.Floor(float64(sampleRate)/y.cfg.MaxFreqHz)), 2)
	maxLag := int(math.Ceil(float64(sampleRate) / y.cfg.MinFreqHz))
	if maxLag >= len(samples)-1 {
		maxLag = len(samples) - 2
	}
	if maxLag <= minLag {
		return PitchEstimate{}
	}

	integrationLen := min(y.cfg.IntegrationWindow, len(samples)-maxLag-1)
	if integrationLen < 16 {
		return PitchEstimate{}
	}

	y.ensureCapacity(maxLag + 2)
	y.computeCMNDF(samples, integrationLen, maxLag)

	bestTau, bestVal, found := y.findFirstDip(minLag, maxLag)
	if !found {
		return PitchEstimate{Confidence: clamp01(1.0 - bestVal), Voiced: false}
	}

	refinedTau := y.parabolicRefine(bestTau, maxLag)
	freq := float64(sampleRate) / refinedTau
	if freq < y.cfg.MinFreqHz*0.95 || freq > y.cfg.MaxFreqHz*1.05 {
		return PitchEstimate{Voiced: false}
	}

	return PitchEstimate{
		FrequencyHz: freq,
		Confidence:  clamp01(1.0 - y.cmndfBuf[bestTau]),
		Voiced:      true,
	}
}

func (y *YINEstimator) ensureCapacity(needed int) {
	if needed <= len(y.diffBuf) {
		return
	}
	y.diffBuf = make([]float64, needed)
	y.cmndfBuf = make([]float64, needed)
}

func (y *YINEstimator) computeCMNDF(samples []float32, integrationLen, maxLag int) {
	diff := y.diffBuf
	cmndf := y.cmndfBuf
	diff[0] = 0
	cmndf[0] = 1

	runningSum := 0.0
	for tau := 1; tau <= maxLag; tau++ {
		sum := 0.0
		for j := range integrationLen {
			delta := float64(samples[j]) - float64(samples[j+tau])
			sum += delta * delta
		}
		diff[tau] = sum
		runningSum += sum
		if runningSum == 0 {
			cmndf[tau] = 1
		} else {
			cmndf[tau] = sum * float64(tau) / runningSum
		}
	}
}

func (y *YINEstimator) findFirstDip(minLag, maxLag int) (int, float64, bool) {
	cmndf := y.cmndfBuf
	globalMinVal := math.MaxFloat64
	globalMinTau := minLag

	for tau := minLag; tau <= maxLag; tau++ {
		val := cmndf[tau]
		if val < globalMinVal {
			globalMinVal = val
			globalMinTau = tau
		}
		if val < y.cfg.Threshold {
			best := tau
			for best+1 <= maxLag && cmndf[best+1] < cmndf[best] {
				best++
			}

			return best, cmndf[best], true
		}
	}

	return globalMinTau, globalMinVal, false
}

func (y *YINEstimator) parabolicRefine(tau, maxLag int) float64 {
	if tau <= 0 || tau >= maxLag {
		return float64(tau)
	}
	yPrev := y.cmndfBuf[tau-1]
	yCurr := y.cmndfBuf[tau]
	yNext := y.cmndfBuf[tau+1]

	denom := 2.0 * (yPrev - 2.0*yCurr + yNext)
	if math.Abs(denom) < parabolicDenomEps {
		return float64(tau)
	}

	delta := (yPrev - yNext) / denom
	if delta > parabolicDeltaLimit {
		delta = parabolicDeltaLimit
	} else if delta < -parabolicDeltaLimit {
		delta = -parabolicDeltaLimit
	}

	return float64(tau) + delta
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}

	return v
}
