package wails

import (
	"fretless/internal/domain/music"
	"slices"

	domainsettings "fretless/internal/domain/settings"
)

// FretboardSettingsDTO represents fretboard display preferences over Wails IPC.
type FretboardSettingsDTO struct {
	FretCount           int    `json:"fretCount"`
	TuningID            string `json:"tuningId"`
	DefaultLabelMode    string `json:"defaultLabelMode"`
	DefaultViewMode     string `json:"defaultViewMode"`
	PreferredAccidental string `json:"preferredAccidental"`
}

// AudioSettingsDTO represents audio capture and pitch detection preferences over Wails IPC.
type AudioSettingsDTO struct {
	InputDeviceID      string  `json:"inputDeviceId"`
	InputDeviceName    string  `json:"inputDeviceName"`
	ChannelMode        string  `json:"channelMode"`
	DetectionThreshold float64 `json:"detectionThreshold"`
	ReferenceA4Hz      float64 `json:"referenceA4Hz"`
}

// PracticeSettingsDTO represents default trainer preferences over Wails IPC.
type PracticeSettingsDTO struct {
	DefaultDifficulty    string `json:"defaultDifficulty"`
	StrictSpelling       bool   `json:"strictSpelling"`
	DefaultQuestionCount int    `json:"defaultQuestionCount"`
}

// AppearanceSettingsDTO represents dark-only appearance scaling preferences over Wails IPC.
type AppearanceSettingsDTO struct {
	UIScale float64 `json:"uiScale"`
}

// AppSettingsDTO carries the complete application settings payload over Wails IPC.
type AppSettingsDTO struct {
	Fretboard  FretboardSettingsDTO  `json:"fretboard"`
	Audio      AudioSettingsDTO      `json:"audio"`
	Practice   PracticeSettingsDTO   `json:"practice"`
	Appearance AppearanceSettingsDTO `json:"appearance"`
}

// TuningSummaryDTO summarizes a catalog tuning for UI selection lists.
type TuningSummaryDTO struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	StringCount int      `json:"stringCount"`
	Labels      []string `json:"labels"`
}

func toAppSettingsDTO(s domainsettings.AppSettings) AppSettingsDTO {
	return AppSettingsDTO{
		Fretboard: FretboardSettingsDTO{
			FretCount:           s.Fretboard.FretCount,
			TuningID:            s.Fretboard.TuningID,
			DefaultLabelMode:    string(s.Fretboard.DefaultLabelMode),
			DefaultViewMode:     string(s.Fretboard.DefaultViewMode),
			PreferredAccidental: string(s.Fretboard.PreferredAccidental),
		},
		Audio: AudioSettingsDTO{
			InputDeviceID:      s.Audio.InputDeviceID,
			InputDeviceName:    s.Audio.InputDeviceName,
			ChannelMode:        string(s.Audio.ChannelMode),
			DetectionThreshold: s.Audio.DetectionThreshold,
			ReferenceA4Hz:      s.Audio.ReferenceA4Hz,
		},
		Practice: PracticeSettingsDTO{
			DefaultDifficulty:    string(s.Practice.DefaultDifficulty),
			StrictSpelling:       s.Practice.StrictSpelling,
			DefaultQuestionCount: s.Practice.DefaultQuestionCount,
		},
		Appearance: AppearanceSettingsDTO{
			UIScale: s.Appearance.UIScale,
		},
	}
}

func fromAppSettingsDTO(dto AppSettingsDTO) domainsettings.AppSettings {
	return domainsettings.AppSettings{
		Fretboard: domainsettings.FretboardSettings{
			FretCount:           dto.Fretboard.FretCount,
			TuningID:            dto.Fretboard.TuningID,
			DefaultLabelMode:    music.LabelMode(dto.Fretboard.DefaultLabelMode),
			DefaultViewMode:     music.ViewMode(dto.Fretboard.DefaultViewMode),
			PreferredAccidental: domainsettings.AccidentalPreference(dto.Fretboard.PreferredAccidental),
		},
		Audio: domainsettings.AudioSettings{
			InputDeviceID:      dto.Audio.InputDeviceID,
			InputDeviceName:    dto.Audio.InputDeviceName,
			ChannelMode:        domainsettings.ChannelMode(dto.Audio.ChannelMode),
			DetectionThreshold: dto.Audio.DetectionThreshold,
			ReferenceA4Hz:      dto.Audio.ReferenceA4Hz,
		},
		Practice: domainsettings.PracticeSettings{
			DefaultDifficulty:    domainsettings.DifficultyLevel(dto.Practice.DefaultDifficulty),
			StrictSpelling:       dto.Practice.StrictSpelling,
			DefaultQuestionCount: dto.Practice.DefaultQuestionCount,
		},
		Appearance: domainsettings.AppearanceSettings{
			UIScale: dto.Appearance.UIScale,
		},
	}
}

func toTuningSummaryDTO(t music.Tuning) TuningSummaryDTO {
	ordered := slices.Clone(t.Strings)
	slices.SortFunc(ordered, func(a, b music.StringSpec) int {
		return b.Number - a.Number
	})
	labels := make([]string, len(ordered))
	for i, s := range ordered {
		labels[i] = s.Label
	}

	return TuningSummaryDTO{
		ID:          t.ID,
		Name:        t.Name,
		StringCount: len(t.Strings),
		Labels:      labels,
	}
}
