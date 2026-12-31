package audio_test

import (
	"context"
	"fretless/internal/domain/music"
	"math"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	audioapp "fretless/internal/application/audio"
	domainaudio "fretless/internal/domain/audio"
	domainsettings "fretless/internal/domain/settings"
)

type fakeStream struct {
	mu           sync.Mutex
	sampleRate   int
	channels     int
	buf          []float32
	overruns     atomic.Uint64
	lastFrameNs  atomic.Int64
	stopCh       chan struct{}
	closed       atomic.Bool
	keepAlive    bool
	nowFn        func() time.Time
	autoStopOnce sync.Once
}

func newFakeStream(sampleRate, channels int) *fakeStream {
	s := &fakeStream{
		sampleRate: sampleRate,
		channels:   channels,
		stopCh:     make(chan struct{}, 1),
		keepAlive:  true,
		nowFn:      time.Now,
	}
	s.lastFrameNs.Store(time.Now().UnixNano())
	return s
}

func (s *fakeStream) push(samples []float32) {
	s.mu.Lock()
	s.buf = append(s.buf, samples...)
	s.mu.Unlock()
	s.lastFrameNs.Store(s.nowFn().UnixNano())
}

func (s *fakeStream) SampleRate() int { return s.sampleRate }
func (s *fakeStream) Channels() int   { return s.channels }

func (s *fakeStream) Read(dst []float32) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.buf) == 0 {
		return 0
	}
	n := min(len(dst), len(s.buf))
	copy(dst[:n], s.buf[:n])
	s.buf = s.buf[n:]
	if s.keepAlive {
		s.lastFrameNs.Store(s.nowFn().UnixNano())
	}
	return n
}

func (s *fakeStream) TakeOverruns() uint64       { return s.overruns.Swap(0) }
func (s *fakeStream) LastFrameUnixNano() int64   { return s.lastFrameNs.Load() }
func (s *fakeStream) StoppedCh() <-chan struct{} { return s.stopCh }
func (s *fakeStream) Close() error {
	s.closed.Store(true)
	return nil
}

func (s *fakeStream) triggerUnexpectedStop() {
	s.autoStopOnce.Do(func() {
		select {
		case s.stopCh <- struct{}{}:
		default:
		}
	})
}

type fakeCapturePort struct {
	mu          sync.Mutex
	devices     []audioapp.AudioInputDevice
	openCount   int
	lastReq     audioapp.StreamOpenRequest
	nextStream  *fakeStream
	streamMaker func(req audioapp.StreamOpenRequest) *fakeStream
	warning     string
	closed      bool
}

func (p *fakeCapturePort) ListInputDevices() ([]audioapp.AudioInputDevice, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.Clone(p.devices), nil
}

func (p *fakeCapturePort) OpenStream(req audioapp.StreamOpenRequest) (audioapp.AudioStream, audioapp.AudioInputDevice, string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.openCount++
	p.lastReq = req
	var stream *fakeStream
	if p.streamMaker != nil {
		stream = p.streamMaker(req)
	} else {
		stream = p.nextStream
	}
	var dev audioapp.AudioInputDevice
	if len(p.devices) > 0 {
		dev = p.devices[0]
		for _, d := range p.devices {
			if d.ID == req.DeviceID || (req.DeviceID == "" && d.IsDefault) {
				dev = d
				break
			}
		}
	}
	return stream, dev, p.warning, nil
}

func (p *fakeCapturePort) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.closed = true
	return nil
}

type fakeEmitter struct {
	mu       sync.Mutex
	pitches  []audioapp.DetectedNote
	levels   []domainaudio.AudioLevel
	statuses []audioapp.DetectionStatus
}

func (e *fakeEmitter) EmitPitch(note audioapp.DetectedNote) {
	e.mu.Lock()
	e.pitches = append(e.pitches, note)
	e.mu.Unlock()
}

func (e *fakeEmitter) EmitLevel(level domainaudio.AudioLevel) {
	e.mu.Lock()
	e.levels = append(e.levels, level)
	e.mu.Unlock()
}

func (e *fakeEmitter) EmitStatus(status audioapp.DetectionStatus) {
	e.mu.Lock()
	e.statuses = append(e.statuses, status)
	e.mu.Unlock()
}

const (
	testDev1            = "dev1"
	testDev2            = "dev2"
	testDeviceUSBGuitar = "USB Guitar"
)

func (e *fakeEmitter) lastActivePitch() (audioapp.DetectedNote, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, n := range slices.Backward(e.pitches) {
		if n.Active {
			return n, true
		}
	}
	return audioapp.DetectedNote{}, false
}

func (e *fakeEmitter) lastStatus() (audioapp.DetectionStatus, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if len(e.statuses) == 0 {
		return audioapp.DetectionStatus{}, false
	}
	return e.statuses[len(e.statuses)-1], true
}

func (e *fakeEmitter) reset() {
	e.mu.Lock()
	e.pitches = nil
	e.levels = nil
	e.statuses = nil
	e.mu.Unlock()
}

type fakeSettingsReader struct {
	mu  sync.Mutex
	cfg domainsettings.AppSettings
}

