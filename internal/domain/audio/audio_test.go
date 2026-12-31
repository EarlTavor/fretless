package audio_test

import (
	"errors"
	"fmt"
	"fretless/internal/domain"
	"fretless/internal/domain/audio"
	"math"
	"math/rand/v2"
	"testing"
)

func generateSine(freqHz float64, sampleRate, numSamples int, amplitude, dcOffset float64) []float32 {
	out := make([]float32, numSamples)
	for i := range numSamples {
		phase := 2.0 * math.Pi * freqHz * float64(i) / float64(sampleRate)
		out[i] = float32(amplitude*math.Sin(phase) + dcOffset)
	}
	return out
}

func generateHarmonicTone(freqHz float64, sampleRate, numSamples int, harmonics []float64, inharmonicityB float64) []float32 {
	out := make([]float32, numSamples)
	for i := range numSamples {
		t := float64(i) / float64(sampleRate)
		var val float64
		for hIdx, amp := range harmonics {
			if amp == 0 {
				continue
			}
			n := float64(hIdx + 1)
			fn := n * freqHz * math.Sqrt(1.0+inharmonicityB*n*n)
			val += amp * math.Sin(2.0*math.Pi*fn*t)
		}
		out[i] = float32(val)
	}
	return out
}

func rmsOf(samples []float32) float64 {
	if len(samples) == 0 {
		return 0
	}
	var sum float64
	for _, s := range samples {
		v := float64(s)
		sum += v * v
	}
	return math.Sqrt(sum / float64(len(samples)))
}

func meanOf(samples []float32) float64 {
	if len(samples) == 0 {
		return 0
	}
	var sum float64
	for _, s := range samples {
		sum += float64(s)
	}
	return sum / float64(len(samples))
}

func centsDiff(gotHz, wantHz float64) float64 {
	return 1200.0 * math.Log2(gotHz/wantHz)
}

func TestAudioError_Wrapping(t *testing.T) {
	t.Parallel()

	cause := errors.New("underlying driver failure")
	err := &audio.AudioError{
		Code:    audio.ErrCodeDeviceBusy,
		Message: "audio device is busy",
		Cause:   cause,
	}

	if err.Error() != "audio device is busy" {
		t.Fatalf("Error() = %q, want %q", err.Error(), "audio device is busy")
	}
	if !errors.Is(err, domain.ErrAudioUnavailable) {
		t.Fatalf("errors.Is(err, domain.ErrAudioUnavailable) = false, want true")
	}

	var ae *audio.AudioError
	if !errors.As(err, &ae) {
		t.Fatalf("errors.As(err, &ae) = false, want true")
	}
	if ae.Code != audio.ErrCodeDeviceBusy {
		t.Fatalf("ae.Code = %q, want %q", ae.Code, audio.ErrCodeDeviceBusy)
	}
}

func TestDCBlocker_RemovesOffset(t *testing.T) {
	t.Parallel()

	const sr = 44100
	samples := generateSine(110.0, sr, sr, 0.5, 0.35)
	blocker := audio.NewDCBlocker(audio.DefaultDCBlockR)
	blocker.ProcessInPlace(samples)

	tailMean := math.Abs(meanOf(samples[sr/2:]))
	if tailMean > 0.01 {
		t.Fatalf("DC offset not removed: tail mean = %f, want <= 0.01", tailMean)
	}

	tailRMS := rmsOf(samples[sr/2:])
	wantRMS := 0.5 / math.Sqrt2
	if math.Abs(tailRMS-wantRMS) > 0.03 {
		t.Fatalf("signal RMS altered too much: got %f, want ~%f", tailRMS, wantRMS)
	}
}

