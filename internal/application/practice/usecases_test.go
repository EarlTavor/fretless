package practice_test

import (
	"context"
	"errors"
	"fretless/internal/domain"
	"fretless/internal/domain/music"
	"fretless/internal/domain/practice"
	"math/rand/v2"
	"testing"
	"time"

	practiceapp "fretless/internal/application/practice"
	domainsettings "fretless/internal/domain/settings"
)

const (
	testPracticeScaleMinorPent = "minor_pentatonic"
	testPracticeSystemPent5    = "pentatonic_5pos"
)

type fakeSettingsReader struct {
	cfg domainsettings.AppSettings
}

func (f *fakeSettingsReader) GetSettings(_ context.Context) (domainsettings.AppSettings, error) {
	return f.cfg, nil
}

type fakeSessionRepo struct {
	sessions map[string]practice.PracticeSession
	attempts []practice.ExerciseAttempt
}

func newFakeSessionRepo() *fakeSessionRepo {
	return &fakeSessionRepo{sessions: make(map[string]practice.PracticeSession)}
}

func (r *fakeSessionRepo) CreateSession(_ context.Context, s practice.PracticeSession) error {
	r.sessions[s.ID] = s
	return nil
}

func (r *fakeSessionRepo) GetSession(_ context.Context, id string) (practice.PracticeSession, error) {
	s, ok := r.sessions[id]
	if !ok {
		return practice.PracticeSession{}, domain.ErrNotFound
	}
	return s, nil
}

func (r *fakeSessionRepo) RecordAttempt(_ context.Context, a practice.ExerciseAttempt) error {
	r.attempts = append(r.attempts, a)
	s := r.sessions[a.SessionID]
	s.TotalQuestions++
	if a.IsCorrect {
		s.CorrectCount++
	}
	r.sessions[a.SessionID] = s
	return nil
}

