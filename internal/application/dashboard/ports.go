// Package dashboard defines application ports and use cases for assembling
// the minimal Dashboard progress read model.
package dashboard

import (
	"context"
	"fretless/internal/domain/music"
	"fretless/internal/domain/practice"
)

// StudyHistoryReader reads recently studied scale records.
type StudyHistoryReader interface {
	ListRecentStudies(ctx context.Context, limit int) ([]practice.StudyRecord, error)
}

// PracticeStatsReader reads completed practice sessions and aggregate totals.
type PracticeStatsReader interface {
	ListRecentCompletedSessions(ctx context.Context, limit int) ([]practice.PracticeSession, error)
	GetCompletedStats(ctx context.Context) (practice.CompletedStats, error)
}

// CatalogNamer resolves display names for persisted scale and teaching system IDs.
type CatalogNamer interface {
	GetScale(id string) (music.ScaleDefinition, error)
	GetStrategy(id string) (music.PositionStrategy, error)
}

// SummaryOutput pairs a computed DashboardSummary with resolved display names.
type SummaryOutput struct {
	Summary     practice.DashboardSummary
	ScaleNames  map[string]string
	SystemNames map[string]string
}