func (r *fakeSettingsReader) GetSettings(_ context.Context) (domainsettings.AppSettings, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.cfg, nil
}

func synthMono(freqHz float64, sr, n int, amp float64) []float32 {
	out := make([]float32, n)
	for i := range n {
		out[i] = float32(amp * math.Sin(2.0*math.Pi*freqHz*float64(i)/float64(sr)))
	}
	return out
}

func synthStereo(leftAmp, rightAmp, freqHz float64, sr, frames int) []float32 {
	out := make([]float32, frames*2)
	for i := range frames {
		s := math.Sin(2.0 * math.Pi * freqHz * float64(i) / float64(sr))
		out[i*2] = float32(leftAmp * s)
		out[i*2+1] = float32(rightAmp * s)
	}
	return out
}

func waitForCondition(t *testing.T, timeout time.Duration, fn func() bool, msg string) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if fn() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for condition: %s", msg)
}

func TestChannelExtractor_AutoHysteresisAndModes(t *testing.T) {
	t.Parallel()

	const sr = 44100
	const hop = domainaudio.DefaultHopSize
	ext := audioapp.NewChannelExtractor()
	out := make([]float32, hop)

	// Guitar on Left (-6 dB), silence on Right (-80 dB).
	stereoLeft := synthStereo(0.5, 0.0, 220.0, sr, hop)
	ext.Extract(stereoLeft, out, 2, domainsettings.ChannelLeft)
	leftLvl := domainaudio.ComputeAudioLevel(out)

	ext.Extract(stereoLeft, out, 2, domainsettings.ChannelMonoMix)
	mixLvl := domainaudio.ComputeAudioLevel(out)
	if leftLvl.DB-mixLvl.DB < 5.0 {
		t.Fatalf("expected mono_mix to be ~6dB lower than left: left=%.2f mix=%.2f", leftLvl.DB, mixLvl.DB)
	}

	ext.Reset()
	for range 5 {
		ext.Extract(stereoLeft, out, 2, domainsettings.ChannelAuto)
	}
	autoLeft := domainaudio.ComputeAudioLevel(out)
	if math.Abs(autoLeft.DB-leftLvl.DB) > 0.5 {
		t.Fatalf("expected auto to lock onto Left channel: auto=%.2f left=%.2f", autoLeft.DB, leftLvl.DB)
	}

	// Switch guitar to Right and verify hysteresis waits 4 consecutive hops.
	stereoRight := synthStereo(0.0, 0.5, 220.0, sr, hop)
	ext.Extract(stereoRight, out, 2, domainsettings.ChannelAuto)
	if domainaudio.ComputeAudioLevel(out).DB > -40 {
		t.Fatalf("auto switched on the very first hop without hysteresis")
	}
	for range 4 {
		ext.Extract(stereoRight, out, 2, domainsettings.ChannelAuto)
	}
	if domainaudio.ComputeAudioLevel(out).DB < -15 {
		t.Fatalf("auto failed to switch to Right after sustained +6dB difference")
	}
}

func TestUseCases_MultiFretHonestyAndStringRange(t *testing.T) {
	t.Parallel()

	stream := newFakeStream(44100, 1)
	port := &fakeCapturePort{
		devices:    []audioapp.AudioInputDevice{{ID: testDev1, Name: testDeviceUSBGuitar, IsDefault: true, MaxChannels: 1}},
		nextStream: stream,
	}
	emitter := &fakeEmitter{}
	uc := audioapp.NewUseCases(port, emitter, &fakeSettingsReader{cfg: domainsettings.Default()}, music.NewDefaultCatalog())
	defer func() { _ = uc.Shutdown() }()

	if _, err := uc.StartDetection(context.Background(), audioapp.StartDetectionRequest{
		DeviceID: testDev1,
		Context:  audioapp.DetectionContextRequest{ScaleActive: false},
	}); err != nil {
		t.Fatalf("StartDetection: %v", err)
	}

	assertChromaticE4Locations(t, stream, emitter)

	emitter.reset()
	if err := uc.UpdateDetectionContext(audioapp.DetectionContextRequest{
		ScaleActive: true,
		ScaleID:     "minor_pentatonic",
		RootKey:     "A",
		StringRange: &music.StringRange{Min: 3, Max: 4},
	}); err != nil {
		t.Fatalf("UpdateDetectionContext: %v", err)
	}
	stream.push(synthMono(329.63, 44100, 4096, 0.5))
	waitForCondition(t, 2*time.Second, func() bool {
		n, ok := emitter.lastActivePitch()
		return ok && n.ScaleActive
	}, "E4 with A Minor Pentatonic context")

	scaled, _ := emitter.lastActivePitch()
	wantNarrow := []music.FretLocation{{StringNumber: 3, Fret: 9}, {StringNumber: 4, Fret: 14}}
	if !slices.Equal(scaled.CandidateLocations, wantNarrow) || !scaled.InSelectedScale || scaled.MatchedDegree == nil || scaled.MatchedDegree.Label != "5" {
		t.Fatalf("unexpected scaled E4 payload: %+v", scaled)
	}
	if port.openCount != 1 {
		t.Fatalf("stream reopened on UpdateDetectionContext: openCount=%d, want 1", port.openCount)
	}
}

