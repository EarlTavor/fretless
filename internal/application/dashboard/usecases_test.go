package dashboard_test

import (
	"context"
	"fretless/internal/domain"
	"fretless/internal/domain/music"
	"fretless/internal/domain/practice"
	"testing"
	"time"

	dashboardapp "fretless/internal/application/dashboard"
)

const testRemovedScaleID = "removed_scale"

type fakeHistoryReader struct {
	records []practice.StudyRecord
}

func (f *fakeHistoryReader) ListRecentStudies(_ context.Context, _ int) ([]practice.StudyRecord, error) {
	return f.records, nil
}

type fakeStatsReader struct {
	sessions []practice.PracticeSession
	stats    practice.CompletedStats
}

func (f *fakeStatsReader) ListRecentCompletedSessions(_ context.Context, _ int) ([]practice.PracticeSession, error) {
	return f.sessions, nil
}

func (f *fakeStatsReader) GetCompletedStats(_ context.Context) (practice.CompletedStats, error) {
	return f.stats, nil
}

type fakeCatalogNamer struct {
	catalog *music.Catalog
}

func (f *fakeCatalogNamer) GetScale(id string) (music.ScaleDefinition, error) {
	if id == testRemovedScaleID {
		return music.ScaleDefinition{}, domain.ErrNotFound
	}
	return f.catalog.GetScale(id)
}

func (f *fakeCatalogNamer) GetStrategy(id string) (music.PositionStrategy, error) {
	return f.catalog.GetStrategy(id)
}

func TestGetSummary_EnrichmentAndFallback(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 30, 14, 0, 0, 0, time.UTC)
	older := now.Add(-10 * time.Minute)
	history := &fakeHistoryReader{
		records: []practice.StudyRecord{
			{ScaleID: "minor_pentatonic", RootKey: "A", TeachingSystemID: "pentatonic_5pos", LastStudiedAt: now},
			{ScaleID: testRemovedScaleID, RootKey: "C", TeachingSystemID: "", LastStudiedAt: older},
		},
	}
	stats := &fakeStatsReader{
		sessions: []practice.PracticeSession{
			{
				ID:         "s1",
				Module:     practice.ModuleFretboardTrainer,
				Category:   practice.CategoryFindNote,
				ScaleID:    testRemovedScaleID,
				Difficulty: practice.DifficultyBeginner,
				Status:     practice.StatusCompleted,
				StartedAt:  older.Add(-time.Minute),
				EndedAt:    &older,
			},
		},
		stats: practice.CompletedStats{
			TotalSessions:    6,
			TotalDurationSec: 90,
			TotalQuestions:   10,
			TotalCorrect:     8,
			ByCategory: map[practice.ExerciseCategory]practice.AttemptTally{
				practice.CategoryFindNote: {TotalCount: 10, CorrectCount: 8},
			},
		},
	}

	uc := dashboardapp.NewUseCases(history, stats, &fakeCatalogNamer{catalog: music.NewDefaultCatalog()})
	out, err := uc.GetSummary(t.Context())
	if err != nil {
		t.Fatalf("GetSummary: %v", err)
	}
	if out.Summary.TotalCompletedSessions != 6 || out.Summary.TotalPracticeDurationSec != 90 || out.Summary.OverallAccuracy != 0.8 {
		t.Errorf("unexpected summary totals: %+v", out.Summary)
	}
	if out.ScaleNames["minor_pentatonic"] != "Minor Pentatonic" {
		t.Errorf("expected Minor Pentatonic, got %q", out.ScaleNames["minor_pentatonic"])
	}
	if out.ScaleNames[testRemovedScaleID] != testRemovedScaleID {
		t.Errorf("expected fallback to raw ID %s, got %q", testRemovedScaleID, out.ScaleNames[testRemovedScaleID])
	}
	if out.SystemNames["pentatonic_5pos"] != "5-Position Pentatonic" {
		t.Errorf("expected 5-Position Pentatonic, got %q", out.SystemNames["pentatonic_5pos"])
	}
	if out.Summary.QuickResumeTarget == nil || out.Summary.QuickResumeTarget.Kind != practice.QuickResumeScale {
		t.Errorf("expected scale quick resume, got %+v", out.Summary.QuickResumeTarget)
	}
}

func TestGetSummary_FreshEmpty(t *testing.T) {
	t.Parallel()

	uc := dashboardapp.NewUseCases(&fakeHistoryReader{}, &fakeStatsReader{}, &fakeCatalogNamer{catalog: music.NewDefaultCatalog()})
	out, err := uc.GetSummary(t.Context())
	if err != nil {
		t.Fatalf("GetSummary: %v", err)
	}
	if out.Summary.OverallAccuracy != 0 || out.Summary.QuickResumeTarget != nil || len(out.Summary.CategoryAccuracies) != 4 {
		t.Errorf("unexpected empty summary: %+v", out.Summary)
	}
}
