// Package settings defines application preference value objects, defaults, and validation rules.
package settings

import (
	"fmt"
	"fretless/internal/domain"
	"fretless/internal/domain/music"
	"math"
	"slices"
)

const (
	minThresholdDBFS = -80.0
	maxThresholdDBFS = -5.0
	minReferenceA4Hz = 415.0
	maxReferenceA4Hz = 466.0
	minQuestionCount = 5
	maxQuestionCount = 50
	maxDeviceIDLen   = 512
	maxDeviceNameLen = 256
)

// AccidentalPreference controls chromatic note spelling preference.
type AccidentalPreference string

// Supported accidental preference values.
const (
	AccidentalAuto  AccidentalPreference = "auto"
	AccidentalSharp AccidentalPreference = "sharp"
	AccidentalFlat  AccidentalPreference = "flat"
)

// ChannelMode controls which input channel is extracted for monophonic audio capture.
type ChannelMode string

// Supported audio capture channel modes.
const (
	ChannelAuto    ChannelMode = "auto"
	ChannelLeft    ChannelMode = "left"
	ChannelRight   ChannelMode = "right"
	ChannelMonoMix ChannelMode = "mono_mix"
)

// DifficultyLevel represents the default trainer exercise difficulty.
type DifficultyLevel string

// Supported trainer difficulty levels.
const (
	DifficultyBeginner     DifficultyLevel = "beginner"
	DifficultyIntermediate DifficultyLevel = "intermediate"
	DifficultyAdvanced     DifficultyLevel = "advanced"
)

// FretboardSettings configures default instrument and fretboard display preferences.
type FretboardSettings struct {
	FretCount           int
	TuningID            string
	DefaultLabelMode    music.LabelMode
	DefaultViewMode     music.ViewMode
	PreferredAccidental AccidentalPreference
}

// AudioSettings configures audio input capture and pitch-detection preferences.
type AudioSettings struct {
	InputDeviceID      string
	InputDeviceName    string
	ChannelMode        ChannelMode
	DetectionThreshold float64
	ReferenceA4Hz      float64
}

// PracticeSettings configures default trainer exercise preferences.
type PracticeSettings struct {
	DefaultDifficulty    DifficultyLevel
	StrictSpelling       bool
	DefaultQuestionCount int
}

// AppearanceSettings configures dark-only interface scaling preferences.
type AppearanceSettings struct {
	UIScale float64
}

// AppSettings aggregates all persisted user preferences.
type AppSettings struct {
	Fretboard  FretboardSettings
	Audio      AudioSettings
	Practice   PracticeSettings
	Appearance AppearanceSettings
}

// AllowedUIScales returns the discrete supported UI scaling factors.
func AllowedUIScales() []float64 {
	return []float64{0.9, 1.0, 1.1, 1.25}
}

// Default returns the canonical default application settings.
func Default() AppSettings {
	return AppSettings{
		Fretboard: FretboardSettings{
			FretCount:           music.DefaultFretCount,
			TuningID:            "standard_6",
			DefaultLabelMode:    music.LabelModeNote,
			DefaultViewMode:     music.ViewModeFull,
			PreferredAccidental: AccidentalAuto,
		},
		Audio: AudioSettings{
			InputDeviceID:      "",
			InputDeviceName:    "",
			ChannelMode:        ChannelAuto,
			DetectionThreshold: -45.0,
			ReferenceA4Hz:      music.DefaultReferenceA4Hz,
		},
		Practice: PracticeSettings{
			DefaultDifficulty:    DifficultyBeginner,
			StrictSpelling:       false,
			DefaultQuestionCount: 10,
		},
		Appearance: AppearanceSettings{
			UIScale: 1.0,
		},
	}
}

// Validate checks every field in AppSettings against domain bounds and tuningExists.
func (s AppSettings) Validate(tuningExists func(string) bool) error {
	if err := s.Fretboard.validate(tuningExists); err != nil {
		return err
	}
	if err := s.Audio.validate(); err != nil {
		return err
	}
	if err := s.Practice.validate(); err != nil {
		return err
	}

	return s.Appearance.validate()
}

