package sqlite

import (
	"context"
	"fmt"
	"fretless/internal/domain/practice"
	"time"

	scaleapp "fretless/internal/application/scale"
)

const (
	defaultRecentHistoryLimit = 10
	historyTimestampLayout    = "2006-01-02T15:04:05.000Z"
)

var _ scaleapp.StudyHistoryRepository = (*HistoryRepo)(nil)

// HistoryRepo persists scale study history rows in SQLite.
type HistoryRepo struct {
	db *DB
}

// NewHistoryRepo constructs a HistoryRepo backed by db.
func NewHistoryRepo(db *DB) *HistoryRepo {
	return &HistoryRepo{db: db}
}

// RecordStudy upserts the last studied timestamp for a (scale_id, root_key, teaching_system_id) tuple.
func (r *HistoryRepo) RecordStudy(ctx context.Context, record scaleapp.StudyRecord) error {
	const query = `
		INSERT INTO study_history (scale_id, root_key, teaching_system_id, last_studied_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT (scale_id, root_key, teaching_system_id)
		DO UPDATE SET last_studied_at = excluded.last_studied_at`

	timestamp := record.LastStudiedAt.UTC().Format(historyTimestampLayout)
	_, err := r.db.sqlDB.ExecContext(
		ctx,
		query,
		record.ScaleID,
		record.RootKey,
		record.TeachingSystemID,
		timestamp,
	)
	if err != nil {
		return fmt.Errorf("upsert study_history: %w", err)
	}

	return nil
}

// ListRecent returns the most recently studied records in descending timestamp order.
func (r *HistoryRepo) ListRecent(ctx context.Context, limit int) ([]scaleapp.StudyRecord, error) {
	if limit <= 0 {
		limit = defaultRecentHistoryLimit
	}

	const query = `
		SELECT scale_id, root_key, teaching_system_id, last_studied_at
		FROM study_history
		ORDER BY last_studied_at DESC, scale_id ASC, root_key ASC
		LIMIT ?`

	rows, err := r.db.sqlDB.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("query study_history: %w", err)
	}
	defer func() { _ = rows.Close() }()

	records := make([]scaleapp.StudyRecord, 0, limit)
	for rows.Next() {
		var (
			rec   scaleapp.StudyRecord
			rawTS string
		)
		if err := rows.Scan(&rec.ScaleID, &rec.RootKey, &rec.TeachingSystemID, &rawTS); err != nil {
			return nil, fmt.Errorf("scan study_history row: %w", err)
		}
		parsed, err := time.Parse(time.RFC3339Nano, rawTS)
		if err != nil {
			return nil, fmt.Errorf("parse study_history timestamp %q: %w", rawTS, err)
		}
		rec.LastStudiedAt = parsed.UTC()
		records = append(records, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate study_history: %w", err)
	}

	return records, nil
}

// ListRecentStudies returns recent scale studies as practice.StudyRecord values for dashboard reads.
func (r *HistoryRepo) ListRecentStudies(ctx context.Context, limit int) ([]practice.StudyRecord, error) {
	items, err := r.ListRecent(ctx, limit)
	if err != nil {
		return nil, err
	}

	out := make([]practice.StudyRecord, len(items))
	for i, item := range items {
		out[i] = practice.StudyRecord{
			ScaleID:          item.ScaleID,
			RootKey:          item.RootKey,
			TeachingSystemID: item.TeachingSystemID,
			LastStudiedAt:    item.LastStudiedAt,
		}
	}

	return out, nil
}
