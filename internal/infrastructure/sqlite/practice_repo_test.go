package sqlite_test

import (
	"errors"
	"fretless/internal/domain"
	"fretless/internal/domain/practice"
	"fretless/internal/infrastructure/sqlite"
	"testing"
	"time"
)

func TestMigrate_AppliesPracticeMigration(t *testing.T) {
	t.Parallel()

	db, _ := openTestDB(t)
	defer func() { _ = db.Close() }()

	for _, version := range []string{"001_initial.sql", "002_study_history.sql", "003_practice.sql"} {
		var count int
		if err := db.SQL().QueryRowContext(
			t.Context(),
			"SELECT COUNT(*) FROM schema_migrations WHERE version = ?",
			version,
		).Scan(&count); err != nil {
			t.Fatalf("query schema_migrations for %s: %v", version, err)
		}
		if count != 1 {
			t.Errorf("migration %s count = %d, want 1", version, count)
		}
	}
}

func TestPracticeRepo_TransactionalAttemptsAndCascade(t *testing.T) {
	t.Parallel()

	db, _ := openTestDB(t)
	defer func() { _ = db.Close() }()

	repo := sqlite.NewPracticeRepo(db)
	started := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)

	err := repo.CreateSession(t.Context(), practice.PracticeSession{
		ID:         "sess-1",
		Module:     practice.ModuleFretboardTrainer,
		Category:   practice.CategoryNoteID,
		Difficulty: practice.DifficultyBeginner,
		Status:     practice.StatusInProgress,
		StartedAt:  started,
	})
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	if err := repo.RecordAttempt(t.Context(), practice.ExerciseAttempt{
		SessionID:      "sess-1",
		QuestionIndex:  0,
		Category:       practice.CategoryNoteID,
		PromptJSON:     `{"prompt":"q0"}`,
		ExpectedJSON:   `{"note":"A"}`,
		SubmittedJSON:  `{"note":"A"}`,
		IsCorrect:      true,
		ResponseTimeMs: 420,
		AnsweredAt:     started.Add(1 * time.Second),
	}); err != nil {
		t.Fatalf("RecordAttempt 0: %v", err)
	}

	if err := repo.RecordAttempt(t.Context(), practice.ExerciseAttempt{
		SessionID:      "sess-1",
		QuestionIndex:  1,
		Category:       practice.CategoryNoteID,
		PromptJSON:     `{"prompt":"q1"}`,
		ExpectedJSON:   `{"note":"G"}`,
		SubmittedJSON:  `{"note":"F"}`,
		IsCorrect:      false,
		ResponseTimeMs: 610,
		AnsweredAt:     started.Add(2 * time.Second),
	}); err != nil {
		t.Fatalf("RecordAttempt 1: %v", err)
	}

	got, err := repo.GetSession(t.Context(), "sess-1")
	if err != nil {
		t.Fatalf("GetSession: %v", err)
	}
	if got.TotalQuestions != 2 || got.CorrectCount != 1 {
		t.Errorf("counters = (%d/%d), want (1/2)", got.CorrectCount, got.TotalQuestions)
	}

	if _, err := db.SQL().ExecContext(t.Context(), "DELETE FROM practice_sessions WHERE id = ?", "sess-1"); err != nil {
		t.Fatalf("delete session: %v", err)
	}
	var attemptCount int
	if err := db.SQL().QueryRowContext(t.Context(), "SELECT COUNT(*) FROM exercise_attempts WHERE session_id = ?", "sess-1").Scan(&attemptCount); err != nil {
		t.Fatalf("count attempts: %v", err)
	}
	if attemptCount != 0 {
		t.Errorf("attemptCount after cascade delete = %d, want 0", attemptCount)
	}
}

func TestPracticeRepo_CompletedOnlyStatsAndSessionClosedGuard(t *testing.T) {
	t.Parallel()

	db, _ := openTestDB(t)
	defer func() { _ = db.Close() }()

	repo := sqlite.NewPracticeRepo(db)
	base := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)

	seedPracticeTestSession(t, repo, base, "completed-1", practice.CategoryFindNote, true)
	seedPracticeTestSession(t, repo, base, "abandoned-1", practice.CategoryScaleID, false)

	assertSessionClosedGuards(t, repo, base)
	assertCompletedOnlyStats(t, repo)
}

func seedPracticeTestSession(t *testing.T, repo *sqlite.PracticeRepo, base time.Time, id string, cat practice.ExerciseCategory, correct bool) {
	t.Helper()

	if err := repo.CreateSession(t.Context(), practice.PracticeSession{
		ID:         id,
		Module:     practice.ModuleFretboardTrainer,
		Category:   cat,
		Difficulty: practice.DifficultyIntermediate,
		Status:     practice.StatusInProgress,
		StartedAt:  base,
	}); err != nil {
		t.Fatalf("CreateSession(%s): %v", id, err)
	}
	if err := repo.RecordAttempt(t.Context(), practice.ExerciseAttempt{
		SessionID:     id,
		QuestionIndex: 0,
		Category:      cat,
		PromptJSON:    `{}`,
		ExpectedJSON:  `{}`,
		SubmittedJSON: `{}`,
		IsCorrect:     correct,
		AnsweredAt:    base.Add(5 * time.Second),
	}); err != nil {
		t.Fatalf("RecordAttempt(%s): %v", id, err)
	}
}

