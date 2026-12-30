package audio

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	audioapp "fretless/internal/application/audio"
	domainaudio "fretless/internal/domain/audio"

	"github.com/gen2brain/malgo"
)

const (
	preferredRate44100    = 44100
	preferredRate48000    = 48000
	defaultScratchSamples = 16384
	bytesPerFloat32Sample = 4
)

var _ audioapp.AudioCapturePort = (*MalgoEngine)(nil)

// MalgoEngine isolates github.com/gen2brain/malgo behind application audio ports.
type MalgoEngine struct {
	mu     sync.Mutex
	ctx    *malgo.AllocatedContext
	closed bool
}

// NewMalgoEngine constructs a lazily initialized MalgoEngine.
func NewMalgoEngine() *MalgoEngine {
	return &MalgoEngine{}
}

func (e *MalgoEngine) ensureContextLocked() (*malgo.AllocatedContext, error) {
	if e.closed {
		return nil, &domainaudio.AudioError{
			Code:    domainaudio.ErrCodeStreamFailed,
			Message: "audio engine is closed",
		}
	}
	if e.ctx != nil {
		return e.ctx, nil
	}

	ctx, err := malgo.InitContext(nil, malgo.ContextConfig{}, nil)
	if err != nil {
		return nil, mapMalgoError(err, "failed to initialize audio subsystem")
	}
	e.ctx = ctx

	return ctx, nil
}

// ListInputDevices enumerates OS-visible audio capture devices and their capabilities.
func (e *MalgoEngine) ListInputDevices() ([]audioapp.AudioInputDevice, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	ctx, err := e.ensureContextLocked()
	if err != nil {
		return nil, err
	}

	raw, err := ctx.Devices(malgo.Capture)
	if err != nil {
		return nil, mapMalgoError(err, "failed to enumerate audio input devices")
	}

	devices := make([]audioapp.AudioInputDevice, 0, len(raw))
	for _, info := range raw {
		fullInfo := info
		if detailed, infoErr := ctx.DeviceInfo(malgo.Capture, info.ID, malgo.Shared); infoErr == nil {
			fullInfo = detailed
		}
		devices = append(devices, toAudioInputDevice(fullInfo))
	}

	return devices, nil
}

// OpenStream opens a capture stream for the requested device (or default when DeviceID is empty).
func (e *MalgoEngine) OpenStream(req audioapp.StreamOpenRequest) (audioapp.AudioStream, audioapp.AudioInputDevice, string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	ctx, err := e.ensureContextLocked()
	if err != nil {
		return nil, audioapp.AudioInputDevice{}, "", err
	}

	raw, err := ctx.Devices(malgo.Capture)
	if err != nil {
		return nil, audioapp.AudioInputDevice{}, "", mapMalgoError(err, "failed to enumerate audio input devices")
	}
	if len(raw) == 0 {
		return nil, audioapp.AudioInputDevice{}, "", &domainaudio.AudioError{
			Code:    domainaudio.ErrCodeNoDevices,
			Message: "no audio input devices were found",
		}
	}

	selected, useDefault, warning, err := selectDevice(raw, req.DeviceID, req.FallbackName)
	if err != nil {
		return nil, audioapp.AudioInputDevice{}, "", err
	}

	if detailed, infoErr := ctx.DeviceInfo(malgo.Capture, selected.ID, malgo.Shared); infoErr == nil {
		selected = detailed
	}
	meta := toAudioInputDevice(selected)

	channels := min(max(meta.MaxChannels, 1), 2)
	sampleRate := chooseSampleRate(req.PreferredRateHz, meta.SupportedRates)

	stream, err := openMalgoStream(ctx, selected.ID, useDefault, channels, sampleRate, req.PeriodSizeFrames)
	if err != nil {
		return nil, audioapp.AudioInputDevice{}, "", err
	}

	return stream, meta, warning, nil
}

// Close uninitializes and frees the underlying malgo context exactly once.
func (e *MalgoEngine) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.closed = true
	if e.ctx == nil {
		return nil
	}

	err := e.ctx.Uninit()
	e.ctx.Free()
	e.ctx = nil
	if err != nil {
		return mapMalgoError(err, "failed to close audio subsystem")
	}

	return nil
}

