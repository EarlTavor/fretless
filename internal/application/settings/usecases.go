package settings

import (
	"context"
	"errors"
	"fmt"
	"fretless/internal/domain"
	"fretless/internal/domain/music"

	domainsettings "fretless/internal/domain/settings"
)

// UseCases coordinates settings reads, validated updates, resets, and tuning lookups.
type UseCases struct {
	repo    Repository
	tunings TuningCatalog
	emitter EventEmitter
}

// NewUseCases constructs a settings UseCases coordinator with explicit dependencies.
func NewUseCases(repo Repository, tunings TuningCatalog, emitter EventEmitter) *UseCases {
	return &UseCases{
		repo:    repo,
		tunings: tunings,
		emitter: emitter,
	}
}

// GetSettings loads stored settings or falls back to domain defaults when not yet persisted.
func (uc *UseCases) GetSettings(ctx context.Context) (domainsettings.AppSettings, error) {
	stored, err := uc.repo.Get(ctx)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domainsettings.Default(), nil
		}
		return domainsettings.AppSettings{}, fmt.Errorf("load settings: %w", err)
	}

	return stored, nil
}

// UpdateSettings validates next, persists it, and emits settings:updated on success.
func (uc *UseCases) UpdateSettings(ctx context.Context, next domainsettings.AppSettings) (domainsettings.AppSettings, error) {
	if err := next.Validate(uc.tunings.HasTuning); err != nil {
		return domainsettings.AppSettings{}, err
	}
	if err := uc.repo.Save(ctx, next); err != nil {
		return domainsettings.AppSettings{}, fmt.Errorf("save settings: %w", err)
	}
	if uc.emitter != nil {
		uc.emitter.EmitSettingsUpdated(next)
	}

	return next, nil
}

// ResetSettings persists canonical defaults and emits settings:updated on success.
func (uc *UseCases) ResetSettings(ctx context.Context) (domainsettings.AppSettings, error) {
	defaults := domainsettings.Default()
	if err := uc.repo.Save(ctx, defaults); err != nil {
		return domainsettings.AppSettings{}, fmt.Errorf("reset settings: %w", err)
	}
	if uc.emitter != nil {
		uc.emitter.EmitSettingsUpdated(defaults)
	}

	return defaults, nil
}

// ListTunings returns all supported tunings from the catalog.
func (uc *UseCases) ListTunings() []music.Tuning {
	return uc.tunings.ListTunings()
}
