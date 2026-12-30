// Package audio orchestrates native audio capture, channel extraction,
// DSP pitch detection, music-theory projection, and throttled event emission.
package audio

import (
	"context"
	"fretless/internal/domain/music"

	domainaudio "fretless/internal/domain/audio"
	domainsettings "fretless/internal/domain/settings"
)

// AudioInputDevice describes an OS-visible audio capture device.
type AudioInputDevice struct { //nolint:revive // Matches domain model ubiquitous language.
	ID             string
	Name           string
	IsDefault      bool
	MaxChannels    int
	SupportedRates []int
}

// StreamOpenRequest configures which capture device and stream shape to open.
type StreamOpenRequest struct {
	DeviceID         string
	FallbackName     string
	PreferredRateHz  int
	PeriodSizeFrames int
}

// AudioStream represents an active audio capture stream fed from a native callback.
type AudioStream interface { //nolint:revive // Matches domain model ubiquitous language.
	SampleRate() int
	Channels() int
	Read(dst []float32) int
	TakeOverruns() uint64
	LastFrameUnixNano() int64
	StoppedCh() <-chan struct{}
	Close() error
}

// AudioCapturePort abstracts OS audio capture hardware behind a testable interface.
type AudioCapturePort interface { //nolint:revive // Matches domain model ubiquitous language.
	ListInputDevices() ([]AudioInputDevice, error)
	OpenStream(req StreamOpenRequest) (stream AudioStream, device AudioInputDevice, warning string, err error)
	Close() error
}

// EventEmitter publishes throttled audio updates to subscribers.
type EventEmitter interface {
	EmitPitch(note DetectedNote)
	EmitLevel(level domainaudio.AudioLevel)
	EmitStatus(status DetectionStatus)
}

// SettingsReader reads persisted application settings.
type SettingsReader interface {
	GetSettings(ctx context.Context) (domainsettings.AppSettings, error)
}

// MusicCatalog provides tuning and scale lookups for pitch projection.
type MusicCatalog interface {
	GetTuning(id string) (music.Tuning, error)
	InstantiateScale(scaleID string, root music.SpelledNote) (music.ScaleInstance, error)
}

// DetectionContextRequest configures optional scale comparison and string-range filtering.
type DetectionContextRequest struct {
	ScaleActive bool
	ScaleID     string
	RootKey     string
	StringRange *music.StringRange
}

// DetectedNote represents a music-theory-mapped detected pitch event.
type DetectedNote struct {
	Active             bool
	Pitch              domainaudio.DetectedPitch
	PitchClass         music.PitchClass
	SpelledNote        music.SpelledNote
	Octave             int
	NoteLabel          string
	ScaleActive        bool
	InSelectedScale    bool
	MatchedDegree      *music.ScaleDegree
	CandidateLocations []music.FretLocation
}

// DetectionStatus summarizes the active capture engine state and device metadata.
type DetectionStatus struct {
	Status     domainaudio.AudioStatus
	DeviceID   string
	DeviceName string
	SampleRate int
	Channels   int
	ErrorCode  domainaudio.AudioErrorCode
	ErrorMsg   string
	WarningMsg string
}
