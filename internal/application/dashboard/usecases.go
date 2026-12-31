package dashboard

import (
	"context"
	"fmt"
	"fretless/internal/domain/practice"
)

// UseCases coordinates read-only aggregation for the Dashboard module.
type UseCases struct {
	history StudyHistoryReader
	stats   PracticeStatsReader
	namer   CatalogNamer
}

// NewUseCases constructs a dashboard UseCases coordinator with explicit dependencies.
func NewUseCases(history StudyHistoryReader, stats PracticeStatsReader, namer CatalogNamer) *UseCases {
	return &UseCases{
		history: history,
		stats:   stats,
		namer:   namer,
	}
}

// GetSummary loads recent study/practice records, completed aggregates, and display names.
func (uc *UseCases) GetSummary(ctx context.Context) (SummaryOutput, error) {
	recentScales, err := uc.history.ListRecentStudies(ctx, practice.DefaultDashboardMaxItems)
	if err != nil {
		return SummaryOutput{}, fmt.Errorf("load recent studies: %w", err)
	}
	recentSessions, err := uc.stats.ListRecentCompletedSessions(ctx, practice.DefaultDashboardMaxItems)
	if err != nil {
		return SummaryOutput{}, fmt.Errorf("load recent sessions: %w", err)
	}
	stats, err := uc.stats.GetCompletedStats(ctx)
	if err != nil {
		return SummaryOutput{}, fmt.Errorf("load completed stats: %w", err)
	}

	summary := practice.ComputeDashboardSummary(
		recentScales,
		recentSessions,
		stats,
		practice.DefaultDashboardMaxItems,
	)

	scaleNames := make(map[string]string)
	systemNames := make(map[string]string)
	for _, rec := range summary.RecentScales {
		uc.recordScaleName(scaleNames, rec.ScaleID)
		uc.recordSystemName(systemNames, rec.TeachingSystemID)
	}
	for _, sess := range summary.RecentSessions {
		uc.recordScaleName(scaleNames, sess.ScaleID)
		uc.recordSystemName(systemNames, sess.TeachingSystemID)
	}
	if summary.QuickResumeTarget != nil {
		uc.recordScaleName(scaleNames, summary.QuickResumeTarget.ScaleID)
		uc.recordSystemName(systemNames, summary.QuickResumeTarget.TeachingSystemID)
	}

	return SummaryOutput{
		Summary:     summary,
		ScaleNames:  scaleNames,
		SystemNames: systemNames,
	}, nil
}

func (uc *UseCases) recordScaleName(dest map[string]string, scaleID string) {
	if scaleID == "" {
		return
	}
	if _, exists := dest[scaleID]; exists {
		return
	}
	def, err := uc.namer.GetScale(scaleID)
	if err != nil || def.Name == "" {
		dest[scaleID] = scaleID
		return
	}
	dest[scaleID] = def.Name
}

func (uc *UseCases) recordSystemName(dest map[string]string, systemID string) {
	if systemID == "" {
		return
	}
	if _, exists := dest[systemID]; exists {
		return
	}
	strategy, err := uc.namer.GetStrategy(systemID)
	if err != nil || strategy.System().Name == "" {
		dest[systemID] = systemID
		return
	}
	dest[systemID] = strategy.System().Name
}