func assertChromaticE4Locations(t *testing.T, stream *fakeStream, emitter *fakeEmitter) {
	t.Helper()
	stream.push(synthMono(329.63, 44100, 4096, 0.5))
	waitForCondition(t, 2*time.Second, func() bool {
		n, ok := emitter.lastActivePitch()
		return ok && n.Pitch.NearestMIDI == 64
	}, "E4 detection in chromatic mode")

	got, _ := emitter.lastActivePitch()
	wantAll := []music.FretLocation{
		{StringNumber: 1, Fret: 0},
		{StringNumber: 2, Fret: 5},
		{StringNumber: 3, Fret: 9},
		{StringNumber: 4, Fret: 14},
		{StringNumber: 5, Fret: 19},
	}
	if !slices.Equal(got.CandidateLocations, wantAll) || got.ScaleActive || got.InSelectedScale || got.NoteLabel != "E" || got.Octave != 4 {
		t.Fatalf("unexpected chromatic E4 payload: %+v", got)
	}
}

func TestUseCases_HotReloadVsDeviceSwitch(t *testing.T) {
	t.Parallel()

	stream1 := newFakeStream(44100, 1)
	stream2 := newFakeStream(44100, 1)
	port := &fakeCapturePort{
		devices: []audioapp.AudioInputDevice{
			{ID: testDev1, Name: "Input 1", IsDefault: true, MaxChannels: 1},
			{ID: testDev2, Name: "Input 2", IsDefault: false, MaxChannels: 1},
		},
		streamMaker: func(req audioapp.StreamOpenRequest) *fakeStream {
			if req.DeviceID == testDev2 {
				return stream2
			}
			return stream1
		},
	}
	emitter := &fakeEmitter{}
	cfg := domainsettings.Default()
	cfg.Audio.InputDeviceID = testDev1
	settingsReader := &fakeSettingsReader{cfg: cfg}
	uc := audioapp.NewUseCases(port, emitter, settingsReader, music.NewDefaultCatalog())
	defer func() { _ = uc.Shutdown() }()

	_, err := uc.StartDetection(context.Background(), audioapp.StartDetectionRequest{
		DeviceID: testDev1,
		Context:  audioapp.DetectionContextRequest{ScaleActive: false},
	})
	if err != nil {
		t.Fatalf("StartDetection: %v", err)
	}

	// Non-hardware settings update: must NOT reopen stream.
	cfg.Audio.DetectionThreshold = -30.0
	cfg.Audio.ReferenceA4Hz = 442.0
	cfg.Audio.ChannelMode = domainsettings.ChannelLeft
	cfg.Fretboard.FretCount = 24
	uc.OnSettingsUpdated(context.Background(), cfg)
	if port.openCount != 1 {
		t.Fatalf("expected atomic hot-reload without stream reopen, got openCount=%d", port.openCount)
	}

	// Hardware device change: must restart stream on dev2.
	cfg.Audio.InputDeviceID = testDev2
	uc.OnSettingsUpdated(context.Background(), cfg)
	if port.openCount != 2 || port.lastReq.DeviceID != testDev2 {
		t.Fatalf("expected restart on dev2, got openCount=%d lastDevice=%q", port.openCount, port.lastReq.DeviceID)
	}
	if !stream1.closed.Load() {
		t.Fatalf("expected old stream1 to be closed on device switch")
	}
}

func TestUseCases_DisconnectWatchdogAndUnexpectedStop(t *testing.T) {
	t.Parallel()

	t.Run("unexpected stop callback transitions to error", func(t *testing.T) {
		t.Parallel()

		stream := newFakeStream(44100, 1)
		port := &fakeCapturePort{
			devices:    []audioapp.AudioInputDevice{{ID: testDev1, Name: "USB", IsDefault: true, MaxChannels: 1}},
			nextStream: stream,
		}
		emitter := &fakeEmitter{}
		uc := audioapp.NewUseCases(port, emitter, &fakeSettingsReader{cfg: domainsettings.Default()}, music.NewDefaultCatalog())
		defer func() { _ = uc.Shutdown() }()

		if _, err := uc.StartDetection(context.Background(), audioapp.StartDetectionRequest{DeviceID: testDev1}); err != nil {
			t.Fatalf("StartDetection: %v", err)
		}
		stream.triggerUnexpectedStop()

		waitForCondition(t, 2*time.Second, func() bool {
			st, ok := emitter.lastStatus()
			return ok && st.Status == domainaudio.StatusError && st.ErrorCode == domainaudio.ErrCodeDeviceDisconnected
		}, "device_disconnected error status on unexpected stop")
		if !stream.closed.Load() {
			t.Fatalf("expected disconnected stream to be closed outside callback")
		}
	})

	t.Run("heartbeat timeout transitions to error", func(t *testing.T) {
		t.Parallel()

		stream := newFakeStream(44100, 1)
		stream.keepAlive = false
		port := &fakeCapturePort{
			devices:    []audioapp.AudioInputDevice{{ID: "dev1", Name: "USB", IsDefault: true, MaxChannels: 1}},
			nextStream: stream,
		}
		emitter := &fakeEmitter{}
		uc := audioapp.NewUseCases(port, emitter, &fakeSettingsReader{cfg: domainsettings.Default()}, music.NewDefaultCatalog())
		uc.SetWatchdogTimeout(80 * time.Millisecond)
		defer func() { _ = uc.Shutdown() }()

		if _, err := uc.StartDetection(context.Background(), audioapp.StartDetectionRequest{DeviceID: "dev1"}); err != nil {
			t.Fatalf("StartDetection: %v", err)
		}
		// Freeze heartbeat in the past.
		stream.lastFrameNs.Store(time.Now().Add(-time.Second).UnixNano())

		waitForCondition(t, 2*time.Second, func() bool {
			st, ok := emitter.lastStatus()
			return ok && st.Status == domainaudio.StatusError && st.ErrorCode == domainaudio.ErrCodeDeviceDisconnected
		}, "device_disconnected error status on heartbeat timeout")
	})
}