func TestBiquadFilter_BandLimitsAndSequentialHops(t *testing.T) {
	t.Parallel()

	const sr = 44100

	t.Run("high-pass attenuates 50Hz hum while passing E2", func(t *testing.T) {
		t.Parallel()

		hum := generateSine(50.0, sr, sr, 0.5, 0.0)
		hpfHum := audio.NewHighPassFilter(sr, audio.DefaultHPFCutoffHz)
		hpfHum.ProcessInPlace(hum)
		humRatio := rmsOf(hum[sr/2:]) / (0.5 / math.Sqrt2)
		if humRatio > 0.72 {
			t.Fatalf("HPF did not attenuate 50Hz enough: ratio = %f", humRatio)
		}

		sub := generateSine(25.0, sr, sr, 0.5, 0.0)
		hpfSub := audio.NewHighPassFilter(sr, audio.DefaultHPFCutoffHz)
		hpfSub.ProcessInPlace(sub)
		subRatio := rmsOf(sub[sr/2:]) / (0.5 / math.Sqrt2)
		if subRatio > 0.30 {
			t.Fatalf("HPF did not attenuate 25Hz rumble enough: ratio = %f", subRatio)
		}

		e2 := generateSine(82.41, sr, sr, 0.5, 0.0)
		hpfE2 := audio.NewHighPassFilter(sr, audio.DefaultHPFCutoffHz)
		hpfE2.ProcessInPlace(e2)
		e2Ratio := rmsOf(e2[sr/2:]) / (0.5 / math.Sqrt2)
		if e2Ratio < 0.85 {
			t.Fatalf("HPF attenuated E2 too aggressively: ratio = %f", e2Ratio)
		}
	})

	t.Run("low-pass attenuates high fizz while passing guitar range", func(t *testing.T) {
		t.Parallel()

		fizz := generateSine(6000.0, sr, sr, 0.5, 0.0)
		lpfFizz := audio.NewLowPassFilter(sr, audio.DefaultLPFCutoffHz)
		lpfFizz.ProcessInPlace(fizz)
		fizzRatio := rmsOf(fizz[sr/2:]) / (0.5 / math.Sqrt2)
		if fizzRatio > 0.15 {
			t.Fatalf("LPF did not attenuate 6kHz fizz enough: ratio = %f", fizzRatio)
		}

		a3 := generateSine(220.0, sr, sr, 0.5, 0.0)
		lpfA3 := audio.NewLowPassFilter(sr, audio.DefaultLPFCutoffHz)
		lpfA3.ProcessInPlace(a3)
		a3Ratio := rmsOf(a3[sr/2:]) / (0.5 / math.Sqrt2)
		if a3Ratio < 0.95 {
			t.Fatalf("LPF attenuated A3 too aggressively: ratio = %f", a3Ratio)
		}
	})

	t.Run("sequential hop processing matches full buffer processing", func(t *testing.T) {
		t.Parallel()

		full := generateSine(146.83, sr, audio.DefaultHopSize*4, 0.6, 0.0)
		hopped := make([]float32, len(full))
		copy(hopped, full)

		fFull := audio.NewHighPassFilter(sr, audio.DefaultHPFCutoffHz)
		fFull.ProcessInPlace(full)

		fHop := audio.NewHighPassFilter(sr, audio.DefaultHPFCutoffHz)
		for i := 0; i < len(hopped); i += audio.DefaultHopSize {
			fHop.ProcessInPlace(hopped[i : i+audio.DefaultHopSize])
		}

		for i := range full {
			if math.Abs(float64(full[i]-hopped[i])) > 1e-6 {
				t.Fatalf("mismatch at sample %d: full=%f hopped=%f", i, full[i], hopped[i])
			}
		}
	})
}

func TestComputeAudioLevel(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		samples     []float32
		wantDBMin   float64
		wantDBMax   float64
		wantClipped bool
	}{
		{
			name:        "empty slice floors to silence",
			samples:     nil,
			wantDBMin:   audio.SilenceFloorDB,
			wantDBMax:   audio.SilenceFloorDB,
			wantClipped: false,
		},
		{
			name:        "all zeros floors to silence",
			samples:     make([]float32, 256),
			wantDBMin:   audio.SilenceFloorDB,
			wantDBMax:   audio.SilenceFloorDB,
			wantClipped: false,
		},
		{
			name:        "full scale sine is approx -3 dBFS and clipped",
			samples:     generateSine(440.0, 44100, 4410, 1.0, 0.0),
			wantDBMin:   -3.2,
			wantDBMax:   -2.8,
			wantClipped: true,
		},
		{
			name:        "half scale sine is approx -9 dBFS and unclipped",
			samples:     generateSine(440.0, 44100, 4410, 0.5, 0.0),
			wantDBMin:   -9.2,
			wantDBMax:   -8.8,
			wantClipped: false,
		},
		{
			name:        "negative peak triggers clipped flag",
			samples:     []float32{0.0, -0.995, 0.0},
			wantDBMin:   -6.0,
			wantDBMax:   -4.0,
			wantClipped: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			level := audio.ComputeAudioLevel(tt.samples)
			if level.DB < tt.wantDBMin || level.DB > tt.wantDBMax {
				t.Errorf("DB = %f, want in [%f, %f]", level.DB, tt.wantDBMin, tt.wantDBMax)
			}
			if level.Clipped != tt.wantClipped {
				t.Errorf("Clipped = %v, want %v", level.Clipped, tt.wantClipped)
			}
		})
	}
}

