package audio

import (
	"context"
	"errors"
	"fmt"
	"fretless/internal/domain"
	"fretless/internal/domain/music"
	"math"
	"sync"
	"sync/atomic"
	"time"

	domainaudio "fretless/internal/domain/audio"
	domainsettings "fretless/internal/domain/settings"
)

const (
	defaultWatchdogTimeout = 750 * time.Millisecond
	workerPollInterval     = 5 * time.Millisecond
	watchdogCheckInterval  = 50 * time.Millisecond
	maxDeviceIDLen         = 512
	maxDeviceNameLen       = 256
	preferredRateHz        = 44100
)

// StartDetectionRequest configures starting a live audio detection session.
type StartDetectionRequest struct {
	DeviceID     string
	FallbackName string
	Context      DetectionContextRequest
}

type detectionContextSnapshot struct {
	scaleActive   bool
	scaleID       string
	rootKey       string
	scaleInstance *music.ScaleInstance
	stringRange   *music.StringRange
}

type runtimeDSPConfig struct {
	thresholdDB         float64
	referenceA4Hz       float64
	channelMode         domainsettings.ChannelMode
	instrument          music.InstrumentConfig
	preferredAccidental string
}

// UseCases coordinates live audio capture, DSP pitch tracking, settings hot-reload,
// disconnect recovery, and music-theory fretboard projection.
type UseCases struct {
	capture  AudioCapturePort
	emitter  EventEmitter
	settings SettingsReader
	catalog  MusicCatalog

	nowFn           func() time.Time
	watchdogTimeout time.Duration

	mu              sync.Mutex
	status          DetectionStatus
	stream          AudioStream
	requestedDevID  string
	workerCancel    context.CancelFunc
	wg              sync.WaitGroup
	sessionSeq      uint64
	activeSessionID uint64

	detCtx atomic.Pointer[detectionContextSnapshot]
	dspCfg atomic.Pointer[runtimeDSPConfig]
}

// NewUseCases constructs an audio UseCases coordinator with explicit dependencies.
func NewUseCases(capture AudioCapturePort, emitter EventEmitter, settings SettingsReader, catalog MusicCatalog) *UseCases {
	uc := &UseCases{
		capture:         capture,
		emitter:         emitter,
		settings:        settings,
		catalog:         catalog,
		nowFn:           time.Now,
		watchdogTimeout: defaultWatchdogTimeout,
		status:          DetectionStatus{Status: domainaudio.StatusIdle},
	}
	uc.detCtx.Store(&detectionContextSnapshot{})
	return uc
}

// SetWatchdogTimeout overrides the frame heartbeat timeout (used by tests).
func (uc *UseCases) SetWatchdogTimeout(d time.Duration) {
	uc.mu.Lock()
	defer uc.mu.Unlock()
	if d > 0 {
		uc.watchdogTimeout = d
	}
}

// ListInputDevices returns OS-visible audio capture devices.
func (uc *UseCases) ListInputDevices() ([]AudioInputDevice, error) {
	return uc.capture.ListInputDevices()
}

// GetStatus returns the current audio engine status snapshot.
func (uc *UseCases) GetStatus() DetectionStatus {
	uc.mu.Lock()
	defer uc.mu.Unlock()
	return uc.status
}

// StartDetection validates inputs, opens the capture stream, and starts the DSP worker goroutine.
func (uc *UseCases) StartDetection(ctx context.Context, req StartDetectionRequest) (DetectionStatus, error) {
	if err := validateStartRequest(req); err != nil {
		return DetectionStatus{}, err
	}

	appSettings, err := uc.settings.GetSettings(ctx)
	if err != nil {
		return DetectionStatus{}, fmt.Errorf("load settings for audio start: %w", err)
	}

	dspCfg, err := uc.buildRuntimeConfig(appSettings)
	if err != nil {
		return DetectionStatus{}, err
	}
	detSnap, err := uc.buildDetectionSnapshot(req.Context, len(dspCfg.instrument.Tuning.Strings))
	if err != nil {
		return DetectionStatus{}, err
	}

	uc.mu.Lock()
	_ = uc.stopLocked(true)

	devID := req.DeviceID
	fallbackName := req.FallbackName
	if devID == "" {
		devID = appSettings.Audio.InputDeviceID
		if fallbackName == "" {
			fallbackName = appSettings.Audio.InputDeviceName
		}
	}

	stream, dev, warning, err := uc.capture.OpenStream(StreamOpenRequest{
		DeviceID:        devID,
		FallbackName:    fallbackName,
		PreferredRateHz: preferredRateHz,
	})
	if err != nil {
		st := statusFromError(err)
		uc.status = st
		uc.mu.Unlock()
		uc.emitStatus(st)
		return st, err
	}

	uc.dspCfg.Store(dspCfg)
	uc.detCtx.Store(detSnap)
	st := uc.startWorkerLocked(stream, dev, devID, warning)
	uc.mu.Unlock()

	uc.emitStatus(st)
	return st, nil
}