func TestUseCases_FallbackWarningAndThrottling(t *testing.T) {
	t.Parallel()

	stream := newFakeStream(44100, 1)
	port := &fakeCapturePort{
		devices:    []audioapp.AudioInputDevice{{ID: "dev-new", Name: "Tank-G", IsDefault: true, MaxChannels: 1}},
		nextStream: stream,
		warning:    `Saved audio device ID changed; matched "Tank-G" by name.`,
	}
	emitter := &fakeEmitter{}
	uc := audioapp.NewUseCases(port, emitter, &fakeSettingsReader{cfg: domainsettings.Default()}, music.NewDefaultCatalog())
	defer func() { _ = uc.Shutdown() }()

	status, err := uc.StartDetection(context.Background(), audioapp.StartDetectionRequest{
		DeviceID:     "dev-old",
		FallbackName: "Tank-G",
	})
	if err != nil {
		t.Fatalf("StartDetection: %v", err)
	}
	if status.WarningMsg == "" {
		t.Fatalf("expected non-empty warning when matched by FallbackName")
	}

	// Push ~0.5s of audio (~43 hops) instantaneously; level events must stay <= 30 Hz.
	emitter.reset()
	stream.push(synthMono(220.0, 44100, 44100/2, 0.4))
	time.Sleep(80 * time.Millisecond)

	emitter.mu.Lock()
	levelCount := len(emitter.levels)
	emitter.mu.Unlock()
	if levelCount > 5 {
		t.Fatalf("level emitter exceeded throttle cap: got %d events in ~80ms", levelCount)
	}

	// Stop is idempotent.
	if err := uc.StopDetection(); err != nil {
		t.Fatalf("first StopDetection: %v", err)
	}
	if err := uc.StopDetection(); err != nil {
		t.Fatalf("second StopDetection: %v", err)
	}
}

func TestEventThrottler_EmitsOnLocationSpellingOrOctaveChange(t *testing.T) {
	t.Parallel()

	throttler := audioapp.NewEventThrottler(40 * time.Millisecond)
	t0 := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)

	base := audioapp.DetectedNote{
		Active: true,
		Pitch: domainaudio.DetectedPitch{
			FrequencyHz: 329.63,
			NearestMIDI: 64,
			Cents:       0.0,
			Confidence:  0.95,
			Stability:   0.95,
		},
		PitchClass:  4,
		NoteLabel:   "E",
		Octave:      4,
		ScaleActive: false,
		CandidateLocations: []music.FretLocation{
			{StringNumber: 1, Fret: 0},
			{StringNumber: 2, Fret: 5},
			{StringNumber: 3, Fret: 9},
			{StringNumber: 4, Fret: 14},
			{StringNumber: 5, Fret: 19},
		},
	}

	if !throttler.ShouldEmitPitch(t0, base) {
		t.Fatalf("expected initial active note to emit")
	}
	if throttler.ShouldEmitPitch(t0.Add(10*time.Millisecond), base) {
		t.Fatalf("expected identical note within throttle interval to be suppressed")
	}

	// CandidateLocations changed (e.g., StringRange narrowed or tuning changed)
	narrowed := base
	narrowed.CandidateLocations = []music.FretLocation{
		{StringNumber: 3, Fret: 9},
		{StringNumber: 4, Fret: 14},
	}
	if !throttler.ShouldEmitPitch(t0.Add(10*time.Millisecond), narrowed) {
		t.Fatalf("expected emission when CandidateLocations changed")
	}

	// NoteLabel spelling changed (e.g., C# -> Db on MIDI 61)
	dbBase := audioapp.DetectedNote{
		Active: true,
		Pitch: domainaudio.DetectedPitch{
			FrequencyHz: 277.18,
			NearestMIDI: 61,
			Cents:       0.0,
			Confidence:  0.95,
			Stability:   0.95,
		},
		PitchClass:         1,
		NoteLabel:          "C#",
		Octave:             4,
		ScaleActive:        false,
		CandidateLocations: []music.FretLocation{{StringNumber: 2, Fret: 2}},
	}
	if !throttler.ShouldEmitPitch(t0.Add(15*time.Millisecond), dbBase) {
		t.Fatalf("expected MIDI change to emit")
	}
	respell := dbBase
	respell.NoteLabel = "Db"
	if !throttler.ShouldEmitPitch(t0.Add(20*time.Millisecond), respell) {
		t.Fatalf("expected emission when NoteLabel spelling changed")
	}

	// Octave changed (e.g., B3 -> Cb4 on MIDI 59)
	b3 := audioapp.DetectedNote{
		Active: true,
		Pitch: domainaudio.DetectedPitch{
			FrequencyHz: 246.94,
			NearestMIDI: 59,
			Cents:       0.0,
			Confidence:  0.95,
			Stability:   0.95,
		},
		PitchClass:         11,
		NoteLabel:          "B",
		Octave:             3,
		ScaleActive:        false,
		CandidateLocations: []music.FretLocation{{StringNumber: 2, Fret: 0}},
	}
	if !throttler.ShouldEmitPitch(t0.Add(25*time.Millisecond), b3) {
		t.Fatalf("expected MIDI 59 to emit")
	}
	cb4 := b3
	cb4.NoteLabel = "Cb"
	cb4.Octave = 4
	if !throttler.ShouldEmitPitch(t0.Add(30*time.Millisecond), cb4) {
		t.Fatalf("expected emission when NoteLabel/Octave changed")
	}

	// Octave alone changed (same NoteLabel, same MIDI)
	octOnly := cb4
	octOnly.Octave = 3
	if !throttler.ShouldEmitPitch(t0.Add(35*time.Millisecond), octOnly) {
		t.Fatalf("expected emission when Octave changed")
	}
}