func TestNoiseGate_Hysteresis(t *testing.T) {
	t.Parallel()

	gate := audio.NewNoiseGate(-45.0, audio.DefaultGateCloseMarginDB)
	if gate.IsOpen() {
		t.Fatalf("new gate should start closed")
	}
	if gate.Update(-46.0) {
		t.Fatalf("gate opened below OpenDB (-46 < -45)")
	}
	if !gate.Update(-45.0) {
		t.Fatalf("gate failed to open at OpenDB (-45)")
	}
	if !gate.Update(-49.5) {
		t.Fatalf("gate closed inside hysteresis margin (-49.5 >= -50)")
	}
	if gate.Update(-50.1) {
		t.Fatalf("gate failed to close below OpenDB - CloseMarginDB (-50.1 < -50)")
	}
	if gate.Update(-47.0) {
		t.Fatalf("gate reopened inside hysteresis band (-47 < -45)")
	}

	gate.SetOpenDB(-35.0)
	if !gate.Update(-35.0) {
		t.Fatalf("gate failed to open at updated OpenDB (-35)")
	}
	gate.Reset()
	if gate.IsOpen() {
		t.Fatalf("Reset did not close gate")
	}
}

func TestYINEstimator_PureSines(t *testing.T) {
	t.Parallel()

	notes := []struct {
		name string
		freq float64
	}{
		{name: "Drop D2", freq: 73.42},
		{name: "Eb2", freq: 77.78},
		{name: "E2", freq: 82.41},
		{name: "A2", freq: 110.00},
		{name: "A3", freq: 220.00},
		{name: "E4", freq: 329.63},
		{name: "D6", freq: 1174.66},
		{name: "E6", freq: 1318.51},
	}
	rates := []int{44100, 48000}

	for _, sr := range rates {
		for _, n := range notes {
			t.Run(n.name, func(t *testing.T) {
				t.Parallel()

				var estimator audio.PitchEstimator = audio.NewYINEstimator(audio.DefaultYINConfig())
				samples := generateSine(n.freq, sr, audio.DefaultWindowSize, 0.5, 0.0)
				est := estimator.Estimate(samples, sr)
				if !est.Voiced {
					t.Fatalf("sr=%d note=%s (%.2f Hz): expected Voiced=true, got %+v", sr, n.name, n.freq, est)
				}
				diff := math.Abs(centsDiff(est.FrequencyHz, n.freq))
				if diff > 5.0 {
					t.Fatalf("sr=%d note=%s: got %.3f Hz (diff=%.2f cents), want %.2f Hz (±5¢)", sr, n.name, est.FrequencyHz, diff, n.freq)
				}
				if est.Confidence < 0.85 {
					t.Fatalf("sr=%d note=%s: confidence=%.3f, want >= 0.85", sr, n.name, est.Confidence)
				}
			})
		}
	}
}