// StopDetection stops the active DSP worker and capture stream idempotently.
func (uc *UseCases) StopDetection() error {
	uc.mu.Lock()
	wasActive := uc.stream != nil || uc.status.Status != domainaudio.StatusIdle
	err := uc.stopLocked(true)
	st := DetectionStatus{Status: domainaudio.StatusIdle}
	uc.status = st
	uc.mu.Unlock()

	if wasActive {
		uc.emitClearedOutputs()
		uc.emitStatus(st)
	}

	return err
}

// UpdateDetectionContext atomically swaps scale comparison and string-range filters without restarting audio.
func (uc *UseCases) UpdateDetectionContext(req DetectionContextRequest) error {
	cfg := uc.dspCfg.Load()
	stringCount := 6
	if cfg != nil && len(cfg.instrument.Tuning.Strings) > 0 {
		stringCount = len(cfg.instrument.Tuning.Strings)
	}
	snap, err := uc.buildDetectionSnapshot(req, stringCount)
	if err != nil {
		return err
	}
	uc.detCtx.Store(snap)
	return nil
}

// OnSettingsUpdated hot-reloads non-hardware DSP settings atomically and restarts capture only if inputDeviceId changed.
func (uc *UseCases) OnSettingsUpdated(_ context.Context, next domainsettings.AppSettings) {
	dspCfg, err := uc.buildRuntimeConfig(next)
	if err != nil {
		return
	}
	uc.dspCfg.Store(dspCfg)

	uc.mu.Lock()
	if uc.stream == nil || uc.status.Status != domainaudio.StatusListening {
		uc.mu.Unlock()
		return
	}
	if next.Audio.InputDeviceID == uc.requestedDevID {
		uc.mu.Unlock()
		return
	}

	_ = uc.stopLocked(true)
	stream, dev, warning, openErr := uc.capture.OpenStream(StreamOpenRequest{
		DeviceID:        next.Audio.InputDeviceID,
		FallbackName:    next.Audio.InputDeviceName,
		PreferredRateHz: preferredRateHz,
	})
	if openErr != nil {
		st := statusFromError(openErr)
		uc.status = st
		uc.mu.Unlock()
		uc.emitClearedOutputs()
		uc.emitStatus(st)
		return
	}

	st := uc.startWorkerLocked(stream, dev, next.Audio.InputDeviceID, warning)
	uc.mu.Unlock()
	uc.emitStatus(st)
}

// Shutdown stops any active capture worker and closes the underlying audio port.
func (uc *UseCases) Shutdown() error {
	uc.mu.Lock()
	stopErr := uc.stopLocked(true)
	uc.status = DetectionStatus{Status: domainaudio.StatusIdle}
	uc.mu.Unlock()

	closeErr := uc.capture.Close()
	if stopErr != nil {
		return stopErr
	}

	return closeErr
}

func (uc *UseCases) startWorkerLocked(stream AudioStream, dev AudioInputDevice, requestedDevID, warning string) DetectionStatus {
	workerCtx, cancel := context.WithCancel(context.Background())
	uc.sessionSeq++
	sessionID := uc.sessionSeq
	uc.activeSessionID = sessionID
	uc.stream = stream
	uc.requestedDevID = requestedDevID
	uc.workerCancel = cancel

	st := DetectionStatus{
		Status:     domainaudio.StatusListening,
		DeviceID:   dev.ID,
		DeviceName: dev.Name,
		SampleRate: stream.SampleRate(),
		Channels:   stream.Channels(),
		WarningMsg: warning,
	}
	uc.status = st

	timeout := uc.watchdogTimeout
	uc.wg.Go(func() {
		uc.runWorker(workerCtx, sessionID, stream, timeout)
	})

	return st
}

