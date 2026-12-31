package audio

import "math"

const (
	silenceRMSThreshold = 1e-5
	butterworthQ        = math.Sqrt2 / 2.0
)

// DCBlocker removes low-frequency DC offset using a single-pole high-pass filter.
type DCBlocker struct {
	r     float64
	prevX float64
	prevY float64
}

// NewDCBlocker constructs a DCBlocker with pole coefficient r (typically ~0.995).
func NewDCBlocker(r float64) *DCBlocker {
	if r <= 0 || r >= 1 {
		r = DefaultDCBlockR
	}

	return &DCBlocker{r: r}
}

// ProcessInPlace filters samples sequentially in place, preserving state across calls.
func (d *DCBlocker) ProcessInPlace(samples []float32) {
	prevX := d.prevX
	prevY := d.prevY
	r := d.r

	for i, s := range samples {
		x := float64(s)
		y := x - prevX + r*prevY
		prevX = x
		prevY = y
		samples[i] = float32(y)
	}

	d.prevX = prevX
	d.prevY = prevY
}

// Reset clears the filter delay state.
func (d *DCBlocker) Reset() {
	d.prevX = 0
	d.prevY = 0
}

// BiquadFilter implements a 2nd-order IIR filter in Direct Form II Transposed.
type BiquadFilter struct {
	b0, b1, b2 float64
	a1, a2     float64
	z1, z2     float64
}

// NewHighPassFilter constructs a 2nd-order Butterworth high-pass filter.
func NewHighPassFilter(sampleRate, cutoffHz float64) *BiquadFilter {
	if sampleRate <= 0 || cutoffHz <= 0 || cutoffHz >= sampleRate/2 {
		return &BiquadFilter{b0: 1}
	}
	omega := 2.0 * math.Pi * cutoffHz / sampleRate
	cosW := math.Cos(omega)
	alpha := math.Sin(omega) / (2.0 * butterworthQ)
	a0 := 1.0 + alpha

	return &BiquadFilter{
		b0: ((1.0 + cosW) / 2.0) / a0,
		b1: (-(1.0 + cosW)) / a0,
		b2: ((1.0 + cosW) / 2.0) / a0,
		a1: (-2.0 * cosW) / a0,
		a2: (1.0 - alpha) / a0,
	}
}

// NewLowPassFilter constructs a 2nd-order Butterworth low-pass filter.
func NewLowPassFilter(sampleRate, cutoffHz float64) *BiquadFilter {
	if sampleRate <= 0 || cutoffHz <= 0 || cutoffHz >= sampleRate/2 {
		return &BiquadFilter{b0: 1}
	}
	omega := 2.0 * math.Pi * cutoffHz / sampleRate
	cosW := math.Cos(omega)
	alpha := math.Sin(omega) / (2.0 * butterworthQ)
	a0 := 1.0 + alpha

	return &BiquadFilter{
		b0: ((1.0 - cosW) / 2.0) / a0,
		b1: (1.0 - cosW) / a0,
		b2: ((1.0 - cosW) / 2.0) / a0,
		a1: (-2.0 * cosW) / a0,
		a2: (1.0 - alpha) / a0,
	}
}

// ProcessInPlace filters samples sequentially in place, preserving state across hops.
func (f *BiquadFilter) ProcessInPlace(samples []float32) {
	b0, b1, b2 := f.b0, f.b1, f.b2
	a1, a2 := f.a1, f.a2
	z1, z2 := f.z1, f.z2

	for i, s := range samples {
		x := float64(s)
		y := b0*x + z1
		z1 = b1*x - a1*y + z2
		z2 = b2*x - a2*y
		samples[i] = float32(y)
	}

	f.z1 = z1
	f.z2 = z2
}

// Reset clears the filter delay state.
func (f *BiquadFilter) Reset() {
	f.z1 = 0
	f.z2 = 0
}

// ComputeAudioLevel calculates RMS amplitude, dBFS level, and peak clipping on samples.
func ComputeAudioLevel(samples []float32) AudioLevel {
	if len(samples) == 0 {
		return AudioLevel{RMS: 0, DB: SilenceFloorDB, Clipped: false}
	}

	var sumSq float64
	clipped := false
	for _, s := range samples {
		v := float64(s)
		sumSq += v * v
		if math.Abs(v) >= ClipPeakThreshold {
			clipped = true
		}
	}

	rms := math.Sqrt(sumSq / float64(len(samples)))
	db := SilenceFloorDB
	if rms > silenceRMSThreshold {
		db = 20.0 * math.Log10(rms)
		if db < SilenceFloorDB {
			db = SilenceFloorDB
		}
	}

	return AudioLevel{
		RMS:     rms,
		DB:      db,
		Clipped: clipped,
	}
}

// NoiseGate applies hysteresis around an open threshold in dBFS to prevent chattering.
type NoiseGate struct {
	openDB        float64
	closeMarginDB float64
	open          bool
}

// NewNoiseGate constructs a closed NoiseGate with openDB and closeMarginDB hysteresis.
func NewNoiseGate(openDB, closeMarginDB float64) *NoiseGate {
	if closeMarginDB < 0 {
		closeMarginDB = DefaultGateCloseMarginDB
	}

	return &NoiseGate{
		openDB:        openDB,
		closeMarginDB: closeMarginDB,
	}
}

// SetOpenDB updates the gate opening threshold dynamically.
func (g *NoiseGate) SetOpenDB(openDB float64) {
	g.openDB = openDB
}

// Update advances the gate state with the latest dBFS level and reports whether it is open.
func (g *NoiseGate) Update(db float64) bool {
	if g.open {
		if db < g.openDB-g.closeMarginDB {
			g.open = false
		}
	} else if db >= g.openDB {
		g.open = true
	}

	return g.open
}

// IsOpen reports the current gate state.
func (g *NoiseGate) IsOpen() bool {
	return g.open
}

// Reset closes the gate.
func (g *NoiseGate) Reset() {
	g.open = false
}