func assertSessionClosedGuards(t *testing.T, repo *sqlite.PracticeRepo, base time.Time) {
	t.Helper()

	finalized, err := repo.FinalizeSession(t.Context(), "completed-1", practice.StatusCompleted, base.Add(60*time.Second), 60)
	if err != nil {
		t.Fatalf("FinalizeSession completed: %v", err)
	}
	if finalized.Status != practice.StatusCompleted || finalized.DurationSec != 60 {
		t.Errorf("finalized = %+v", finalized)
	}
	if _, err := repo.FinalizeSession(t.Context(), "abandoned-1", practice.StatusAbandoned, base.Add(120*time.Second), 120); err != nil {
		t.Fatalf("FinalizeSession abandoned: %v", err)
	}
	if _, err := repo.FinalizeSession(t.Context(), "completed-1", practice.StatusCompleted, base.Add(70*time.Second), 70); !errors.Is(err, domain.ErrSessionClosed) {
		t.Errorf("double finalize error = %v, want ErrSessionClosed", err)
	}
	if _, err := repo.FinalizeSession(t.Context(), "missing", practice.StatusCompleted, base, 0); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("missing finalize error = %v, want ErrNotFound", err)
	}
	if _, err := repo.GetSession(t.Context(), "missing"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("GetSession missing error = %v, want ErrNotFound", err)
	}
}

func assertCompletedOnlyStats(t *testing.T, repo *sqlite.PracticeRepo) {
	t.Helper()

	recent, err := repo.ListRecentCompletedSessions(t.Context(), 5)
	if err != nil {
		t.Fatalf("ListRecentCompletedSessions: %v", err)
	}
	if len(recent) != 1 || recent[0].ID != "completed-1" {
		t.Fatalf("recent = %+v, want only completed-1", recent)
	}

	stats, err := repo.GetCompletedStats(t.Context())
	if err != nil {
		t.Fatalf("GetCompletedStats: %v", err)
	}
	if stats.TotalSessions != 1 || stats.TotalDurationSec != 60 || stats.TotalQuestions != 1 || stats.TotalCorrect != 1 {
		t.Errorf("stats = %+v, want sessions=1 dur=60 q=1 c=1", stats)
	}
	if stats.ByCategory[practice.CategoryFindNote] != (practice.AttemptTally{TotalCount: 1, CorrectCount: 1}) {
		t.Errorf("find_note tally = %+v", stats.ByCategory[practice.CategoryFindNote])
	}
	if stats.ByCategory[practice.CategoryScaleID].TotalCount != 0 {
		t.Errorf("abandoned scale_id leaked into stats: %+v", stats.ByCategory[practice.CategoryScaleID])
	}
}

func TestPracticeRepo_CountsAllCompletedBeyondLimit(t *testing.T) {
	t.Parallel()

	db, _ := openTestDB(t)
	defer func() { _ = db.Close() }()

	repo := sqlite.NewPracticeRepo(db)
	base := time.Date(2026, 12, 30, 8, 0, 0, 0, time.UTC)

	for i := range 6 {
		id := "sess-" + string(rune('a'+i))
		started := base.Add(time.Duration(i) * time.Minute)
		if err := repo.CreateSession(t.Context(), practice.PracticeSession{
			ID:         id,
			Module:     practice.ModuleFretboardTrainer,
			Category:   practice.CategoryNoteID,
			Difficulty: practice.DifficultyBeginner,
			Status:     practice.StatusInProgress,
			StartedAt:  started,
		}); err != nil {
			t.Fatalf("CreateSession(%s): %v", id, err)
		}
		if _, err := repo.FinalizeSession(t.Context(), id, practice.StatusCompleted, started.Add(10*time.Second), 10); err != nil {
			t.Fatalf("FinalizeSession(%s): %v", id, err)
		}
	}

	recent, err := repo.ListRecentCompletedSessions(t.Context(), 5)
	if err != nil {
		t.Fatalf("ListRecentCompletedSessions: %v", err)
	}
	stats, err := repo.GetCompletedStats(t.Context())
	if err != nil {
		t.Fatalf("GetCompletedStats: %v", err)
	}
	if len(recent) != 5 || stats.TotalSessions != 6 || stats.TotalDurationSec != 60 {
		t.Errorf("got recent=%d totalSessions=%d dur=%d, want 5, 6, 60", len(recent), stats.TotalSessions, stats.TotalDurationSec)
	}
}