func (r *fakeSessionRepo) FinalizeSession(_ context.Context, id string, status practice.SessionStatus, endedAt time.Time, durationSec int) (practice.PracticeSession, error) {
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

func newTestUseCases(tuningID string) (*practiceapp.UseCases, *fakeSessionRepo) {
	catalog := music.NewDefaultCatalog()
	cfg := domainsettings.Default()
	cfg.Fretboard.TuningID = tuningID
	repo := newFakeSessionRepo()
	baseTime := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	uc := practiceapp.NewUseCases(catalog, &fakeSettingsReader{cfg: cfg}, repo).
		WithClock(func() time.Time { return baseTime }).
		WithIDGenerator(func() (string, error) { return "test-session-1", nil }).
		WithRNG(func() *rand.Rand { return rand.New(rand.NewPCG(7, 11)) }) //nolint:gosec // Deterministic test PRNG.
	return uc, repo
}

func TestGetPatternView_StagesAndDropDFallback(t *testing.T) {
	t.Parallel()

	t.Run("isolates active position notes and hides labels/hints in stages 3-4", func(t *testing.T) {
		t.Parallel()
		assertPatternStages(t)
	})

	t.Run("drop_d returns positionsAvailable false for minor_pentatonic", func(t *testing.T) {
		t.Parallel()
		uc, _ := newTestUseCases("drop_d")

		out, err := uc.GetPatternView(t.Context(), practiceapp.PatternViewQuery{
			ScaleID: testPracticeScaleMinorPent,
			RootKey: "A",
			Stage:   practice.StageAllNoteNames,
		})
		if err != nil {
			t.Fatalf("GetPatternView drop_d: %v", err)
		}
		if out.PositionsAvailable || out.PositionsUnavailableReason == "" {
			t.Errorf("expected positionsAvailable=false with reason, got %+v", out)
		}
	})
}

func assertPatternStages(t *testing.T) {
	t.Helper()

	uc, _ := newTestUseCases("standard_6")
	stage1, err := uc.GetPatternView(t.Context(), practiceapp.PatternViewQuery{
		ScaleID:          testPracticeScaleMinorPent,
		RootKey:          "A",
		TeachingSystemID: testPracticeSystemPent5,
		PositionIndex:    1,
		Stage:            practice.StageAllNoteNames,
	})
	if err != nil {
		t.Fatalf("stage 1: %v", err)
	}
	if !stage1.PositionsAvailable || stage1.SuppressAnswerHints || len(stage1.Projection.Notes) != 12 {
		t.Errorf("unexpected stage1: available=%v suppress=%v notes=%d", stage1.PositionsAvailable, stage1.SuppressAnswerHints, len(stage1.Projection.Notes))
	}

	stage3, err := uc.GetPatternView(t.Context(), practiceapp.PatternViewQuery{
		ScaleID:          testPracticeScaleMinorPent,
		RootKey:          "A",
		TeachingSystemID: testPracticeSystemPent5,
		PositionIndex:    1,
		Stage:            practice.StageDegreesHidden,
	})
	if err != nil {
		t.Fatalf("stage 3: %v", err)
	}
	if !stage3.SuppressAnswerHints || stage3.Projection.LabelMode != music.LabelModeHidden || len(stage3.Projection.Notes) != 12 {
		t.Errorf("unexpected stage3: suppress=%v mode=%s notes=%d", stage3.SuppressAnswerHints, stage3.Projection.LabelMode, len(stage3.Projection.Notes))
	}

	stage4, err := uc.GetPatternView(t.Context(), practiceapp.PatternViewQuery{
		ScaleID:          testPracticeScaleMinorPent,
		RootKey:          "A",
		TeachingSystemID: testPracticeSystemPent5,
		PositionIndex:    1,
		Stage:            practice.StagePatternOnly,
	})
	if err != nil {
		t.Fatalf("stage 4: %v", err)
	}
	if !stage4.SuppressAnswerHints || len(stage4.Projection.Notes) != 3 {
		t.Errorf("stage4 expected 3 root anchors with suppress=true, got %d (suppress=%v)", len(stage4.Projection.Notes), stage4.SuppressAnswerHints)
	}
}

func TestGetPositionConnection_Wraparound(t *testing.T) {
	t.Parallel()

	uc, _ := newTestUseCases("standard_6")
	out, err := uc.GetPositionConnection(t.Context(), practiceapp.PositionConnectionQuery{
		ScaleID:          testPracticeScaleMinorPent,
		RootKey:          "A",
		TeachingSystemID: testPracticeSystemPent5,
		PrimaryIndex:     5,
		AdjacentIndex:    1,
	})
	if err != nil {
		t.Fatalf("GetPositionConnection: %v", err)
	}
	if !out.PositionsAvailable {
		t.Fatalf("expected positionsAvailable=true")
	}
	if len(out.Connection.SharedLocations) != 6 {
		t.Errorf("len(SharedLocations) = %d, want 6", len(out.Connection.SharedLocations))
	}
	if len(out.Projection.Notes) != 18 {
		t.Errorf("len(Projection.Notes) = %d, want 18 (6 primary + 6 adjacent + 6 shared)", len(out.Projection.Notes))
	}
}

func TestSessionLifecycle_SubmitDuplicateCloseAndDropDFretboard(t *testing.T) {
	t.Parallel()

	t.Run("rejects duplicate question and closed session", func(t *testing.T) {
		t.Parallel()
		assertDuplicateAndClosedLifecycle(t)
	})

	t.Run("drop_d fretboard trainer evaluates string 6 fret 7 as A", func(t *testing.T) {
		t.Parallel()
		uc, _ := newTestUseCases("drop_d")

		sr := music.StringRange{Min: 6, Max: 6}
		fr := music.FretRange{Min: 7, Max: 7}
		sess, err := uc.StartFretboardExercise(t.Context(), practiceapp.StartFretboardExerciseInput{
			Category:      practice.CategoryNoteID,
			StringRange:   &sr,
			FretRange:     &fr,
			QuestionCount: 5,
		})
		if err != nil {
			t.Fatalf("StartFretboardExercise drop_d: %v", err)
		}

		fb, err := uc.SubmitExerciseAnswer(t.Context(), practiceapp.SubmitAnswerInput{
			SessionID:     sess.Session.ID,
			QuestionIndex: 0,
			SpelledNote:   "A",
		})
		if err != nil {
			t.Fatalf("SubmitExerciseAnswer drop_d: %v", err)
		}
		if !fb.Result.IsCorrect {
			t.Errorf("expected (6,7) on drop_d to grade A as correct, got %+v", fb.Result)
		}
	})
}

func assertDuplicateAndClosedLifecycle(t *testing.T) {
	t.Helper()

	uc, repo := newTestUseCases("standard_6")
	sess, err := uc.StartFretboardExercise(t.Context(), practiceapp.StartFretboardExerciseInput{
		Category:      practice.CategoryNoteID,
		QuestionCount: 5,
	})
	if err != nil {
		t.Fatalf("StartFretboardExercise: %v", err)
	}
	if len(sess.Questions) != 5 || sess.Questions[0].Expected.SpelledNote != nil {
		t.Fatalf("unexpected start output: %+v", sess.Questions)
	}
	if _, err := uc.SubmitExerciseAnswer(t.Context(), practiceapp.SubmitAnswerInput{
		SessionID:      sess.Session.ID,
		QuestionIndex:  0,
		SpelledNote:    "A",
		ResponseTimeMs: 500,
	}); err != nil {
		t.Fatalf("first submit: %v", err)
	}
	if _, err := uc.SubmitExerciseAnswer(t.Context(), practiceapp.SubmitAnswerInput{
		SessionID:     sess.Session.ID,
		QuestionIndex: 0,
		SpelledNote:   "A",
	}); !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("duplicate submit error = %v, want ErrInvalidInput", err)
	}
	completed, err := uc.CompleteSession(t.Context(), sess.Session.ID)
	if err != nil {
		t.Fatalf("CompleteSession: %v", err)
	}
	if completed.Status != practice.StatusCompleted || repo.sessions[sess.Session.ID].Status != practice.StatusCompleted {
		t.Errorf("session not marked completed: %+v", completed)
	}
	if _, err := uc.SubmitExerciseAnswer(t.Context(), practiceapp.SubmitAnswerInput{
		SessionID:     sess.Session.ID,
		QuestionIndex: 1,
		SpelledNote:   "B",
	}); !errors.Is(err, domain.ErrSessionClosed) {
		t.Errorf("submit after complete error = %v, want ErrSessionClosed", err)
	}
	if _, err := uc.AbandonSession(t.Context(), sess.Session.ID); !errors.Is(err, domain.ErrSessionClosed) {
		t.Errorf("abandon after complete error = %v, want ErrSessionClosed", err)
	}
}
