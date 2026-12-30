// Package settings orchestrates loading, validating, persisting, and broadcasting user settings.
package settings

import (
	"context"
	"fretless/internal/domain/music"

	domainsettings "fretless/internal/domain/settings"
)

// Repository persists and retrieves application settings.
type Repository interface {
	Get(ctx context.Context) (domainsettings.AppSettings, error)
	Save(ctx context.Context, next domainsettings.AppSettings) error
}

// TuningCatalog exposes supported instrument tunings for listing and validation.
type TuningCatalog interface {
	ListTunings() []music.Tuning
	HasTuning(id string) bool
}

// EventEmitter broadcasts updated settings to connected UI subscribers.
type EventEmitter interface {
	EmitSettingsUpdated(next domainsettings.AppSettings)
}
