package wails_test

import (
	"context"
	"fretless/internal/domain/music"
	"fretless/internal/domain/practice"
	"testing"
	"time"

	dashboardapp "fretless/internal/application/dashboard"
	wailsdelivery "fretless/internal/delivery/wails"
)

type stubHistoryReader struct {
	recs []practice.StudyRecord
}

func (s *stubHistoryReader) ListRecentStudies(_ context.Context, _ int) ([]practice.StudyRecord, error) {
	return s.recs, nil
}

type stubStatsReader struct {
	sessions []practice.PracticeSession
	stats    practice.CompletedStats
}

func (s *stubStatsReader) ListRecentCompletedSessions(_ context.Context, _ int) ([]practice.PracticeSession, error) {
	return s.sessions, nil
}

func (s *stubStatsReader) GetCompletedStats(_ context.Context) (practice.CompletedStats, error) {
	return s.stats, nil
}

func TestDashboardService_GetSummary(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 30, 16, 0, 0, 0, time.UTC)
	uc := dashboardapp.NewUseCases(
		&stubHistoryReader{
			recs: []practice.StudyRecord{
				{ScaleID: testWailsScaleMinorPent, RootKey: "A", TeachingSystemID: testWailsSystemPent5, LastStudiedAt: now},
			},
		},
		&stubStatsReader{},
		music.NewDefaultCatalog(),
	)
	svc := wailsdelivery.NewDashboardService(uc)

	dto, err := svc.GetSummary()
	if err != nil {
		t.Fatalf("GetSummary: %v", err)
	}
	if dto.RecentSessions == nil || len(dto.CategoryAccuracies) != 4 {
		t.Errorf("expected non-nil slices and 4 categories, got %+v", dto)
	}
	if dto.QuickResumeTarget == nil || dto.QuickResumeTarget.Kind != "scale" {
		t.Errorf("expected scale quickResumeTarget, got %+v", dto.QuickResumeTarget)
	}
	if dto.QuickResumeTarget.Label != "A Minor Pentatonic" {
		t.Errorf("quickResumeTarget label = %q, want A Minor Pentatonic", dto.QuickResumeTarget.Label)
	}
}