func TestYINEstimator_MissingFundamentalAndInharmonicity(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name           string
		freq           float64
		harmonics      []float64
		inharmonicityB float64
	}{
		{
			name:           "E2 missing fundamental (0%)",
			freq:           82.41,
			harmonics:      []float64{0.0, 0.8, 0.6, 0.4},
			inharmonicityB: 0.0001,
		},
		{
			name:           "E2 weak fundamental (20%)",
			freq:           82.41,
			harmonics:      []float64{0.2, 0.8, 0.5, 0.3},
			inharmonicityB: 0.0002,
		},
		{
			name:           "A2 full fundamental with wound stretch",
			freq:           110.00,
			harmonics:      []float64{1.0, 0.6, 0.35, 0.2},
			inharmonicityB: 0.00015,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			est := audio.NewYINEstimator(audio.DefaultYINConfig()).Estimate(
				generateHarmonicTone(tc.freq, 44100, audio.DefaultWindowSize, tc.harmonics, tc.inharmonicityB),
				44100,
			)
			if !est.Voiced {
				t.Fatalf("expected Voiced=true, got %+v", est)
			}
			diff := math.Abs(centsDiff(est.FrequencyHz, tc.freq))
			if diff > 10.0 {
				t.Fatalf("octave/harmonic lock error: got %.3f Hz (diff=%.2f¢), want %.2f Hz", est.FrequencyHz, diff, tc.freq)
			}
		})
	}
}

func TestYINEstimator_RejectsSilenceNoiseAndHum(t *testing.T) {
	t.Parallel()

	const sr = 44100

	t.Run("all-zero silence is unvoiced", func(t *testing.T) {
		t.Parallel()

		est := audio.NewYINEstimator(audio.DefaultYINConfig()).Estimate(make([]float32, audio.DefaultWindowSize), sr)
		if est.Voiced {
			t.Fatalf("silence should be unvoiced, got %+v", est)
		}
	})

	t.Run("white noise is unvoiced", func(t *testing.T) {
		t.Parallel()

		rng := rand.New(rand.NewPCG(42, 99)) //nolint:gosec // deterministic synthetic noise for DSP unit test
		noise := make([]float32, audio.DefaultWindowSize)
		for i := range noise {
			noise[i] = float32(rng.Float64()*2 - 1)
		}
		est := audio.NewYINEstimator(audio.DefaultYINConfig()).Estimate(noise, sr)
		if est.Voiced {
			t.Fatalf("white noise should be unvoiced, got %+v", est)
		}
	})

	t.Run("conditioned 50Hz hum is below gate or unvoiced", func(t *testing.T) {
		t.Parallel()

		hum := generateSine(50.0, sr, audio.DefaultWindowSize*2, 0.01, 0.02)
		dc := audio.NewDCBlocker(audio.DefaultDCBlockR)
		hpf := audio.NewHighPassFilter(sr, audio.DefaultHPFCutoffHz)
		lpf := audio.NewLowPassFilter(sr, audio.DefaultLPFCutoffHz)
		dc.ProcessInPlace(hum)
		hpf.ProcessInPlace(hum)
		lpf.ProcessInPlace(hum)

		tail := hum[audio.DefaultWindowSize:]
		level := audio.ComputeAudioLevel(tail)
		gate := audio.NewNoiseGate(-45.0, audio.DefaultGateCloseMarginDB)
		if gate.Update(level.DB) {
			est := audio.NewYINEstimator(audio.DefaultYINConfig()).Estimate(tail, sr)
			if est.Voiced {
				t.Fatalf("low 50Hz hum passed both gate (%.1f dBFS) and YIN (%+v)", level.DB, est)
			}
		}
	})
}

