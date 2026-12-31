package wails

import (
	"context"
	"io"

	settingsapp "fretless/internal/application/settings"
)

// SettingsService exposes application settings and tuning catalog operations over Wails v3 IPC.
type SettingsService struct {
	useCases *settingsapp.UseCases
	closer   io.Closer
}

// NewSettingsService constructs a SettingsService with explicit use cases and shutdown closer.
func NewSettingsService(useCases *settingsapp.UseCases, closer io.Closer) *SettingsService {
	return &SettingsService{
		useCases: useCases,
		closer:   closer,
	}
}

// GetSettings returns the current persisted application settings or defaults.
func (s *SettingsService) GetSettings() (AppSettingsDTO, error) {
	got, err := s.useCases.GetSettings(context.Background())
	if err != nil {
		return AppSettingsDTO{}, translateError(err)
	}

	return toAppSettingsDTO(got), nil
}

// UpdateSettings validates, persists, and broadcasts updated application settings.
func (s *SettingsService) UpdateSettings(req AppSettingsDTO) (AppSettingsDTO, error) {
	updated, err := s.useCases.UpdateSettings(context.Background(), fromAppSettingsDTO(req))
	if err != nil {
		return AppSettingsDTO{}, translateError(err)
	}

	return toAppSettingsDTO(updated), nil
}

// ResetSettings restores canonical backend defaults, persists them, and broadcasts the change.
func (s *SettingsService) ResetSettings() (AppSettingsDTO, error) {
	defaults, err := s.useCases.ResetSettings(context.Background())
	if err != nil {
		return AppSettingsDTO{}, translateError(err)
	}

	return toAppSettingsDTO(defaults), nil
}

// ListTunings returns the supported instrument tunings ordered with low-to-high string labels.
func (s *SettingsService) ListTunings() []TuningSummaryDTO {
	tunings := s.useCases.ListTunings()
	out := make([]TuningSummaryDTO, len(tunings))
	for i, t := range tunings {
		out[i] = toTuningSummaryDTO(t)
	}

	return out
}

// ServiceShutdown closes the backing persistence handle during Wails application teardown.
func (s *SettingsService) ServiceShutdown() error {
	if s.closer == nil {
		return nil
	}

	return s.closer.Close()
}