func TestUseCases_SustainedNoteTuningHotReload(t *testing.T) {
	t.Parallel()

	stream := newFakeStream(44100, 1)
	port := &fakeCapturePort{
		devices:    []audioapp.AudioInputDevice{{ID: testDev1, Name: testDeviceUSBGuitar, IsDefault: true, MaxChannels: 1}},
		nextStream: stream,
	}
	emitter := &fakeEmitter{}
	cfg := domainsettings.Default()
	cfg.Fretboard.FretCount = 24
	cfg.Fretboard.TuningID = "standard_6"
	uc := audioapp.NewUseCases(port, emitter, &fakeSettingsReader{cfg: cfg}, music.NewDefaultCatalog())
	defer func() { _ = uc.Shutdown() }()

	if _, err := uc.StartDetection(context.Background(), audioapp.StartDetectionRequest{DeviceID: testDev1}); err != nil {
		t.Fatalf("StartDetection: %v", err)
	}

	stream.push(synthMono(329.63, 44100, 4096, 0.5))
	waitForCondition(t, 2*time.Second, func() bool {
		n, ok := emitter.lastActivePitch()
		return ok && n.Pitch.NearestMIDI == 64 && len(n.CandidateLocations) == 6
	}, "E4 on standard_6 24 frets should have 6 locations including {6,24}")

	emitter.reset()
	cfg.Fretboard.TuningID = "drop_d"
	uc.OnSettingsUpdated(context.Background(), cfg)
	stream.push(synthMono(329.63, 44100, 4096, 0.5))
	waitForCondition(t, 2*time.Second, func() bool {
		n, ok := emitter.lastActivePitch()
		return ok && n.Pitch.NearestMIDI == 64 && len(n.CandidateLocations) == 5
	}, "E4 on drop_d 24 frets should have 5 locations excluding string 6")

	got, _ := emitter.lastActivePitch()
	want := []music.FretLocation{
		{StringNumber: 1, Fret: 0},
		{StringNumber: 2, Fret: 5},
		{StringNumber: 3, Fret: 9},
		{StringNumber: 4, Fret: 14},
		{StringNumber: 5, Fret: 19},
	}
	if !slices.Equal(got.CandidateLocations, want) {
		t.Fatalf("drop_d E4 locations = %v, want %v", got.CandidateLocations, want)
	}
}

func TestUseCases_SustainedNoteEnharmonicESharp(t *testing.T) {
	t.Parallel()

	stream := newFakeStream(44100, 1)
	port := &fakeCapturePort{
		devices:    []audioapp.AudioInputDevice{{ID: testDev1, Name: testDeviceUSBGuitar, IsDefault: true, MaxChannels: 1}},
		nextStream: stream,
	}
	emitter := &fakeEmitter{}
	uc := audioapp.NewUseCases(port, emitter, &fakeSettingsReader{cfg: domainsettings.Default()}, music.NewDefaultCatalog())
	defer func() { _ = uc.Shutdown() }()

	if _, err := uc.StartDetection(context.Background(), audioapp.StartDetectionRequest{
		DeviceID: testDev1,
		Context: audioapp.DetectionContextRequest{
			ScaleActive: true,
			ScaleID:     "major_scale",
			RootKey:     "F#",
		},
	}); err != nil {
		t.Fatalf("StartDetection: %v", err)
	}

	// F3 (174.614 Hz, MIDI 53) in F# Major is E#3, degree 7.
	stream.push(synthMono(174.614, 44100, 4096, 0.5))
	waitForCondition(t, 2*time.Second, func() bool {
		n, ok := emitter.lastActivePitch()
		return ok && n.Pitch.NearestMIDI == 53 && n.NoteLabel == "E#"
	}, "F3 as E#3 in F# Major")

	eSharp, _ := emitter.lastActivePitch()
	wantE3Locs := []music.FretLocation{
		{StringNumber: 4, Fret: 3},
		{StringNumber: 5, Fret: 8},
		{StringNumber: 6, Fret: 13},
	}
	if eSharp.Octave != 3 || !eSharp.InSelectedScale || eSharp.MatchedDegree == nil || eSharp.MatchedDegree.Label != "7" || !slices.Equal(eSharp.CandidateLocations, wantE3Locs) {
		t.Fatalf("unexpected E#3 payload: %+v", eSharp)
	}
}

