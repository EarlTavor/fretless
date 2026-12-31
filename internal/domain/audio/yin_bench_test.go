package audio_test

import (
	"fmt"
	"fretless/internal/domain/audio"
	"math"
	"testing"
)

func makeBenchSine(freqHz float64, sampleRate, n int) []float32 {
	buf := make([]float32, n)
	for i := range n {
		buf[i] = float32(0.5 * math.Sin(2.0*math.Pi*freqHz*float64(i)/float64(sampleRate)))
	}
	return buf
}

func BenchmarkYINEstimator_Estimate(b *testing.B) {
	for _, sr := range []int{44100, 48000} {
		b.Run(fmt.Sprintf("sr=%d", sr), func(b *testing.B) {
			b.ReportAllocs()
			yin := audio.NewYINEstimator(audio.DefaultYINConfig())
			win := makeBenchSine(82.41, sr, audio.DefaultWindowSize)
			yin.Estimate(win, sr)
			for b.Loop() {
				yin.Estimate(win, sr)
			}
		})
	}
}

func BenchmarkConditioningPipeline(b *testing.B) {
	b.ReportAllocs()
	const sr = 44100
	hop := makeBenchSine(110.0, sr, audio.DefaultHopSize)
	dc := audio.NewDCBlocker(audio.DefaultDCBlockR)
	hpf := audio.NewHighPassFilter(sr, audio.DefaultHPFCutoffHz)
	lpf := audio.NewLowPassFilter(sr, audio.DefaultLPFCutoffHz)
	gate := audio.NewNoiseGate(-45.0, audio.DefaultGateCloseMarginDB)
	sf := audio.NewStabilityFilter(audio.DefaultStabilityConfig())
	est := audio.PitchEstimate{FrequencyHz: 110.0, Confidence: 0.95, Voiced: true}

	for b.Loop() {
		lvl := audio.ComputeAudioLevel(hop)
		dc.ProcessInPlace(hop)
		hpf.ProcessInPlace(hop)
		lpf.ProcessInPlace(hop)
		open := gate.Update(lvl.DB)
		sf.Process(est, lvl.DB, open)
	}
}