func (uc *UseCases) stopLocked(wait bool) error {
	cancel := uc.workerCancel
	stream := uc.stream
	uc.workerCancel = nil
	uc.stream = nil
	uc.requestedDevID = ""
	uc.activeSessionID++

	if cancel != nil {
		cancel()
	}
	var closeErr error
	if stream != nil {
		closeErr = stream.Close()
	}
	if wait && cancel != nil {
		uc.mu.Unlock()
		uc.wg.Wait()
		uc.mu.Lock()
	}

	return closeErr
}

type workerState struct {
	extractor   *ChannelExtractor
	dc          *domainaudio.DCBlocker
	hpf         *domainaudio.BiquadFilter
	lpf         *domainaudio.BiquadFilter
	gate        *domainaudio.NoiseGate
	yin         *domainaudio.YINEstimator
	stability   *domainaudio.StabilityFilter
	throttler   *EventThrottler
	hopRaw      []float32
	hopMono     []float32
	analysisBuf []float32
	sampleRate  int
	channels    int
	hasPrevMIDI bool
	prevMIDI    uint8
}

func newWorkerState(sampleRate, channels int, thresholdDB float64) *workerState {
	if channels < 1 {
		channels = 1
	}
	if sampleRate <= 0 {
		sampleRate = preferredRateHz
	}

	return &workerState{
		extractor:   NewChannelExtractor(),
		dc:          domainaudio.NewDCBlocker(domainaudio.DefaultDCBlockR),
		hpf:         domainaudio.NewHighPassFilter(float64(sampleRate), domainaudio.DefaultHPFCutoffHz),
		lpf:         domainaudio.NewLowPassFilter(float64(sampleRate), domainaudio.DefaultLPFCutoffHz),
		gate:        domainaudio.NewNoiseGate(thresholdDB, domainaudio.DefaultGateCloseMarginDB),
		yin:         domainaudio.NewYINEstimator(domainaudio.DefaultYINConfig()),
		stability:   domainaudio.NewStabilityFilter(domainaudio.DefaultStabilityConfig()),
		throttler:   NewEventThrottler(defaultMinEmitInterval),
		hopRaw:      make([]float32, domainaudio.DefaultHopSize*channels),
		hopMono:     make([]float32, domainaudio.DefaultHopSize),
		analysisBuf: make([]float32, domainaudio.DefaultWindowSize),
		sampleRate:  sampleRate,
		channels:    channels,
	}
}

func (w *workerState) resetOnOverrun() {
	w.dc.Reset()
	w.hpf.Reset()
	w.lpf.Reset()
	w.stability.Reset()
	w.hasPrevMIDI = false
}

func (uc *UseCases) runWorker(ctx context.Context, sessionID uint64, stream AudioStream, watchdogTimeout time.Duration) {
	cfg := uc.dspCfg.Load()
	threshold := -45.0
	if cfg != nil {
		threshold = cfg.thresholdDB
	}
	ws := newWorkerState(stream.SampleRate(), stream.Channels(), threshold)
	buffered := 0

	pollTicker := time.NewTicker(workerPollInterval)
	defer pollTicker.Stop()
	lastWatchdogCheck := uc.nowFn()

	for {
		select {
		case <-ctx.Done():
			return
		case <-stream.StoppedCh():
			uc.handleDisconnect(sessionID, stream)
			return
		case <-pollTicker.C:
			if stream.TakeOverruns() > 0 {
				ws.resetOnOverrun()
				buffered = 0
			}

			buffered = uc.drainAvailableHops(stream, ws, buffered)

			now := uc.nowFn()
			if now.Sub(lastWatchdogCheck) >= watchdogCheckInterval {
				lastWatchdogCheck = now
				lastFrame := stream.LastFrameUnixNano()
				if lastFrame > 0 && now.UnixNano()-lastFrame > watchdogTimeout.Nanoseconds() {
					uc.handleDisconnect(sessionID, stream)
					return
				}
			}
		}
	}
}

func (uc *UseCases) drainAvailableHops(stream AudioStream, ws *workerState, buffered int) int {
	for {
		needed := len(ws.hopRaw) - buffered
		n := stream.Read(ws.hopRaw[buffered : buffered+needed])
		if n == 0 {
			return buffered
		}
		buffered += n
		if buffered < len(ws.hopRaw) {
			return buffered
		}

		uc.processHop(ws)
		buffered = 0
	}
}