func TestUseCases_SustainedNoteEnharmonicCFlat(t *testing.T) {
	t.Parallel()

	stream := newFakeStream(44100, 1)
	port := &fakeCapturePort{
		devices:    []audioapp.AudioInputDevice{{ID: testDev1, Name: testDeviceUSBGuitar, IsDefault: true, MaxChannels: 1}},
		nextStream: stream,
	}
	emitter := &fakeEmitter{}
	uc := audioapp.NewUseCases(port, emitter, &fakeSettingsReader{cfg: domainsettings.Default()}, music.NewDefaultCatalog())
	defer func() { _ = uc.Shutdown() }()

	if _, err := uc.StartDetection(context.Background(), audioapp.StartDetectionRequest{
		DeviceID: testDev1,
		Context: audioapp.DetectionContextRequest{
			ScaleActive: true,
			ScaleID:     "natural_minor",
			RootKey:     "Eb",
		},
	}); err != nil {
		t.Fatalf("StartDetection: %v", err)
	}

	// B3 (246.942 Hz, MIDI 59) in Eb Natural Minor is Cb4, degree b6.
	stream.push(synthMono(246.942, 44100, 4096, 0.5))
	waitForCondition(t, 2*time.Second, func() bool {
		n, ok := emitter.lastActivePitch()
		return ok && n.Pitch.NearestMIDI == 59 && n.NoteLabel == "Cb"
	}, "B3 as Cb4 in Eb Natural Minor")

	cb4, _ := emitter.lastActivePitch()
	wantCb4Locs := []music.FretLocation{
		{StringNumber: 2, Fret: 0},
		{StringNumber: 3, Fret: 4},
		{StringNumber: 4, Fret: 9},
		{StringNumber: 5, Fret: 14},
		{StringNumber: 6, Fret: 19},
	}
	if cb4.Octave != 4 || !cb4.InSelectedScale || cb4.MatchedDegree == nil || cb4.MatchedDegree.Label != "b6" || !slices.Equal(cb4.CandidateLocations, wantCb4Locs) {
		t.Fatalf("unexpected Cb4 payload: %+v", cb4)
	}
}

func TestUseCases_SustainedNoteCustomReferenceA4(t *testing.T) {
	t.Parallel()

	stream := newFakeStream(44100, 1)
	port := &fakeCapturePort{
		devices:    []audioapp.AudioInputDevice{{ID: testDev1, Name: testDeviceUSBGuitar, IsDefault: true, MaxChannels: 1}},
		nextStream: stream,
	}
	emitter := &fakeEmitter{}
	cfg := domainsettings.Default()
	cfg.Audio.ReferenceA4Hz = 432.0
	uc := audioapp.NewUseCases(port, emitter, &fakeSettingsReader{cfg: cfg}, music.NewDefaultCatalog())
	defer func() { _ = uc.Shutdown() }()

	if _, err := uc.StartDetection(context.Background(), audioapp.StartDetectionRequest{DeviceID: testDev1}); err != nil {
		t.Fatalf("StartDetection: %v", err)
	}

	stream.push(synthMono(432.0, 44100, 4096, 0.5))
	waitForCondition(t, 2*time.Second, func() bool {
		n, ok := emitter.lastActivePitch()
		return ok && n.Pitch.NearestMIDI == 69
	}, "432Hz detected as A4 at ReferenceA4Hz=432")

	a4, _ := emitter.lastActivePitch()
	wantLocs := []music.FretLocation{
		{StringNumber: 1, Fret: 5},
		{StringNumber: 2, Fret: 10},
		{StringNumber: 3, Fret: 14},
		{StringNumber: 4, Fret: 19},
	}
	if math.Abs(a4.Pitch.Cents) > 2.0 || a4.NoteLabel != "A" || a4.Octave != 4 || !slices.Equal(a4.CandidateLocations, wantLocs) {
		t.Fatalf("unexpected A4@432 payload: %+v", a4)
	}
}