func TestStabilityFilter_StateTransitionsAndMedian(t *testing.T) {
	t.Parallel()

	t.Run("dead muted note never locks", func(t *testing.T) {
		t.Parallel()
		sf := audio.NewStabilityFilter(audio.DefaultStabilityConfig())
		if res := sf.Process(audio.PitchEstimate{FrequencyHz: 220, Confidence: 0.45, Voiced: false}, -25, true); res.Locked {
			t.Fatalf("dead muted note should not lock: %+v", res)
		}
	})

	t.Run("single-frame octave glitch filtered by 3-frame median", func(t *testing.T) {
		t.Parallel()
		sf := audio.NewStabilityFilter(audio.DefaultStabilityConfig())
		lockPitch(t, sf, 220, -20)
		res := sf.Process(audio.PitchEstimate{FrequencyHz: 440, Confidence: 0.95, Voiced: true}, -20, true)
		if !res.Locked || math.Abs(centsDiff(res.FrequencyHz, 220)) > 5 {
			t.Fatalf("single-frame octave glitch leaked past median: %+v", res)
		}
	})

	t.Run("onset jump resets prior history cleanly", func(t *testing.T) {
		t.Parallel()
		sf := audio.NewStabilityFilter(audio.DefaultStabilityConfig())
		lockPitch(t, sf, 220, -24)
		if res := sf.Process(audio.PitchEstimate{FrequencyHz: 329.63, Confidence: 0.95, Voiced: true}, -16, true); res.Locked {
			t.Fatalf("expected onset jump to enter AttackOrUnstable, got locked: %+v", res)
		}
		res := sf.Process(audio.PitchEstimate{FrequencyHz: 329.63, Confidence: 0.95, Voiced: true}, -16, true)
		if !res.Locked || math.Abs(centsDiff(res.FrequencyHz, 329.63)) > 5 {
			t.Fatalf("expected clean lock at E4 after confirmation, got %+v", res)
		}
	})

	t.Run("vibrato stays locked on A3 MIDI 57 via semitone hysteresis", func(t *testing.T) {
		t.Parallel()
		sf := audio.NewStabilityFilter(audio.DefaultStabilityConfig())
		assertHysteresis(t, sf, 57.25, 57)
		assertHysteresis(t, sf, 56.75, 57)
		assertHysteresis(t, sf, 57.55, 57)
		assertHysteresis(t, sf, 57.62, 58)
	})

	t.Run("decay hold then drops cleanly when gate closes", func(t *testing.T) {
		t.Parallel()
		sf := audio.NewStabilityFilter(audio.DefaultStabilityConfig())
		lockPitch(t, sf, 220, -20)
		if held := sf.Process(audio.PitchEstimate{Voiced: false}, -38, true); !held.Locked {
			t.Fatalf("expected DecayHold to preserve lock briefly, got %+v", held)
		}
		if dropped := sf.Process(audio.PitchEstimate{Voiced: false}, -52, false); dropped.Locked {
			t.Fatalf("expected closed gate to drop lock immediately, got %+v", dropped)
		}
	})
}

func TestStabilityFilter_AttackClearsStaleTransientHistory(t *testing.T) {
	t.Parallel()

	t.Run("unvoiced gap during attack clears stale transient history", func(t *testing.T) {
		t.Parallel()
		assertAttackClearsStaleHistory(t, true)
	})

	t.Run("pitch jump during attack clears stale transient history", func(t *testing.T) {
		t.Parallel()
		assertAttackClearsStaleHistory(t, false)
	})
}

func assertAttackClearsStaleHistory(t *testing.T, withGap bool) {
	t.Helper()

	sf := audio.NewStabilityFilter(audio.DefaultStabilityConfig())
	sf.Process(audio.PitchEstimate{FrequencyHz: 220, Confidence: 0.95, Voiced: true}, -20, true)
	if withGap {
		sf.Process(audio.PitchEstimate{Voiced: false}, -20, true)
	}
	sf.Process(audio.PitchEstimate{FrequencyHz: 329.63, Confidence: 0.95, Voiced: true}, -20, true)
	res := sf.Process(audio.PitchEstimate{FrequencyHz: 329.63, Confidence: 0.95, Voiced: true}, -20, true)
	if !res.Locked || math.Abs(centsDiff(res.FrequencyHz, 329.63)) > 5 {
		t.Fatalf("expected lock at 329.63 Hz, got %+v", res)
	}
	if res.Stability < 0.95 {
		t.Fatalf("stale transient polluted stability: got %.3f, want >= 0.95", res.Stability)
	}
}

