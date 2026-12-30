package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"fretless/internal/domain"
	"fretless/internal/domain/practice"
	"time"
)

const (
	defaultRecentSessionsLimit = 5
	practiceTimestampLayout    = "2006-01-02T15:04:05.000Z"
)

// PracticeRepo persists practice sessions and exercise attempts in SQLite.
type PracticeRepo struct {
	db *DB
}

// NewPracticeRepo constructs a PracticeRepo backed by db.
func NewPracticeRepo(db *DB) *PracticeRepo {
	return &PracticeRepo{db: db}
}

// CreateSession inserts a new practice session row.
func (r *PracticeRepo) CreateSession(ctx context.Context, session practice.PracticeSession) error {
	const query = `
		INSERT INTO practice_sessions (
			id, module, category, scale_id, root_key, teaching_system_id,
			position_index, difficulty, status, started_at, ended_at,
			duration_seconds, total_questions, correct_count
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	var endedAt any
	if session.EndedAt != nil {
		endedAt = session.EndedAt.UTC().Format(practiceTimestampLayout)
	}

	_, err := r.db.sqlDB.ExecContext(
		ctx,
		query,
		session.ID,
		string(session.Module),
		string(session.Category),
		session.ScaleID,
		session.RootKey,
		session.TeachingSystemID,
		session.PositionIndex,
		string(session.Difficulty),
		string(session.Status),
		session.StartedAt.UTC().Format(practiceTimestampLayout),
		endedAt,
		session.DurationSec,
		session.TotalQuestions,
		session.CorrectCount,
	)
	if err != nil {
		return fmt.Errorf("insert practice_session: %w", err)
	}

	return nil
}

// GetSession retrieves a practice session by id, returning domain.ErrNotFound when absent.
func (r *PracticeRepo) GetSession(ctx context.Context, id string) (practice.PracticeSession, error) {
	const query = `
		SELECT id, module, category, scale_id, root_key, teaching_system_id,
		       position_index, difficulty, status, started_at, ended_at,
		       duration_seconds, total_questions, correct_count
		FROM practice_sessions
		WHERE id = ?`

	row := r.db.sqlDB.QueryRowContext(ctx, query, id)
	sess, err := scanPracticeSession(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return practice.PracticeSession{}, fmt.Errorf("%w: practice session %q", domain.ErrNotFound, id)
		}
		return practice.PracticeSession{}, fmt.Errorf("query practice_session: %w", err)
	}

	return sess, nil
}

// RecordAttempt inserts an exercise attempt and increments session counters atomically.
func (r *PracticeRepo) RecordAttempt(ctx context.Context, attempt practice.ExerciseAttempt) error {
	tx, err := r.db.sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin record attempt tx: %w", err)
	}
	defer func() {
		if err != nil && !errors.Is(err, sql.ErrTxDone) {
			_ = tx.Rollback()
		}
	}()

	isCorrectInt := 0
	if attempt.IsCorrect {
		isCorrectInt = 1
	}

	const insertAttempt = `
		INSERT INTO exercise_attempts (
			session_id, question_index, category, prompt_json, expected_json,
			submitted_json, is_correct, response_time_ms, answered_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`

	if _, err = tx.ExecContext(
		ctx,
		insertAttempt,
		attempt.SessionID,
		attempt.QuestionIndex,
		string(attempt.Category),
		attempt.PromptJSON,
		attempt.ExpectedJSON,
		attempt.SubmittedJSON,
		isCorrectInt,
		attempt.ResponseTimeMs,
		attempt.AnsweredAt.UTC().Format(practiceTimestampLayout),
	); err != nil {
		return fmt.Errorf("insert exercise_attempt: %w", err)
	}

	const updateCounters = `
		UPDATE practice_sessions
		SET total_questions = total_questions + 1,
		    correct_count = correct_count + ?
		WHERE id = ? AND status = 'in_progress'`

	res, execErr := tx.ExecContext(ctx, updateCounters, isCorrectInt, attempt.SessionID)
	if execErr != nil {
		err = fmt.Errorf("update practice_session counters: %w", execErr)
		return err
	}
	affected, affErr := res.RowsAffected()
	if affErr != nil {
		err = fmt.Errorf("rows affected updating practice_session: %w", affErr)
		return err
	}
	if affected == 0 {
		err = fmt.Errorf("%w: session %q is closed or missing", domain.ErrSessionClosed, attempt.SessionID)
		return err
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit record attempt tx: %w", err)
	}

	return nil
}

// FinalizeSession transitions an in-progress session to completed or abandoned.
func (r *PracticeRepo) FinalizeSession(
	ctx context.Context,
	id string,
	status practice.SessionStatus,
	endedAt time.Time,
	durationSec int,
) (practice.PracticeSession, error) {
	if status != practice.StatusCompleted && status != practice.StatusAbandoned {
		return practice.PracticeSession{}, fmt.Errorf("%w: invalid finalize status %q", domain.ErrInvalidInput, status)
	}

	tx, err := r.db.sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return practice.PracticeSession{}, fmt.Errorf("begin finalize session tx: %w", err)
	}
	defer func() {
		if err != nil && !errors.Is(err, sql.ErrTxDone) {
			_ = tx.Rollback()
		}
	}()

	var currentStatus string
	if scanErr := tx.QueryRowContext(ctx, "SELECT status FROM practice_sessions WHERE id = ?", id).Scan(&currentStatus); scanErr != nil {
		if errors.Is(scanErr, sql.ErrNoRows) {
			err = fmt.Errorf("%w: practice session %q", domain.ErrNotFound, id)
			return practice.PracticeSession{}, err
		}
		err = fmt.Errorf("query practice_session status: %w", scanErr)
		return practice.PracticeSession{}, err
	}
	if practice.SessionStatus(currentStatus) != practice.StatusInProgress {
		err = fmt.Errorf("%w: %s", domain.ErrSessionClosed, id)
		return practice.PracticeSession{}, err
	}

	const updateQuery = `
		UPDATE practice_sessions
		SET status = ?, ended_at = ?, duration_seconds = ?
		WHERE id = ? AND status = 'in_progress'`

	safeDuration := max(0, durationSec)
	if _, err = tx.ExecContext(ctx, updateQuery, string(status), endedAt.UTC().Format(practiceTimestampLayout), safeDuration, id); err != nil {
		return practice.PracticeSession{}, fmt.Errorf("update practice_session status: %w", err)
	}

	const selectQuery = `
		SELECT id, module, category, scale_id, root_key, teaching_system_id,
		       position_index, difficulty, status, started_at, ended_at,
		       duration_seconds, total_questions, correct_count
		FROM practice_sessions
		WHERE id = ?`

	sess, scanErr := scanPracticeSession(tx.QueryRowContext(ctx, selectQuery, id))
	if scanErr != nil {
		err = fmt.Errorf("reload practice_session: %w", scanErr)
		return practice.PracticeSession{}, err
	}

	if err = tx.Commit(); err != nil {
		return practice.PracticeSession{}, fmt.Errorf("commit finalize session tx: %w", err)
	}

	return sess, nil
}

// ListRecentCompletedSessions returns completed sessions ordered newest-first.
func (r *PracticeRepo) ListRecentCompletedSessions(ctx context.Context, limit int) ([]practice.PracticeSession, error) {
	if limit <= 0 {
		limit = defaultRecentSessionsLimit
	}

	const query = `
		SELECT id, module, category, scale_id, root_key, teaching_system_id,
		       position_index, difficulty, status, started_at, ended_at,
		       duration_seconds, total_questions, correct_count
		FROM practice_sessions
		WHERE status = 'completed'
		ORDER BY ended_at DESC, started_at DESC
		LIMIT ?`

	rows, err := r.db.sqlDB.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("query recent completed sessions: %w", err)
	}
	defer func() { _ = rows.Close() }()

	sessions := make([]practice.PracticeSession, 0, limit)
	for rows.Next() {
		sess, err := scanPracticeSession(rows)
		if err != nil {
			return nil, fmt.Errorf("scan practice_session row: %w", err)
		}
		sessions = append(sessions, sess)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate recent completed sessions: %w", err)
	}

	return sessions, nil
}

// GetCompletedStats aggregates session count, duration, question totals, and per-category accuracy for completed sessions only.
func (r *PracticeRepo) GetCompletedStats(ctx context.Context) (practice.CompletedStats, error) {
	var stats practice.CompletedStats
	const totalsQuery = `
		SELECT COUNT(*),
		       COALESCE(SUM(duration_seconds), 0),
		       COALESCE(SUM(total_questions), 0),
		       COALESCE(SUM(correct_count), 0)
		FROM practice_sessions
		WHERE status = 'completed'`

	if err := r.db.sqlDB.QueryRowContext(ctx, totalsQuery).Scan(&stats.TotalSessions, &stats.TotalDurationSec, &stats.TotalQuestions, &stats.TotalCorrect); err != nil {
		return practice.CompletedStats{}, fmt.Errorf("query completed session totals: %w", err)
	}

	const categoryQuery = `
		SELECT ea.category, COUNT(*), COALESCE(SUM(ea.is_correct), 0)
		FROM exercise_attempts ea
		INNER JOIN practice_sessions ps ON ps.id = ea.session_id
		WHERE ps.status = 'completed'
		GROUP BY ea.category`

	rows, qErr := r.db.sqlDB.QueryContext(ctx, categoryQuery)
	if qErr != nil {
		return practice.CompletedStats{}, fmt.Errorf("query completed category stats: %w", qErr)
	}
	defer func() { _ = rows.Close() }()

	stats.ByCategory = make(map[practice.ExerciseCategory]practice.AttemptTally)
	for rows.Next() {
		var (
			rawCat  string
			total   int
			correct int
		)
		if scanErr := rows.Scan(&rawCat, &total, &correct); scanErr != nil {
			return practice.CompletedStats{}, fmt.Errorf("scan category stat row: %w", scanErr)
		}
		stats.ByCategory[practice.ExerciseCategory(rawCat)] = practice.AttemptTally{
			TotalCount:   total,
			CorrectCount: correct,
		}
	}
	if iterErr := rows.Err(); iterErr != nil {
		return practice.CompletedStats{}, fmt.Errorf("iterate category stats: %w", iterErr)
	}

	return stats, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanPracticeSession(s rowScanner) (practice.PracticeSession, error) {
	var (
		sess       practice.PracticeSession
		moduleStr  string
		catStr     string
		diffStr    string
		statusStr  string
		startedRaw string
		endedRaw   sql.NullString
	)
	if err := s.Scan(
		&sess.ID,
		&moduleStr,
		&catStr,
		&sess.ScaleID,
		&sess.RootKey,
		&sess.TeachingSystemID,
		&sess.PositionIndex,
		&diffStr,
		&statusStr,
		&startedRaw,
		&endedRaw,
		&sess.DurationSec,
		&sess.TotalQuestions,
		&sess.CorrectCount,
	); err != nil {
		return practice.PracticeSession{}, err
	}

	started, err := time.Parse(time.RFC3339Nano, startedRaw)
	if err != nil {
		return practice.PracticeSession{}, fmt.Errorf("parse started_at %q: %w", startedRaw, err)
	}
	sess.StartedAt = started.UTC()
	sess.Module = practice.PracticeModule(moduleStr)
	sess.Category = practice.ExerciseCategory(catStr)
	sess.Difficulty = practice.DifficultyLevel(diffStr)
	sess.Status = practice.SessionStatus(statusStr)

	if endedRaw.Valid && endedRaw.String != "" {
		ended, err := time.Parse(time.RFC3339Nano, endedRaw.String)
		if err != nil {
			return practice.PracticeSession{}, fmt.Errorf("parse ended_at %q: %w", endedRaw.String, err)
		}
		endedUTC := ended.UTC()
		sess.EndedAt = &endedUTC
	}

	return sess, nil
}