func TestEventThrottler_EmitsOnLocationSpellingAndOctaveChanges(t *testing.T) {
	t.Parallel()

	throttler := audioapp.NewEventThrottler(40 * time.Millisecond)
	t0 := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)

	base := audioapp.DetectedNote{
		Active: true,
		Pitch: domainaudio.DetectedPitch{
			FrequencyHz: 329.63,
			NearestMIDI: 64,
			Cents:       0,
			Confidence:  0.95,
			Stability:   0.98,
		},
		NoteLabel:          "E",
		Octave:             4,
		CandidateLocations: []music.FretLocation{{StringNumber: 1, Fret: 0}, {StringNumber: 2, Fret: 5}},
	}
	if !throttler.ShouldEmitPitch(t0, base) {
		t.Fatalf("expected initial active note to emit")
	}

	// Mutating caller's slice must not hide subsequent change.
	base.CandidateLocations[0] = music.FretLocation{StringNumber: 6, Fret: 99}

	withinInterval := t0.Add(10 * time.Millisecond)
	same := audioapp.DetectedNote{
		Active:             true,
		Pitch:              base.Pitch,
		NoteLabel:          "E",
		Octave:             4,
		CandidateLocations: []music.FretLocation{{StringNumber: 1, Fret: 0}, {StringNumber: 2, Fret: 5}},
	}
	if throttler.ShouldEmitPitch(withinInterval, same) {
		t.Fatalf("expected identical sustained note inside throttle window to be suppressed")
	}

	narrowed := same
	narrowed.CandidateLocations = []music.FretLocation{{StringNumber: 2, Fret: 5}}
	if !throttler.ShouldEmitPitch(withinInterval, narrowed) {
		t.Fatalf("expected CandidateLocations change to bypass throttling and emit immediately")
	}

	spelled := narrowed
	spelled.NoteLabel = "Fb"
	if !throttler.ShouldEmitPitch(withinInterval, spelled) {
		t.Fatalf("expected NoteLabel change to bypass throttling and emit immediately")
	}

	octaved := spelled
	octaved.Octave = 5
	if !throttler.ShouldEmitPitch(withinInterval, octaved) {
		t.Fatalf("expected Octave change to bypass throttling and emit immediately")
	}
}

func startFakeAudioSession(
	t *testing.T,
	cfg domainsettings.AppSettings,
	detCtx audioapp.DetectionContextRequest,
) (*audioapp.UseCases, *fakeStream, *fakeEmitter) {
	t.Helper()

	stream := newFakeStream(44100, 1)
	port := &fakeCapturePort{
		devices:    []audioapp.AudioInputDevice{{ID: testDev1, Name: testDeviceUSBGuitar, IsDefault: true, MaxChannels: 1}},
		nextStream: stream,
	}
	emitter := &fakeEmitter{}
	uc := audioapp.NewUseCases(port, emitter, &fakeSettingsReader{cfg: cfg}, music.NewDefaultCatalog())
	t.Cleanup(func() { _ = uc.Shutdown() })

	if _, err := uc.StartDetection(context.Background(), audioapp.StartDetectionRequest{
		DeviceID: testDev1,
		Context:  detCtx,
	}); err != nil {
		t.Fatalf("StartDetection: %v", err)
	}
	return uc, stream, emitter
}

func TestUseCases_SustainedNoteContextAndSettingsMusicalAccuracy(t *testing.T) {
	t.Parallel()

	t.Run("sustained E4 emits narrowed locations on StringRange update", func(t *testing.T) {
		t.Parallel()
		assertSustainedStringRangeNarrowing(t)
	})
	t.Run("sustained A2 updates locations on live tuning switch to drop_d", func(t *testing.T) {
		t.Parallel()
		assertLiveDropDA2Switch(t)
	})
	t.Run("tuning hot-reload updates E4 CandidateLocations on 24 frets", func(t *testing.T) {
		t.Parallel()
		assertLiveDropDE4TwentyFourFrets(t)
	})
	t.Run("enharmonic scale spelling and octave accuracy", func(t *testing.T) {
		t.Parallel()
		assertEnharmonicE3AndCb4(t)
	})
	t.Run("reference A4=432 maps 432Hz to A4 MIDI 69", func(t *testing.T) {
		t.Parallel()
		assertReference432MapsA4(t)
	})
}

func assertSustainedStringRangeNarrowing(t *testing.T) {
	t.Helper()

	uc, stream, emitter := startFakeAudioSession(t, domainsettings.Default(), audioapp.DetectionContextRequest{})
	stream.push(synthMono(329.63, 44100, 4096, 0.5))
	waitForCondition(t, 2*time.Second, func() bool {
		n, ok := emitter.lastActivePitch()
		return ok && len(n.CandidateLocations) == 5
	}, "initial 5 locations for chromatic E4")

	if err := uc.UpdateDetectionContext(audioapp.DetectionContextRequest{
		ScaleActive: false,
		StringRange: &music.StringRange{Min: 3, Max: 4},
	}); err != nil {
		t.Fatalf("UpdateDetectionContext: %v", err)
	}
	stream.push(synthMono(329.63, 44100, 2048, 0.5))
	want := []music.FretLocation{{StringNumber: 3, Fret: 9}, {StringNumber: 4, Fret: 14}}
	waitForCondition(t, 2*time.Second, func() bool {
		n, ok := emitter.lastActivePitch()
		return ok && slices.Equal(n.CandidateLocations, want)
	}, "updated 2 locations for chromatic E4 with StringRange 3..4")
}