func toAudioInputDevice(info malgo.DeviceInfo) audioapp.AudioInputDevice {
	maxCh := 0
	var rates []int
	for _, f := range info.Formats {
		if int(f.Channels) > maxCh {
			maxCh = int(f.Channels)
		}
		if f.SampleRate > 0 && !slices.Contains(rates, int(f.SampleRate)) {
			rates = append(rates, int(f.SampleRate))
		}
	}
	if maxCh == 0 {
		maxCh = 1
	}
	slices.Sort(rates)

	return audioapp.AudioInputDevice{
		ID:             info.ID.String(),
		Name:           info.Name(),
		IsDefault:      info.IsDefault != 0,
		MaxChannels:    maxCh,
		SupportedRates: rates,
	}
}

func selectDevice(raw []malgo.DeviceInfo, deviceID, fallbackName string) (malgo.DeviceInfo, bool, string, error) {
	if deviceID == "" {
		for _, info := range raw {
			if info.IsDefault != 0 {
				return info, true, "", nil
			}
		}
		return raw[0], true, "", nil
	}

	if targetID, err := malgo.ParseDeviceID(deviceID); err == nil {
		for _, info := range raw {
			if info.ID == targetID {
				return info, false, "", nil
			}
		}
	}

	if fallbackName != "" {
		for _, info := range raw {
			if info.Name() == fallbackName {
				warning := fmt.Sprintf("Saved audio device ID changed; matched %q by name.", fallbackName)
				return info, false, warning, nil
			}
		}
	}

	return malgo.DeviceInfo{}, false, "", &domainaudio.AudioError{
		Code:    domainaudio.ErrCodeDeviceNotFound,
		Message: "selected audio input device was not found",
	}
}

func chooseSampleRate(preferred int, supported []int) int {
	if preferred == preferredRate44100 || preferred == preferredRate48000 {
		if len(supported) == 0 || slices.Contains(supported, preferred) {
			return preferred
		}
	}
	if slices.Contains(supported, preferredRate44100) {
		return preferredRate44100
	}
	if slices.Contains(supported, preferredRate48000) {
		return preferredRate48000
	}

	return preferredRate44100
}

func openMalgoStream(
	ctx *malgo.AllocatedContext,
	deviceID malgo.DeviceID,
	useDefault bool,
	channels, sampleRate, periodFrames int,
) (*MalgoStream, error) {
	stream := &MalgoStream{
		ring:            NewFloat32RingBuffer(DefaultRingBufferCapacity),
		stopCh:          make(chan struct{}, 1),
		callbackScratch: make([]float32, defaultScratchSamples),
	}
	stream.lastFrameUnixNano.Store(time.Now().UnixNano())

	devCfg := buildDeviceConfig(deviceID, useDefault, channels, sampleRate, periodFrames)
	callbacks := malgo.DeviceCallbacks{
		Data: stream.onData,
		Stop: stream.onStop,
	}

	dev, err := malgo.InitDevice(ctx.Context, devCfg, callbacks)
	if err != nil {
		// Retry once with backend default sample rate on format negotiation errors.
		devCfg.SampleRate = 0
		dev, err = malgo.InitDevice(ctx.Context, devCfg, callbacks)
		if err != nil {
			return nil, mapMalgoError(err, "failed to open audio input device")
		}
	}

	stream.device = dev
	stream.channels = int(dev.CaptureChannels())
	if stream.channels < 1 {
		stream.channels = channels
	}
	stream.sampleRate = int(dev.SampleRate())
	if stream.sampleRate < 1 {
		stream.sampleRate = sampleRate
	}

	if err := dev.Start(); err != nil {
		dev.Uninit()
		return nil, mapMalgoError(err, "failed to start audio capture stream")
	}

	return stream, nil
}

func buildDeviceConfig(deviceID malgo.DeviceID, useDefault bool, channels, sampleRate, periodFrames int) malgo.DeviceConfig {
	devCfg := malgo.DefaultDeviceConfig(malgo.Capture)
	devCfg.Capture.Format = malgo.FormatF32
	devCfg.Capture.Channels = uint32(max(min(channels, 2), 1))
	devCfg.Capture.ShareMode = malgo.Shared
	if !useDefault {
		devCfg.Capture.DeviceID = deviceID.Pointer()
	}
	if sampleRate > 0 {
		devCfg.SampleRate = uint32(min(sampleRate, math.MaxUint32))
	}
	if periodFrames > 0 {
		devCfg.PeriodSizeInFrames = uint32(min(periodFrames, math.MaxUint32))
	}

	return devCfg
}

