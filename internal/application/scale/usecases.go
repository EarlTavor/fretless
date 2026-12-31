package scale

import (
	"context"
	"fmt"
	"fretless/internal/domain"
	"fretless/internal/domain/music"
	"time"
)

// UseCases coordinates scale exploration, fretboard projection, and study history writes.
type UseCases struct {
	catalog  MusicCatalog
	settings SettingsReader
	history  StudyHistoryRepository
	now      func() time.Time
}

// NewUseCases constructs a scale UseCases coordinator with explicit dependencies.
func NewUseCases(catalog MusicCatalog, settings SettingsReader, history StudyHistoryRepository) *UseCases {
	return &UseCases{
		catalog:  catalog,
		settings: settings,
		history:  history,
		now:      func() time.Time { return time.Now().UTC() },
	}
}

// WithClock overrides the clock used for study history timestamps.
func (uc *UseCases) WithClock(fn func() time.Time) *UseCases {
	if fn != nil {
		uc.now = fn
	}

	return uc
}

// ListScales returns defensive copies of all supported scale definitions.
func (uc *UseCases) ListScales() []music.ScaleDefinition {
	return uc.catalog.ListScales()
}

// ListRootKeys returns the 12 canonical chromatic root keys.
func (uc *UseCases) ListRootKeys() []music.SpelledNote {
	return music.CanonicalRootKeys()
}

// ListTeachingSystems returns teaching systems for scaleID annotated with active tuning compatibility.
func (uc *UseCases) ListTeachingSystems(ctx context.Context, scaleID string) ([]music.TeachingSystemAvailability, error) {
	cfg, err := uc.settings.GetSettings(ctx)
	if err != nil {
		return nil, fmt.Errorf("load settings: %w", err)
	}
	tuning, err := uc.catalog.GetTuning(cfg.Fretboard.TuningID)
	if err != nil {
		return nil, err
	}

	return uc.catalog.ListTeachingSystemsForTuning(scaleID, tuning)
}

// ProjectFretboard computes a view-ready fretboard projection without writing study history.
func (uc *UseCases) ProjectFretboard(ctx context.Context, query ProjectionQuery) (ProjectionOutput, error) {
	root, err := music.ParseSpelledNote(query.RootKey)
	if err != nil {
		return ProjectionOutput{}, err
	}
	inst, err := uc.catalog.InstantiateScale(query.ScaleID, root)
	if err != nil {
		return ProjectionOutput{}, err
	}

	cfg, err := uc.settings.GetSettings(ctx)
	if err != nil {
		return ProjectionOutput{}, fmt.Errorf("load settings: %w", err)
	}
	tuning, err := uc.catalog.GetTuning(cfg.Fretboard.TuningID)
	if err != nil {
		return ProjectionOutput{}, err
	}

	strategy, positionsAvailable, unavailableReason, err := uc.resolveStrategy(inst.Definition, tuning, query.TeachingSystemID)
	if err != nil {
		return ProjectionOutput{}, err
	}

	effectiveViewMode := query.ViewMode
	activePosition := query.ActivePosition
	if !positionsAvailable {
		effectiveViewMode = music.ViewModeFull
		activePosition = 0
	}

	proj, err := music.ProjectFretboard(music.ProjectionRequest{
		Instance: inst,
		Instrument: music.InstrumentConfig{
			Tuning:    tuning,
			FretCount: cfg.Fretboard.FretCount,
		},
		Strategy:       strategy,
		ViewMode:       effectiveViewMode,
		LabelMode:      query.LabelMode,
		ActivePosition: activePosition,
		ReferenceA4Hz:  cfg.Audio.ReferenceA4Hz,
	})
	if err != nil {
		return ProjectionOutput{}, err
	}

	return ProjectionOutput{
		Projection:                 proj,
		InlayFrets:                 music.InlayFrets(cfg.Fretboard.FretCount),
		PreferredAccidental:        string(cfg.Fretboard.PreferredAccidental),
		ReferenceA4Hz:              cfg.Audio.ReferenceA4Hz,
		PositionsAvailable:         positionsAvailable,
		PositionsUnavailableReason: unavailableReason,
	}, nil
}

// RecordScaleStudy validates and upserts the last studied timestamp for the requested selection tuple.
func (uc *UseCases) RecordScaleStudy(ctx context.Context, scaleID, rootKey, teachingSystemID string) error {
	def, err := uc.catalog.GetScale(scaleID)
	if err != nil {
		return err
	}
	root, err := music.ParseSpelledNote(rootKey)
	if err != nil {
		return err
	}

	cfg, err := uc.settings.GetSettings(ctx)
	if err != nil {
		return fmt.Errorf("load settings: %w", err)
	}
	tuning, err := uc.catalog.GetTuning(cfg.Fretboard.TuningID)
	if err != nil {
		return err
	}

	if err := uc.validateStudyStrategy(def, tuning, teachingSystemID); err != nil {
		return err
	}

	return uc.history.RecordStudy(ctx, StudyRecord{
		ScaleID:          def.ID,
		RootKey:          root.String(),
		TeachingSystemID: teachingSystemID,
		LastStudiedAt:    uc.now().UTC(),
	})
}

func (uc *UseCases) resolveStrategy(def music.ScaleDefinition, tuning music.Tuning, requestedID string) (strategy music.PositionStrategy, available bool, reason string, err error) {
	if requestedID != "" {
		s, getErr := uc.catalog.GetStrategy(requestedID)
		if getErr != nil {
			return nil, false, "", getErr
		}
		if !s.Supports(def, tuning) {
			return nil, false, "", fmt.Errorf("%w: %s does not support %s in %s tuning", domain.ErrIncompatibleStrategy, requestedID, def.ID, tuning.ID)
		}
		return s, true, "", nil
	}

	avail, listErr := uc.catalog.ListTeachingSystemsForTuning(def.ID, tuning)
	if listErr != nil {
		return nil, false, "", listErr
	}
	for _, item := range avail {
		if !item.Compatible {
			continue
		}
		s, getErr := uc.catalog.GetStrategy(item.System.ID)
		if getErr != nil {
			return nil, false, "", getErr
		}
		return s, true, "", nil
	}

	msg := fmt.Sprintf("No position system supports %s in %s tuning. Showing full fretboard.", def.Name, tuning.Name)
	return nil, false, msg, nil
}

func (uc *UseCases) validateStudyStrategy(def music.ScaleDefinition, tuning music.Tuning, teachingSystemID string) error {
	if teachingSystemID == "" {
		avail, err := uc.catalog.ListTeachingSystemsForTuning(def.ID, tuning)
		if err != nil {
			return err
		}
		for _, item := range avail {
			if item.Compatible {
				return fmt.Errorf("%w: teachingSystemId is required when compatible systems exist", domain.ErrInvalidInput)
			}
		}
		return nil
	}

	strategy, err := uc.catalog.GetStrategy(teachingSystemID)
	if err != nil {
		return err
	}
	if !strategy.Supports(def, tuning) {
		return fmt.Errorf("%w: %s does not support %s in %s tuning", domain.ErrIncompatibleStrategy, teachingSystemID, def.ID, tuning.ID)
	}

	return nil
}