func assertLiveDropDA2Switch(t *testing.T) {
	t.Helper()

	cfg := domainsettings.Default()
	cfg.Audio.InputDeviceID = testDev1
	uc, stream, emitter := startFakeAudioSession(t, cfg, audioapp.DetectionContextRequest{})

	stream.push(synthMono(110.00, 44100, 4096, 0.5))
	wantStd := []music.FretLocation{{StringNumber: 5, Fret: 0}, {StringNumber: 6, Fret: 5}}
	waitForCondition(t, 2*time.Second, func() bool {
		n, ok := emitter.lastActivePitch()
		return ok && slices.Equal(n.CandidateLocations, wantStd)
	}, "standard_6 A2 locations")

	cfg.Fretboard.TuningID = "drop_d"
	uc.OnSettingsUpdated(context.Background(), cfg)
	stream.push(synthMono(110.00, 44100, 2048, 0.5))
	wantDropD := []music.FretLocation{{StringNumber: 5, Fret: 0}, {StringNumber: 6, Fret: 7}}
	waitForCondition(t, 2*time.Second, func() bool {
		n, ok := emitter.lastActivePitch()
		return ok && slices.Equal(n.CandidateLocations, wantDropD)
	}, "drop_d A2 locations")
}

func assertLiveDropDE4TwentyFourFrets(t *testing.T) {
	t.Helper()

	cfg := domainsettings.Default()
	cfg.Fretboard.FretCount = 24
	cfg.Fretboard.TuningID = "standard_6"
	uc, stream, emitter := startFakeAudioSession(t, cfg, audioapp.DetectionContextRequest{})

	stream.push(synthMono(329.63, 44100, 4096, 0.5))
	waitForCondition(t, 2*time.Second, func() bool {
		n, ok := emitter.lastActivePitch()
		return ok && n.Pitch.NearestMIDI == 64 && len(n.CandidateLocations) == 6
	}, "E4 on standard_6 24 frets should have 6 locations including {6,24}")

	emitter.reset()
	cfg.Fretboard.TuningID = "drop_d"
	uc.OnSettingsUpdated(context.Background(), cfg)
	stream.push(synthMono(329.63, 44100, 4096, 0.5))
	want := []music.FretLocation{
		{StringNumber: 1, Fret: 0},
		{StringNumber: 2, Fret: 5},
		{StringNumber: 3, Fret: 9},
		{StringNumber: 4, Fret: 14},
		{StringNumber: 5, Fret: 19},
	}
	waitForCondition(t, 2*time.Second, func() bool {
		n, ok := emitter.lastActivePitch()
		return ok && n.Pitch.NearestMIDI == 64 && slices.Equal(n.CandidateLocations, want)
	}, "E4 on drop_d 24 frets should have 5 locations excluding string 6")
}

func waitForSpelledDegree(t *testing.T, emitter *fakeEmitter, wantMIDI uint8, wantLabel string, wantOctave int, wantDegree, desc string) {
	t.Helper()

	waitForCondition(t, 2*time.Second, func() bool {
		n, ok := emitter.lastActivePitch()
		return ok && n.Pitch.NearestMIDI == wantMIDI && n.NoteLabel == wantLabel && n.Octave == wantOctave &&
			n.InSelectedScale && n.MatchedDegree != nil && n.MatchedDegree.Label == wantDegree
	}, desc)
}

func assertEnharmonicE3AndCb4(t *testing.T) {
	t.Helper()

	uc, stream, emitter := startFakeAudioSession(t, domainsettings.Default(), audioapp.DetectionContextRequest{
		ScaleActive: true,
		ScaleID:     "major_scale",
		RootKey:     "F#",
	})

	stream.push(synthMono(174.614, 44100, 4096, 0.5))
	waitForSpelledDegree(t, emitter, 53, "E#", 3, "7", "F3 as E#3 degree 7 in F# Major")

	emitter.reset()
	if err := uc.UpdateDetectionContext(audioapp.DetectionContextRequest{
		ScaleActive: true,
		ScaleID:     "natural_minor",
		RootKey:     "Eb",
	}); err != nil {
		t.Fatalf("UpdateDetectionContext: %v", err)
	}
	stream.push(synthMono(246.942, 44100, 4096, 0.5))
	waitForSpelledDegree(t, emitter, 59, "Cb", 4, "b6", "B3 as Cb4 degree b6 in Eb Natural Minor")
}

func assertReference432MapsA4(t *testing.T) {
	t.Helper()

	cfg := domainsettings.Default()
	cfg.Audio.ReferenceA4Hz = 432.0
	_, stream, emitter := startFakeAudioSession(t, cfg, audioapp.DetectionContextRequest{})

	stream.push(synthMono(432.0, 44100, 4096, 0.5))
	wantLocs := []music.FretLocation{
		{StringNumber: 1, Fret: 5},
		{StringNumber: 2, Fret: 10},
		{StringNumber: 3, Fret: 14},
		{StringNumber: 4, Fret: 19},
	}
	waitForCondition(t, 2*time.Second, func() bool {
		n, ok := emitter.lastActivePitch()
		return ok && n.Pitch.NearestMIDI == 69 && n.NoteLabel == "A" && n.Octave == 4 &&
			math.Abs(n.Pitch.Cents) < 2.0 && slices.Equal(n.CandidateLocations, wantLocs)
	}, "432Hz mapped to A4 with A4=432 reference")
}
