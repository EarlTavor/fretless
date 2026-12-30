package wails_test

import (
	"context"
	"errors"
	"fretless/internal/domain"
	"fretless/internal/domain/music"
	"slices"
	"strings"
	"sync"
	"testing"

	audioapp "fretless/internal/application/audio"
	wailsdelivery "fretless/internal/delivery/wails"
	domainaudio "fretless/internal/domain/audio"
	domainsettings "fretless/internal/domain/settings"
)

type stubAudioStream struct {
	closed bool
}

func (s *stubAudioStream) SampleRate() int            { return 44100 }
func (s *stubAudioStream) Channels() int              { return 1 }
func (s *stubAudioStream) Read(_ []float32) int       { return 0 }
func (s *stubAudioStream) TakeOverruns() uint64       { return 0 }
func (s *stubAudioStream) LastFrameUnixNano() int64   { return 0 }
func (s *stubAudioStream) StoppedCh() <-chan struct{} { return nil }
func (s *stubAudioStream) Close() error               { s.closed = true; return nil }

type stubAudioPort struct {
	devices []audioapp.AudioInputDevice
	openErr error
	closed  bool
	stream  *stubAudioStream
}

func (p *stubAudioPort) ListInputDevices() ([]audioapp.AudioInputDevice, error) {
	return slices.Clone(p.devices), nil
}

func (p *stubAudioPort) OpenStream(_ audioapp.StreamOpenRequest) (audioapp.AudioStream, audioapp.AudioInputDevice, string, error) {
	if p.openErr != nil {
		return nil, audioapp.AudioInputDevice{}, "", p.openErr
	}
	p.stream = &stubAudioStream{}
	dev := audioapp.AudioInputDevice{ID: "d1", Name: "USB Mic", IsDefault: true, MaxChannels: 1}
	return p.stream, dev, "", nil
}

func (p *stubAudioPort) Close() error {
	p.closed = true
	return nil
}

type stubAudioSettings struct{}

func (s stubAudioSettings) GetSettings(_ context.Context) (domainsettings.AppSettings, error) {
	return domainsettings.Default(), nil
}

type recordingAudioEmitter struct {
	mu       sync.Mutex
	statuses []audioapp.DetectionStatus
}

func (e *recordingAudioEmitter) EmitPitch(_ audioapp.DetectedNote)  {}
func (e *recordingAudioEmitter) EmitLevel(_ domainaudio.AudioLevel) {}
func (e *recordingAudioEmitter) EmitStatus(st audioapp.DetectionStatus) {
	e.mu.Lock()
	e.statuses = append(e.statuses, st)
	e.mu.Unlock()
}

func TestAudioService_RPCMethodsAndShutdown(t *testing.T) {
	t.Parallel()

	port := &stubAudioPort{
		devices: []audioapp.AudioInputDevice{
			{ID: "d1", Name: "USB Mic", IsDefault: true, MaxChannels: 2, SupportedRates: nil},
		},
	}
	emitter := &recordingAudioEmitter{}
	uc := audioapp.NewUseCases(port, emitter, stubAudioSettings{}, music.NewDefaultCatalog())
	svc := wailsdelivery.NewAudioService(uc)

	if st := svc.GetStatus(); st.Status != "idle" {
		t.Fatalf("initial status = %q, want idle", st.Status)
	}

	devices, err := svc.ListInputDevices()
	if err != nil {
		t.Fatalf("ListInputDevices: %v", err)
	}
	if len(devices) != 1 || devices[0].ID != "d1" || devices[0].SupportedRates == nil {
		t.Fatalf("unexpected devices DTO (must have non-nil SupportedRates): %+v", devices)
	}

	started, err := svc.StartDetection(wailsdelivery.StartDetectionRequestDTO{
		DeviceID: "d1",
		Context: wailsdelivery.DetectionContextDTO{
			ScaleActive: false,
		},
	})
	if err != nil {
		t.Fatalf("StartDetection: %v", err)
	}
	if started.Status != "listening" || started.SampleRate != 44100 {
		t.Fatalf("unexpected started status: %+v", started)
	}

	if err := svc.UpdateDetectionContext(wailsdelivery.DetectionContextDTO{
		ScaleActive: true,
		ScaleID:     "minor_pentatonic",
		RootKey:     "A",
		StringRange: &wailsdelivery.StringRangeDTO{Min: 2, Max: 5},
	}); err != nil {
		t.Fatalf("UpdateDetectionContext: %v", err)
	}

	assertStopAndShutdown(t, svc, port)
}

func assertStopAndShutdown(t *testing.T, svc *wailsdelivery.AudioService, port *stubAudioPort) {
	t.Helper()
	if err := svc.StopDetection(); err != nil {
		t.Fatalf("StopDetection: %v", err)
	}
	if st := svc.GetStatus(); st.Status != "idle" {
		t.Fatalf("status after StopDetection = %q, want idle", st.Status)
	}
	if err := svc.ServiceShutdown(); err != nil {
		t.Fatalf("ServiceShutdown: %v", err)
	}
	if !port.closed {
		t.Fatalf("expected audio port to close on ServiceShutdown")
	}
}

func TestAudioService_ErrorTranslation(t *testing.T) {
	t.Parallel()

	t.Run("AudioError preserves clean message", func(t *testing.T) {
		t.Parallel()

		port := &stubAudioPort{
			openErr: &domainaudio.AudioError{
				Code:    domainaudio.ErrCodePermissionDenied,
				Message: "microphone permission denied",
				Cause:   errors.New("secret raw driver ptr 0xdeadbeef"),
			},
		}
		uc := audioapp.NewUseCases(port, &recordingAudioEmitter{}, stubAudioSettings{}, music.NewDefaultCatalog())
		svc := wailsdelivery.NewAudioService(uc)

		_, err := svc.StartDetection(wailsdelivery.StartDetectionRequestDTO{})
		if err == nil {
			t.Fatalf("expected error")
		}
		if !strings.Contains(err.Error(), "microphone permission denied") {
			t.Fatalf("got %q, want message containing permission denied", err.Error())
		}
		if strings.Contains(err.Error(), "0xdeadbeef") {
			t.Fatalf("raw cause leaked to IPC: %q", err.Error())
		}
	})

	t.Run("bare ErrAudioUnavailable returns clean fallback", func(t *testing.T) {
		t.Parallel()

		port := &stubAudioPort{openErr: domain.ErrAudioUnavailable}
		uc := audioapp.NewUseCases(port, &recordingAudioEmitter{}, stubAudioSettings{}, music.NewDefaultCatalog())
		svc := wailsdelivery.NewAudioService(uc)

		_, err := svc.StartDetection(wailsdelivery.StartDetectionRequestDTO{})
		if err == nil || !strings.Contains(err.Error(), "audio input is currently unavailable") {
			t.Fatalf("unexpected translated error: %v", err)
		}
	})
}

func TestEventEmitter_SettingsObserverInvoked(t *testing.T) {
	t.Parallel()

	wailsdelivery.RegisterEvents()
	emitter := wailsdelivery.NewEventEmitter()
	var got domainsettings.AppSettings
	called := false
	emitter.SetSettingsObserver(func(next domainsettings.AppSettings) {
		called = true
		got = next
	})

	sample := domainsettings.Default()
	sample.Audio.DetectionThreshold = -33.5
	emitter.EmitSettingsUpdated(sample)

	if !called {
		t.Fatalf("expected settings observer to be invoked")
	}
	if got.Audio.DetectionThreshold != -33.5 {
		t.Fatalf("observer received threshold %v, want -33.5", got.Audio.DetectionThreshold)
	}
}
