package wails_test

import (
	"context"
	"encoding/json"
	"fretless/internal/domain"
	"fretless/internal/domain/music"
	"fretless/internal/domain/practice"
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	practiceapp "fretless/internal/application/practice"
	wailsdelivery "fretless/internal/delivery/wails"
	domainsettings "fretless/internal/domain/settings"
)

type stubSettingsReader struct {
	cfg domainsettings.AppSettings
}

func (s *stubSettingsReader) GetSettings(_ context.Context) (domainsettings.AppSettings, error) {
	return s.cfg, nil
}

type stubSessionRepo struct {
	sessions map[string]practice.PracticeSession
}

func newStubSessionRepo() *stubSessionRepo {
	return &stubSessionRepo{sessions: make(map[string]practice.PracticeSession)}
}

func (r *stubSessionRepo) CreateSession(_ context.Context, s practice.PracticeSession) error {
	r.sessions[s.ID] = s
	return nil
}

func (r *stubSessionRepo) GetSession(_ context.Context, id string) (practice.PracticeSession, error) {
	s, ok := r.sessions[id]
	if !ok {
		return practice.PracticeSession{}, domain.ErrNotFound
	}
	return s, nil
}

func (r *stubSessionRepo) RecordAttempt(_ context.Context, a practice.ExerciseAttempt) error {
	s := r.sessions[a.SessionID]
	s.TotalQuestions++
	if a.IsCorrect {
		s.CorrectCount++
	}
	r.sessions[a.SessionID] = s
	return nil
}

func (r *stubSessionRepo) FinalizeSession(_ context.Context, id string, status practice.SessionStatus, endedAt time.Time, durationSec int) (practice.PracticeSession, error) {
	s, ok := r.sessions[id]
	if !ok {
		return practice.PracticeSession{}, domain.ErrNotFound
	}
	if s.Status != practice.StatusInProgress {
		return practice.PracticeSession{}, domain.ErrSessionClosed
	}
	s.Status = status
	ended := endedAt.UTC()
	s.EndedAt = &ended
	s.DurationSec = durationSec
	r.sessions[id] = s
	return s, nil
}

func newTestPracticeService(tuningID string) *wailsdelivery.PracticeService {
	cfg := domainsettings.Default()
	cfg.Fretboard.TuningID = tuningID
	now := time.Date(2026, 12, 30, 15, 0, 0, 0, time.UTC)
	uc := practiceapp.NewUseCases(music.NewDefaultCatalog(), &stubSettingsReader{cfg: cfg}, newStubSessionRepo()).
		WithClock(func() time.Time { return now }).
		WithIDGenerator(func() (string, error) { return "wails-sess-1", nil }).
		WithRNG(func() *rand.Rand { return rand.New(rand.NewPCG(1, 2)) }) //nolint:gosec // Deterministic test PRNG.
	return wailsdelivery.NewPracticeService(uc)
}

func TestPracticeService_AnswerSecrecyAndClosedError(t *testing.T) {
	t.Parallel()

	svc := newTestPracticeService("standard_6")
	active, err := svc.StartFretboardExercise(wailsdelivery.StartFretboardExerciseRequestDTO{
		Category:      "note_id",
		QuestionCount: 5,
	})
	if err != nil {
		t.Fatalf("StartFretboardExercise: %v", err)
	}
	if active.PositionLocations == nil {
		t.Errorf("PositionLocations should be non-nil empty slice")
	}

	raw, err := json.Marshal(active)
	if err != nil {
		t.Fatalf("marshal ActiveSessionDTO: %v", err)
	}
	if strings.Contains(string(raw), "expected") {
		t.Errorf("serialized ActiveSessionDTO leaked expected key: %s", string(raw))
	}

	if _, err := svc.CompleteSession(active.SessionID); err != nil {
		t.Fatalf("CompleteSession: %v", err)
	}
	_, err = svc.AbandonSession(active.SessionID)
	if err == nil || !strings.Contains(err.Error(), "already ended") {
		t.Errorf("expected sanitized session closed error, got %v", err)
	}
}

func TestPracticeService_PatternViewAndConnectionDTO(t *testing.T) {
	t.Parallel()

	dropDSvc := newTestPracticeService("drop_d")
	pv, err := dropDSvc.GetPatternView(wailsdelivery.PatternViewRequestDTO{
		ScaleID: testWailsScaleMinorPent,
		RootKey: "A",
		Stage:   1,
	})
	if err != nil {
		t.Fatalf("GetPatternView drop_d: %v", err)
	}
	if pv.PositionsAvailable || pv.PositionsUnavailableReason == "" {
		t.Errorf("expected unavailable notice on drop_d, got %+v", pv)
	}

	stdSvc := newTestPracticeService("standard_6")
	conn, err := stdSvc.GetPositionConnection(wailsdelivery.PositionConnectionRequestDTO{
		ScaleID:          testWailsScaleMinorPent,
		RootKey:          "A",
		TeachingSystemID: testWailsSystemPent5,
		PrimaryIndex:     1,
		AdjacentIndex:    2,
	})
	if err != nil {
		t.Fatalf("GetPositionConnection: %v", err)
	}
	if !conn.PositionsAvailable || len(conn.SharedLocations) != 6 {
		t.Errorf("unexpected connection DTO: available=%v shared=%d", conn.PositionsAvailable, len(conn.SharedLocations))
	}
}