func (f FretboardSettings) validate(tuningExists func(string) bool) error {
	if f.FretCount < music.MinFretCount || f.FretCount > music.MaxFretCount {
		return fmt.Errorf("%w: fretCount must be between %d and %d", domain.ErrInvalidInput, music.MinFretCount, music.MaxFretCount)
	}
	if tuningExists == nil || !tuningExists(f.TuningID) {
		return fmt.Errorf("%w: unknown tuningId %q", domain.ErrInvalidInput, f.TuningID)
	}
	switch f.DefaultLabelMode {
	case music.LabelModeNote, music.LabelModeDegree, music.LabelModeHidden:
	default:
		return fmt.Errorf("%w: invalid defaultLabelMode %q", domain.ErrInvalidInput, f.DefaultLabelMode)
	}
	switch f.DefaultViewMode {
	case music.ViewModePosition, music.ViewModeFull:
	default:
		return fmt.Errorf("%w: invalid defaultViewMode %q", domain.ErrInvalidInput, f.DefaultViewMode)
	}
	switch f.PreferredAccidental {
	case AccidentalAuto, AccidentalSharp, AccidentalFlat:
	default:
		return fmt.Errorf("%w: invalid preferredAccidental %q", domain.ErrInvalidInput, f.PreferredAccidental)
	}

	return nil
}

func (a AudioSettings) validate() error {
	if len(a.InputDeviceID) > maxDeviceIDLen {
		return fmt.Errorf("%w: inputDeviceId exceeds %d characters", domain.ErrInvalidInput, maxDeviceIDLen)
	}
	if len(a.InputDeviceName) > maxDeviceNameLen {
		return fmt.Errorf("%w: inputDeviceName exceeds %d characters", domain.ErrInvalidInput, maxDeviceNameLen)
	}
	switch a.ChannelMode {
	case ChannelAuto, ChannelLeft, ChannelRight, ChannelMonoMix:
	default:
		return fmt.Errorf("%w: invalid channelMode %q", domain.ErrInvalidInput, a.ChannelMode)
	}
	if math.IsNaN(a.DetectionThreshold) || math.IsInf(a.DetectionThreshold, 0) ||
		a.DetectionThreshold < minThresholdDBFS || a.DetectionThreshold > maxThresholdDBFS {
		return fmt.Errorf("%w: detectionThreshold must be between %.1f and %.1f dBFS", domain.ErrInvalidInput, minThresholdDBFS, maxThresholdDBFS)
	}
	if math.IsNaN(a.ReferenceA4Hz) || math.IsInf(a.ReferenceA4Hz, 0) ||
		a.ReferenceA4Hz < minReferenceA4Hz || a.ReferenceA4Hz > maxReferenceA4Hz {
		return fmt.Errorf("%w: referenceA4Hz must be between %.1f and %.1f Hz", domain.ErrInvalidInput, minReferenceA4Hz, maxReferenceA4Hz)
	}

	return nil
}

func (p PracticeSettings) validate() error {
	switch p.DefaultDifficulty {
	case DifficultyBeginner, DifficultyIntermediate, DifficultyAdvanced:
	default:
		return fmt.Errorf("%w: invalid defaultDifficulty %q", domain.ErrInvalidInput, p.DefaultDifficulty)
	}
	if p.DefaultQuestionCount < minQuestionCount || p.DefaultQuestionCount > maxQuestionCount {
		return fmt.Errorf("%w: defaultQuestionCount must be between %d and %d", domain.ErrInvalidInput, minQuestionCount, maxQuestionCount)
	}

	return nil
}

func (a AppearanceSettings) validate() error {
	if math.IsNaN(a.UIScale) || math.IsInf(a.UIScale, 0) {
		return fmt.Errorf("%w: uiScale must be one of 0.9, 1.0, 1.1, 1.25", domain.ErrInvalidInput)
	}
	if slices.Contains(AllowedUIScales(), a.UIScale) {
		return nil
	}

	return fmt.Errorf("%w: uiScale must be one of 0.9, 1.0, 1.1, 1.25", domain.ErrInvalidInput)
}
