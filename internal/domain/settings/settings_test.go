package settings_test

import (
	"errors"
	"fretless/internal/domain"
	"fretless/internal/domain/music"
	"fretless/internal/domain/settings"
	"math"
	"strings"
	"testing"
)

func allowStandardTuning(id string) bool {
	return id == "standard_6" || id == "drop_d"
}

func TestDefault_IsValid(t *testing.T) {
	t.Parallel()

	got := settings.Default()
	if err := got.Validate(allowStandardTuning); err != nil {
		t.Fatalf("Default().Validate() unexpected error: %v", err)
	}

	want := settings.AppSettings{
		Fretboard: settings.FretboardSettings{
			FretCount:           22,
			TuningID:            "standard_6",
			DefaultLabelMode:    music.LabelModeNote,
			DefaultViewMode:     music.ViewModeFull,
			PreferredAccidental: settings.AccidentalAuto,
		},
		Audio: settings.AudioSettings{
			InputDeviceID:      "",
			InputDeviceName:    "",
			ChannelMode:        settings.ChannelAuto,
			DetectionThreshold: -45.0,
			ReferenceA4Hz:      440.0,
		},
		Practice: settings.PracticeSettings{
			DefaultDifficulty:    settings.DifficultyBeginner,
			StrictSpelling:       false,
			DefaultQuestionCount: 10,
		},
		Appearance: settings.AppearanceSettings{
			UIScale: 1.0,
		},
	}

	if got != want {
		t.Errorf("Default() mismatch:\ngot:  %+v\nwant: %+v", got, want)
	}
}

func TestAppSettings_ValidateBoundaries(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		mutate  func(*settings.AppSettings)
		wantErr bool
	}{
		{name: "fret count min 12", mutate: func(s *settings.AppSettings) { s.Fretboard.FretCount = 12 }},
		{name: "fret count max 24", mutate: func(s *settings.AppSettings) { s.Fretboard.FretCount = 24 }},
		{name: "fret count 11 invalid", mutate: func(s *settings.AppSettings) { s.Fretboard.FretCount = 11 }, wantErr: true},
		{name: "fret count 25 invalid", mutate: func(s *settings.AppSettings) { s.Fretboard.FretCount = 25 }, wantErr: true},
		{name: "unknown tuning invalid", mutate: func(s *settings.AppSettings) { s.Fretboard.TuningID = "banjo_5" }, wantErr: true},
		{name: "invalid label mode", mutate: func(s *settings.AppSettings) { s.Fretboard.DefaultLabelMode = "roman" }, wantErr: true},
		{name: "invalid view mode", mutate: func(s *settings.AppSettings) { s.Fretboard.DefaultViewMode = "split" }, wantErr: true},
		{name: "invalid accidental pref", mutate: func(s *settings.AppSettings) { s.Fretboard.PreferredAccidental = "double" }, wantErr: true},
		{name: "input device ID max len", mutate: func(s *settings.AppSettings) { s.Audio.InputDeviceID = strings.Repeat("a", 512) }},
		{name: "input device ID too long", mutate: func(s *settings.AppSettings) { s.Audio.InputDeviceID = strings.Repeat("a", 513) }, wantErr: true},
		{name: "input device name max len", mutate: func(s *settings.AppSettings) { s.Audio.InputDeviceName = strings.Repeat("b", 256) }},
		{name: "input device name too long", mutate: func(s *settings.AppSettings) { s.Audio.InputDeviceName = strings.Repeat("b", 257) }, wantErr: true},
		{name: "invalid channel mode", mutate: func(s *settings.AppSettings) { s.Audio.ChannelMode = "surround" }, wantErr: true},
		{name: "threshold min -80", mutate: func(s *settings.AppSettings) { s.Audio.DetectionThreshold = -80.0 }},
		{name: "threshold max -5", mutate: func(s *settings.AppSettings) { s.Audio.DetectionThreshold = -5.0 }},
		{name: "threshold -80.1 invalid", mutate: func(s *settings.AppSettings) { s.Audio.DetectionThreshold = -80.1 }, wantErr: true},
		{name: "threshold -4.9 invalid", mutate: func(s *settings.AppSettings) { s.Audio.DetectionThreshold = -4.9 }, wantErr: true},
		{name: "threshold NaN invalid", mutate: func(s *settings.AppSettings) { s.Audio.DetectionThreshold = math.NaN() }, wantErr: true},
		{name: "threshold Inf invalid", mutate: func(s *settings.AppSettings) { s.Audio.DetectionThreshold = math.Inf(-1) }, wantErr: true},
		{name: "ref A4 min 415", mutate: func(s *settings.AppSettings) { s.Audio.ReferenceA4Hz = 415.0 }},
		{name: "ref A4 max 466", mutate: func(s *settings.AppSettings) { s.Audio.ReferenceA4Hz = 466.0 }},
		{name: "ref A4 414.9 invalid", mutate: func(s *settings.AppSettings) { s.Audio.ReferenceA4Hz = 414.9 }, wantErr: true},
		{name: "ref A4 466.1 invalid", mutate: func(s *settings.AppSettings) { s.Audio.ReferenceA4Hz = 466.1 }, wantErr: true},
		{name: "ref A4 NaN invalid", mutate: func(s *settings.AppSettings) { s.Audio.ReferenceA4Hz = math.NaN() }, wantErr: true},
		{name: "invalid difficulty", mutate: func(s *settings.AppSettings) { s.Practice.DefaultDifficulty = "virtuoso" }, wantErr: true},
		{name: "question count min 5", mutate: func(s *settings.AppSettings) { s.Practice.DefaultQuestionCount = 5 }},
		{name: "question count max 50", mutate: func(s *settings.AppSettings) { s.Practice.DefaultQuestionCount = 50 }},
		{name: "question count 4 invalid", mutate: func(s *settings.AppSettings) { s.Practice.DefaultQuestionCount = 4 }, wantErr: true},
		{name: "question count 51 invalid", mutate: func(s *settings.AppSettings) { s.Practice.DefaultQuestionCount = 51 }, wantErr: true},
		{name: "ui scale 0.9", mutate: func(s *settings.AppSettings) { s.Appearance.UIScale = 0.9 }},
		{name: "ui scale 1.0", mutate: func(s *settings.AppSettings) { s.Appearance.UIScale = 1.0 }},
		{name: "ui scale 1.1", mutate: func(s *settings.AppSettings) { s.Appearance.UIScale = 1.1 }},
		{name: "ui scale 1.25", mutate: func(s *settings.AppSettings) { s.Appearance.UIScale = 1.25 }},
		{name: "ui scale 1.15 invalid", mutate: func(s *settings.AppSettings) { s.Appearance.UIScale = 1.15 }, wantErr: true},
		{name: "ui scale NaN invalid", mutate: func(s *settings.AppSettings) { s.Appearance.UIScale = math.NaN() }, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			s := settings.Default()
			tt.mutate(&s)

			err := s.Validate(allowStandardTuning)
			if tt.wantErr && !errors.Is(err, domain.ErrInvalidInput) {
				t.Errorf("Validate() error = %v, want ErrInvalidInput", err)
			}
			if !tt.wantErr && err != nil {
				t.Errorf("Validate() unexpected error = %v", err)
			}
		})
	}
}