func (uc *UseCases) processHop(ws *workerState) {
	cfg := uc.dspCfg.Load()
	if cfg == nil {
		return
	}
	detSnap := uc.detCtx.Load()
	now := uc.nowFn()

	ws.extractor.Extract(ws.hopRaw, ws.hopMono, ws.channels, cfg.channelMode)

	level := domainaudio.ComputeAudioLevel(ws.hopMono)
	if ws.throttler.ShouldEmitLevel(now, false) && uc.emitter != nil {
		uc.emitter.EmitLevel(level)
	}

	// Condition incoming hop sequentially to preserve filter state across hops.
	ws.dc.ProcessInPlace(ws.hopMono)
	ws.hpf.ProcessInPlace(ws.hopMono)
	ws.lpf.ProcessInPlace(ws.hopMono)

	// Shift sliding analysis buffer left by one hop and append conditioned samples.
	hop := domainaudio.DefaultHopSize
	copy(ws.analysisBuf, ws.analysisBuf[hop:])
	copy(ws.analysisBuf[len(ws.analysisBuf)-hop:], ws.hopMono)

	ws.gate.SetOpenDB(cfg.thresholdDB)
	gateOpen := ws.gate.Update(level.DB)

	var est domainaudio.PitchEstimate
	if gateOpen {
		est = ws.yin.Estimate(ws.analysisBuf, ws.sampleRate)
	}

	stab := ws.stability.Process(est, level.DB, gateOpen)
	if !stab.Locked {
		ws.hasPrevMIDI = false
		inactive := DetectedNote{Active: false}
		if ws.throttler.ShouldEmitPitch(now, inactive) && uc.emitter != nil {
			uc.emitter.EmitPitch(inactive)
		}
		return
	}

	note, ok := mapDetectedNote(ws, stab, cfg, detSnap, now)
	if !ok {
		return
	}
	if ws.throttler.ShouldEmitPitch(now, note) && uc.emitter != nil {
		uc.emitter.EmitPitch(note)
	}
}

func mapDetectedNote(
	ws *workerState,
	stab domainaudio.StabilityResult,
	cfg *runtimeDSPConfig,
	detSnap *detectionContextSnapshot,
	now time.Time,
) (DetectedNote, bool) {
	exactMIDI, _, _, err := music.FreqToMIDI(music.FrequencyHz(stab.FrequencyHz), cfg.referenceA4Hz)
	if err != nil {
		return DetectedNote{}, false
	}

	midi := ws.stability.SemitoneHysteresis(exactMIDI, ws.prevMIDI, ws.hasPrevMIDI)
	ws.prevMIDI = midi
	ws.hasPrevMIDI = true

	cents, err := music.CentsOffset(music.FrequencyHz(stab.FrequencyHz), music.MIDINote(midi), cfg.referenceA4Hz)
	if err != nil {
		return DetectedNote{}, false
	}
	cents = clampCents(cents)

	locations := music.LocationsForPitch(cfg.instrument, music.MIDINote(midi))
	if detSnap != nil && detSnap.stringRange != nil {
		filtered := make([]music.FretLocation, 0, len(locations))
		for _, loc := range locations {
			if loc.StringNumber >= detSnap.stringRange.Min && loc.StringNumber <= detSnap.stringRange.Max {
				filtered = append(filtered, loc)
			}
		}
		locations = filtered
	}
	if locations == nil {
		locations = []music.FretLocation{}
	}

	pc := music.MIDINote(midi).PitchClass()
	noteLabel := music.FormatPitchClass(pc, cfg.preferredAccidental)
	spelled, parseErr := music.ParseSpelledNote(noteLabel)
	if parseErr != nil {
		spelled = music.SpelledNote{Letter: music.LetterC}
	}

	scaleActive := detSnap != nil && detSnap.scaleInstance != nil
	inScale := false
	var matchedDegree *music.ScaleDegree
	if scaleActive {
		if scaleNote, found := detSnap.scaleInstance.NoteOf(pc); found {
			inScale = true
			spelled = scaleNote.Spelled
			noteLabel = spelled.String()
			degCopy := scaleNote.Degree
			matchedDegree = &degCopy
		}
	}

	return DetectedNote{
		Active: true,
		Pitch: domainaudio.DetectedPitch{
			FrequencyHz: stab.FrequencyHz,
			NearestMIDI: midi,
			Cents:       cents,
			Confidence:  stab.Confidence,
			Stability:   stab.Stability,
			Timestamp:   now.UTC(),
		},
		PitchClass:         pc,
		SpelledNote:        spelled,
		Octave:             spelled.SpelledOctave(music.MIDINote(midi)),
		NoteLabel:          noteLabel,
		ScaleActive:        scaleActive,
		InSelectedScale:    inScale,
		MatchedDegree:      matchedDegree,
		CandidateLocations: locations,
	}, true
}