func TestYINEstimator_FullGuitarRangeConditioned(t *testing.T) {
	t.Parallel()

	rates := []int{44100, 48000}
	for _, sr := range rates {
		t.Run(fmt.Sprintf("sr_%dHz", sr), func(t *testing.T) {
			t.Parallel()

			estimator := audio.NewYINEstimator(audio.DefaultYINConfig())
			for midi := 38; midi <= 88; midi++ {
				wantFreq := 440.0 * math.Pow(2.0, float64(midi-69)/12.0)
				samples := generateSine(wantFreq, sr, audio.DefaultWindowSize*2, 0.5, 0.0)

				dc := audio.NewDCBlocker(audio.DefaultDCBlockR)
				hpf := audio.NewHighPassFilter(float64(sr), audio.DefaultHPFCutoffHz)
				lpf := audio.NewLowPassFilter(float64(sr), audio.DefaultLPFCutoffHz)
				dc.ProcessInPlace(samples)
				hpf.ProcessInPlace(samples)
				lpf.ProcessInPlace(samples)

				window := samples[audio.DefaultWindowSize:]
				est := estimator.Estimate(window, sr)
				if !est.Voiced {
					t.Errorf("sr=%d midi=%d (%.2f Hz): expected Voiced=true, got %+v", sr, midi, wantFreq, est)
					continue
				}
				diff := math.Abs(centsDiff(est.FrequencyHz, wantFreq))
				if diff > 5.0 {
					t.Errorf("sr=%d midi=%d: got %.3f Hz (diff=%.2f¢), want %.2f Hz (±5¢)", sr, midi, est.FrequencyHz, diff, wantFreq)
				}
				gotMIDI := int(math.Round(69.0 + 12.0*math.Log2(est.FrequencyHz/440.0)))
				if gotMIDI != midi {
					t.Errorf("sr=%d midi=%d: mapped to MIDI %d (freq=%.3f Hz)", sr, midi, gotMIDI, est.FrequencyHz)
				}
			}
		})
	}
}

func lockPitch(t *testing.T, sf *audio.StabilityFilter, freq, db float64) {
	t.Helper()
	sf.Process(audio.PitchEstimate{FrequencyHz: freq, Confidence: 0.96, Voiced: true}, db, true)
	res := sf.Process(audio.PitchEstimate{FrequencyHz: freq, Confidence: 0.96, Voiced: true}, db, true)
	if !res.Locked || math.Abs(centsDiff(res.FrequencyHz, freq)) > 5 {
		t.Fatalf("expected initial lock at %.2f Hz, got %+v", freq, res)
	}
}

func assertHysteresis(t *testing.T, sf *audio.StabilityFilter, exactMIDI float64, want uint8) {
	t.Helper()
	if got := sf.SemitoneHysteresis(exactMIDI, 57, true); got != want {
		t.Fatalf("SemitoneHysteresis(%.2f, 57) = %d, want %d", exactMIDI, got, want)
	}
}

func TestDSP_ZeroAllocs(t *testing.T) { //nolint:paralleltest // testing.AllocsPerRun cannot run during parallel tests
	const sr = 44100
	hop := make([]float32, audio.DefaultHopSize)
	win := generateSine(110.0, sr, audio.DefaultWindowSize, 0.5, 0.0)

	dc := audio.NewDCBlocker(audio.DefaultDCBlockR)
	hpf := audio.NewHighPassFilter(sr, audio.DefaultHPFCutoffHz)
	lpf := audio.NewLowPassFilter(sr, audio.DefaultLPFCutoffHz)
	yin := audio.NewYINEstimator(audio.DefaultYINConfig())
	sf := audio.NewStabilityFilter(audio.DefaultStabilityConfig())
	est := audio.PitchEstimate{FrequencyHz: 220.0, Confidence: 0.95, Voiced: true}

	// Warm up once before measuring steady-state allocations.
	yin.Estimate(win, sr)
	sf.Process(est, -20.0, true)

	if allocs := testing.AllocsPerRun(100, func() { dc.ProcessInPlace(hop) }); allocs != 0 {
		t.Fatalf("DCBlocker.ProcessInPlace allocated %v times/run, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(100, func() { hpf.ProcessInPlace(hop) }); allocs != 0 {
		t.Fatalf("HighPassFilter.ProcessInPlace allocated %v times/run, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(100, func() { lpf.ProcessInPlace(hop) }); allocs != 0 {
		t.Fatalf("LowPassFilter.ProcessInPlace allocated %v times/run, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(100, func() { yin.Estimate(win, sr) }); allocs != 0 {
		t.Fatalf("YINEstimator.Estimate allocated %v times/run, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(100, func() { sf.Process(est, -20.0, true) }); allocs != 0 {
		t.Fatalf("StabilityFilter.Process allocated %v times/run, want 0", allocs)
	}
}
