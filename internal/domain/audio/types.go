// Package audio provides pure-Go acoustic DSP types, conditioning filters,
// monophonic pitch estimation, and temporal stability filtering.
package audio

import (
	"fretless/internal/domain"
	"time"
)

// AudioStatus represents the lifecycle state of the live audio detection engine.
type AudioStatus string //nolint:revive // Matches domain model ubiquitous language.

// Supported audio engine status values.
const (
	StatusIdle      AudioStatus = "idle"
	StatusListening AudioStatus = "listening"
	StatusError     AudioStatus = "error"
)

// AudioErrorCode identifies actionable failure categories for audio capture.
type AudioErrorCode string //nolint:revive // Matches domain model ubiquitous language.

// Supported audio error codes.
const (
	ErrCodeNoDevices          AudioErrorCode = "no_devices"
	ErrCodeDeviceNotFound     AudioErrorCode = "device_not_found"
	ErrCodeDeviceDisconnected AudioErrorCode = "device_disconnected"
	ErrCodeDeviceBusy         AudioErrorCode = "device_busy"
	ErrCodePermissionDenied   AudioErrorCode = "permission_denied"
	ErrCodeUnsupportedFormat  AudioErrorCode = "unsupported_format"
	ErrCodeStreamFailed       AudioErrorCode = "stream_failed"
)

// AudioError carries a machine-readable audio failure code while wrapping domain.ErrAudioUnavailable.
type AudioError struct { //nolint:revive // Matches domain model ubiquitous language.
	Code    AudioErrorCode
	Message string
	Cause   error
}

// Error returns the user-facing error message.
func (e *AudioError) Error() string {
	return e.Message
}

// Unwrap returns domain.ErrAudioUnavailable so callers can match with errors.Is.
func (e *AudioError) Unwrap() error {
	return domain.ErrAudioUnavailable
}

// AudioFrame carries a mono PCM sample buffer captured at a specific sample rate.
type AudioFrame struct { //nolint:revive // Matches domain model ubiquitous language.
	Samples    []float32
	SampleRate int
	CapturedAt time.Time
}

// PitchEstimate holds the raw acoustic output of a single pitch estimation frame.
type PitchEstimate struct {
	FrequencyHz float64
	Confidence  float64
	Voiced      bool
}

// DetectedPitch holds a temporally stabilized pitch ready for music-theory mapping.
type DetectedPitch struct {
	FrequencyHz float64
	NearestMIDI uint8
	Cents       float64
	Confidence  float64
	Stability   float64
	Timestamp   time.Time
}

// AudioLevel summarizes pre-filter signal amplitude and clipping state for a hop.
type AudioLevel struct { //nolint:revive // Matches domain model ubiquitous language.
	RMS     float64
	DB      float64
	Clipped bool
}

// Default DSP pipeline parameters.
const (
	DefaultWindowSize        = 2048
	DefaultIntegrationWindow = 1024
	DefaultHopSize           = 512
	DefaultMinFreqHz         = 60.0
	DefaultMaxFreqHz         = 1400.0
	DefaultYINThreshold      = 0.12
	DefaultDCBlockR          = 0.995
	DefaultHPFCutoffHz       = 55.0
	DefaultLPFCutoffHz       = 1600.0
	DefaultGateCloseMarginDB = 5.0
	DefaultMinConfidence     = 0.80
	DefaultConfirmHops       = 2
	DefaultOnsetJumpDB       = 6.0
	DefaultDecayHoldHops     = 3
	DefaultHysteresisCents   = 8.0
	DefaultMaxSpreadCents    = 35.0
	SilenceFloorDB           = -100.0
	ClipPeakThreshold        = 0.99
)
