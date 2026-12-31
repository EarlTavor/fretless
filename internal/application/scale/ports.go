// Package scale defines application ports and use cases for scale exploration,
// fretboard projection, and study history persistence.
package scale

import (
	"context"
	"fretless/internal/domain/music"
	"time"

	domainsettings "fretless/internal/domain/settings"
)

// MusicCatalog provides read-only access to static scales, tunings, and position strategies.
type MusicCatalog interface {
	ListScales() []music.ScaleDefinition
	GetScale(id string) (music.ScaleDefinition, error)
	GetTuning(id string) (music.Tuning, error)
	ListTeachingSystemsForTuning(scaleID string, tuning music.Tuning) ([]music.TeachingSystemAvailability, error)
	GetStrategy(id string) (music.PositionStrategy, error)
	InstantiateScale(scaleID string, root music.SpelledNote) (music.ScaleInstance, error)
}

// SettingsReader reads persisted application preferences.
type SettingsReader interface {
	GetSettings(ctx context.Context) (domainsettings.AppSettings, error)
}

// StudyRecord represents the most recent study timestamp of a scale selection tuple.
type StudyRecord struct {
	ScaleID          string
	RootKey          string
	TeachingSystemID string
	LastStudiedAt    time.Time
}

// StudyHistoryRepository persists and queries recently studied scales.
type StudyHistoryRepository interface {
	RecordStudy(ctx context.Context, record StudyRecord) error
	ListRecent(ctx context.Context, limit int) ([]StudyRecord, error)
}

// ProjectionQuery holds caller inputs for computing a fretboard projection.
type ProjectionQuery struct {
	ScaleID          string
	RootKey          string
	TeachingSystemID string
	ViewMode         music.ViewMode
	LabelMode        music.LabelMode
	ActivePosition   int
}

// ProjectionOutput bundles a computed fretboard projection with active instrument metadata.
type ProjectionOutput struct {
	Projection                 music.FretboardProjection
	InlayFrets                 []int
	PreferredAccidental        string
	ReferenceA4Hz              float64
	PositionsAvailable         bool
	PositionsUnavailableReason string
}