// MalgoStream wraps an initialized malgo capture device and lock-free ring buffer.
type MalgoStream struct {
	device              *malgo.Device
	ring                *Float32RingBuffer
	sampleRate          int
	channels            int
	callbackScratch     []float32
	lastFrameUnixNano   atomic.Int64
	closing             atomic.Bool
	stoppedUnexpectedly atomic.Bool
	stopCh              chan struct{}
	closeOnce           sync.Once
}

// SampleRate returns the negotiated capture sample rate in Hz.
func (s *MalgoStream) SampleRate() int {
	return s.sampleRate
}

// Channels returns the negotiated capture channel count.
func (s *MalgoStream) Channels() int {
	return s.channels
}

// Read drains available interleaved PCM samples into dst.
func (s *MalgoStream) Read(dst []float32) int {
	return s.ring.Read(dst)
}

// TakeOverruns returns and resets the count of dropped callback chunks.
func (s *MalgoStream) TakeOverruns() uint64 {
	return s.ring.TakeOverruns()
}

// LastFrameUnixNano returns the Unix nanosecond timestamp of the last audio callback frame.
func (s *MalgoStream) LastFrameUnixNano() int64 {
	return s.lastFrameUnixNano.Load()
}

// StoppedCh notifies the worker goroutine if the backend stops unexpectedly.
func (s *MalgoStream) StoppedCh() <-chan struct{} {
	return s.stopCh
}

// Close stops and uninitializes the capture device safely outside callbacks.
func (s *MalgoStream) Close() error {
	var stopErr error
	s.closeOnce.Do(func() {
		s.closing.Store(true)
		if s.device != nil {
			stopErr = s.device.Stop()
			s.device.Uninit()
			s.device = nil
		}
	})
	if stopErr != nil {
		return mapMalgoError(stopErr, "failed to stop audio capture stream")
	}

	return nil
}

// onData runs on the real-time OS audio thread: no locks, no logging, no IPC, no device Stop/Uninit.
func (s *MalgoStream) onData(_, pInput []byte, frameCount uint32) {
	if s.closing.Load() || frameCount == 0 || len(pInput) == 0 {
		return
	}

	totalSamples := int(frameCount) * s.channels
	maxFromBytes := len(pInput) / bytesPerFloat32Sample
	if totalSamples > maxFromBytes {
		totalSamples = maxFromBytes
	}
	if totalSamples <= 0 {
		return
	}
	if totalSamples > len(s.callbackScratch) {
		totalSamples = len(s.callbackScratch)
	}

	dst := s.callbackScratch[:totalSamples]
	for i := range totalSamples {
		offset := i * bytesPerFloat32Sample
		bits := binary.LittleEndian.Uint32(pInput[offset : offset+bytesPerFloat32Sample])
		dst[i] = math.Float32frombits(bits)
	}

	s.ring.Write(dst)
	s.lastFrameUnixNano.Store(time.Now().UnixNano())
}

// onStop runs on the backend thread: never call device.Stop() or device.Uninit() here.
func (s *MalgoStream) onStop() {
	if s.closing.Load() {
		return
	}
	s.stoppedUnexpectedly.Store(true)
	select {
	case s.stopCh <- struct{}{}:
	default:
	}
}

func mapMalgoError(err error, fallbackMsg string) error {
	if err == nil {
		return nil
	}
	if _, ok := errors.AsType[*domainaudio.AudioError](err); ok {
		return err
	}

	lower := strings.ToLower(err.Error())
	code := domainaudio.ErrCodeStreamFailed
	msg := fallbackMsg

	switch {
	case strings.Contains(lower, "access denied") || strings.Contains(lower, "permission"):
		code = domainaudio.ErrCodePermissionDenied
		msg = "microphone permission was denied; enable desktop microphone access in OS settings"
	case strings.Contains(lower, "busy") || strings.Contains(lower, "in use"):
		code = domainaudio.ErrCodeDeviceBusy
		msg = "audio input device is busy or opened exclusively by another application"
	case strings.Contains(lower, "format") || strings.Contains(lower, "sample rate"):
		code = domainaudio.ErrCodeUnsupportedFormat
		msg = "audio input device does not support the requested format"
	}

	return &domainaudio.AudioError{
		Code:    code,
		Message: msg,
		Cause:   err,
	}
}
