package wails

import (
	"fretless/internal/domain/music"

	audioapp "fretless/internal/application/audio"
	domainaudio "fretless/internal/domain/audio"
)

// AudioInputDeviceDTO describes an OS-visible audio capture device over Wails IPC.
type AudioInputDeviceDTO struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	IsDefault      bool   `json:"isDefault"`
	MaxChannels    int    `json:"maxChannels"`
	SupportedRates []int  `json:"supportedRates"`
}

// DetectionContextDTO configures optional scale comparison and string-range filtering.
type DetectionContextDTO struct {
	ScaleActive bool            `json:"scaleActive"`
	ScaleID     string          `json:"scaleId"`
	RootKey     string          `json:"rootKey"`
	StringRange *StringRangeDTO `json:"stringRange"`
}

// StartDetectionRequestDTO carries parameters to start live audio detection.
type StartDetectionRequestDTO struct {
	DeviceID           string              `json:"deviceId"`
	FallbackDeviceName string              `json:"fallbackDeviceName"`
	Context            DetectionContextDTO `json:"context"`
}

// DetectionStatusDTO reports the current audio engine lifecycle and device metadata.
type DetectionStatusDTO struct {
	Status         string `json:"status"`
	DeviceID       string `json:"deviceId"`
	DeviceName     string `json:"deviceName"`
	SampleRate     int    `json:"sampleRate"`
	Channels       int    `json:"channels"`
	ErrorCode      string `json:"errorCode"`
	ErrorMessage   string `json:"errorMessage"`
	WarningMessage string `json:"warningMessage"`
}

// AudioStatusEventDTO is broadcast on audio:status transitions.
type AudioStatusEventDTO = DetectionStatusDTO

// AudioLevelEventDTO is broadcast on audio:level updates.
type AudioLevelEventDTO struct {
	RMS     float64 `json:"rms"`
	DB      float64 `json:"db"`
	Clipped bool    `json:"clipped"`
}

// PitchDetectedEventDTO is broadcast on audio:pitch updates.
type PitchDetectedEventDTO struct {
	Active             bool              `json:"active"`
	NoteName           string            `json:"noteName"`
	Octave             int               `json:"octave"`
	PitchClass         int               `json:"pitchClass"`
	MIDI               int               `json:"midi"`
	FrequencyHz        float64           `json:"frequencyHz"`
	Cents              float64           `json:"cents"`
	Confidence         float64           `json:"confidence"`
	Stability          float64           `json:"stability"`
	Timestamp          string            `json:"timestamp"`
	ScaleActive        bool              `json:"scaleActive"`
	InSelectedScale    bool              `json:"inSelectedScale"`
	Degree             string            `json:"degree"`
	IsRoot             bool              `json:"isRoot"`
	CandidateLocations []FretLocationDTO `json:"candidateLocations"`
}

func fromDetectionContextDTO(dto DetectionContextDTO) audioapp.DetectionContextRequest {
	var sr *music.StringRange
	if dto.StringRange != nil {
		sr = &music.StringRange{Min: dto.StringRange.Min, Max: dto.StringRange.Max}
	}

	return audioapp.DetectionContextRequest{
		ScaleActive: dto.ScaleActive,
		ScaleID:     dto.ScaleID,
		RootKey:     dto.RootKey,
		StringRange: sr,
	}
}

func toAudioInputDeviceDTO(dev audioapp.AudioInputDevice) AudioInputDeviceDTO {
	rates := make([]int, len(dev.SupportedRates))
	copy(rates, dev.SupportedRates)

	return AudioInputDeviceDTO{
		ID:             dev.ID,
		Name:           dev.Name,
		IsDefault:      dev.IsDefault,
		MaxChannels:    dev.MaxChannels,
		SupportedRates: rates,
	}
}

func toDetectionStatusDTO(st audioapp.DetectionStatus) DetectionStatusDTO {
	return DetectionStatusDTO{
		Status:         string(st.Status),
		DeviceID:       st.DeviceID,
		DeviceName:     st.DeviceName,
		SampleRate:     st.SampleRate,
		Channels:       st.Channels,
		ErrorCode:      string(st.ErrorCode),
		ErrorMessage:   st.ErrorMsg,
		WarningMessage: st.WarningMsg,
	}
}

func toAudioLevelEventDTO(level domainaudio.AudioLevel) AudioLevelEventDTO {
	return AudioLevelEventDTO{
		RMS:     level.RMS,
		DB:      level.DB,
		Clipped: level.Clipped,
	}
}

func toPitchDetectedEventDTO(note audioapp.DetectedNote) PitchDetectedEventDTO {
	locs := make([]FretLocationDTO, len(note.CandidateLocations))
	for i, loc := range note.CandidateLocations {
		locs[i] = FretLocationDTO{
			StringNumber: loc.StringNumber,
			Fret:         loc.Fret,
		}
	}

	degree := ""
	isRoot := false
	if note.MatchedDegree != nil {
		degree = note.MatchedDegree.Label
		isRoot = note.MatchedDegree.IsRoot
	}

	timestamp := ""
	if !note.Pitch.Timestamp.IsZero() {
		timestamp = note.Pitch.Timestamp.UTC().Format("2006-01-02T15:04:05.000Z")
	}

	return PitchDetectedEventDTO{
		Active:             note.Active,
		NoteName:           note.NoteLabel,
		Octave:             note.Octave,
		PitchClass:         int(note.PitchClass),
		MIDI:               int(note.Pitch.NearestMIDI),
		FrequencyHz:        note.Pitch.FrequencyHz,
		Cents:              note.Pitch.Cents,
		Confidence:         note.Pitch.Confidence,
		Stability:          note.Pitch.Stability,
		Timestamp:          timestamp,
		ScaleActive:        note.ScaleActive,
		InSelectedScale:    note.InSelectedScale,
		Degree:             degree,
		IsRoot:             isRoot,
		CandidateLocations: locs,
	}
}