func (uc *UseCases) handleDisconnect(sessionID uint64, stream AudioStream) {
	uc.mu.Lock()
	if uc.activeSessionID != sessionID {
		uc.mu.Unlock()
		return
	}
	uc.stream = nil
	uc.workerCancel = nil
	uc.requestedDevID = ""
	st := DetectionStatus{
		Status:    domainaudio.StatusError,
		ErrorCode: domainaudio.ErrCodeDeviceDisconnected,
		ErrorMsg:  "audio input device was disconnected; reconnect and start detection again",
	}
	uc.status = st
	uc.mu.Unlock()

	_ = stream.Close()
	uc.emitClearedOutputs()
	uc.emitStatus(st)
}

func (uc *UseCases) buildRuntimeConfig(s domainsettings.AppSettings) (*runtimeDSPConfig, error) {
	tuning, err := uc.catalog.GetTuning(s.Fretboard.TuningID)
	if err != nil {
		return nil, err
	}

	return &runtimeDSPConfig{
		thresholdDB:         s.Audio.DetectionThreshold,
		referenceA4Hz:       s.Audio.ReferenceA4Hz,
		channelMode:         s.Audio.ChannelMode,
		instrument:          music.InstrumentConfig{Tuning: tuning, FretCount: s.Fretboard.FretCount},
		preferredAccidental: string(s.Fretboard.PreferredAccidental),
	}, nil
}

func (uc *UseCases) buildDetectionSnapshot(req DetectionContextRequest, stringCount int) (*detectionContextSnapshot, error) {
	snap := &detectionContextSnapshot{
		scaleActive: req.ScaleActive,
		scaleID:     req.ScaleID,
		rootKey:     req.RootKey,
	}

	if req.StringRange != nil {
		if err := req.StringRange.Validate(stringCount); err != nil {
			return nil, err
		}
		srCopy := *req.StringRange
		snap.stringRange = &srCopy
	}

	if req.ScaleActive {
		root, err := music.ParseSpelledNote(req.RootKey)
		if err != nil {
			return nil, err
		}
		inst, err := uc.catalog.InstantiateScale(req.ScaleID, root)
		if err != nil {
			return nil, err
		}
		snap.scaleInstance = &inst
	}

	return snap, nil
}

func (uc *UseCases) emitStatus(st DetectionStatus) {
	if uc.emitter != nil {
		uc.emitter.EmitStatus(st)
	}
}

func (uc *UseCases) emitClearedOutputs() {
	if uc.emitter == nil {
		return
	}
	uc.emitter.EmitPitch(DetectedNote{Active: false})
	uc.emitter.EmitLevel(domainaudio.AudioLevel{
		RMS:     0,
		DB:      domainaudio.SilenceFloorDB,
		Clipped: false,
	})
}

func validateStartRequest(req StartDetectionRequest) error {
	if len(req.DeviceID) > maxDeviceIDLen {
		return fmt.Errorf("%w: deviceId exceeds %d characters", domain.ErrInvalidInput, maxDeviceIDLen)
	}
	if len(req.FallbackName) > maxDeviceNameLen {
		return fmt.Errorf("%w: fallbackDeviceName exceeds %d characters", domain.ErrInvalidInput, maxDeviceNameLen)
	}

	return nil
}

func statusFromError(err error) DetectionStatus {
	code := domainaudio.ErrCodeStreamFailed
	msg := "audio input is currently unavailable"
	if ae, ok := errors.AsType[*domainaudio.AudioError](err); ok {
		code = ae.Code
		if ae.Message != "" {
			msg = ae.Message
		}
	}

	return DetectionStatus{
		Status:    domainaudio.StatusError,
		ErrorCode: code,
		ErrorMsg:  msg,
	}
}

func clampCents(c float64) float64 {
	if math.IsNaN(c) || math.IsInf(c, 0) {
		return 0
	}
	if c > 50 {
		return 50
	}
	if c < -50 {
		return -50
	}

	return c
}
