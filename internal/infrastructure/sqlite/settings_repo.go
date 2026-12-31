package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"fretless/internal/domain"
	"fretless/internal/domain/music"

	settingsapp "fretless/internal/application/settings"
	domainsettings "fretless/internal/domain/settings"
)

var _ settingsapp.Repository = (*SettingsRepo)(nil)

// SettingsRepo persists singleton AppSettings in SQLite.
type SettingsRepo struct {
	db *DB
}

// NewSettingsRepo constructs a SettingsRepo backed by db.
func NewSettingsRepo(db *DB) *SettingsRepo {
	return &SettingsRepo{db: db}
}

// Get loads row id = 1 from app_settings, returning domain.ErrNotFound if absent.
func (r *SettingsRepo) Get(ctx context.Context) (domainsettings.AppSettings, error) {
	const query = `
		SELECT
			fret_count,
			tuning_id,
			default_label_mode,
			default_view_mode,
			preferred_accidental,
			audio_input_device_id,
			audio_input_device_name,
			audio_channel_mode,
			audio_threshold_dbfs,
			audio_reference_a4_hz,
			practice_difficulty,
			practice_strict_spell,
			practice_question_count,
			ui_scale
		FROM app_settings
		WHERE id = 1`

	var (
		out         domainsettings.AppSettings
		labelMode   string
		viewMode    string
		accPref     string
		channelMode string
		difficulty  string
		strictSpell int
	)

	err := r.db.sqlDB.QueryRowContext(ctx, query).Scan(
		&out.Fretboard.FretCount,
		&out.Fretboard.TuningID,
		&labelMode,
		&viewMode,
		&accPref,
		&out.Audio.InputDeviceID,
		&out.Audio.InputDeviceName,
		&channelMode,
		&out.Audio.DetectionThreshold,
		&out.Audio.ReferenceA4Hz,
		&difficulty,
		&strictSpell,
		&out.Practice.DefaultQuestionCount,
		&out.Appearance.UIScale,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domainsettings.AppSettings{}, domain.ErrNotFound
		}
		return domainsettings.AppSettings{}, fmt.Errorf("query app_settings: %w", err)
	}

	out.Fretboard.DefaultLabelMode = music.LabelMode(labelMode)
	out.Fretboard.DefaultViewMode = music.ViewMode(viewMode)
	out.Fretboard.PreferredAccidental = domainsettings.AccidentalPreference(accPref)
	out.Audio.ChannelMode = domainsettings.ChannelMode(channelMode)
	out.Practice.DefaultDifficulty = domainsettings.DifficultyLevel(difficulty)
	out.Practice.StrictSpelling = strictSpell == 1

	return out, nil
}

// Save upserts singleton row id = 1 in app_settings.
func (r *SettingsRepo) Save(ctx context.Context, next domainsettings.AppSettings) error {
	const query = `
		INSERT INTO app_settings (
			id,
			fret_count,
			tuning_id,
			default_label_mode,
			default_view_mode,
			preferred_accidental,
			audio_input_device_id,
			audio_input_device_name,
			audio_channel_mode,
			audio_threshold_dbfs,
			audio_reference_a4_hz,
			practice_difficulty,
			practice_strict_spell,
			practice_question_count,
			ui_scale,
			updated_at
		) VALUES (1, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
		ON CONFLICT(id) DO UPDATE SET
			fret_count              = excluded.fret_count,
			tuning_id               = excluded.tuning_id,
			default_label_mode      = excluded.default_label_mode,
			default_view_mode       = excluded.default_view_mode,
			preferred_accidental    = excluded.preferred_accidental,
			audio_input_device_id   = excluded.audio_input_device_id,
			audio_input_device_name = excluded.audio_input_device_name,
			audio_channel_mode      = excluded.audio_channel_mode,
			audio_threshold_dbfs    = excluded.audio_threshold_dbfs,
			audio_reference_a4_hz   = excluded.audio_reference_a4_hz,
			practice_difficulty     = excluded.practice_difficulty,
			practice_strict_spell   = excluded.practice_strict_spell,
			practice_question_count = excluded.practice_question_count,
			ui_scale                = excluded.ui_scale,
			updated_at              = excluded.updated_at`

	strictSpell := 0
	if next.Practice.StrictSpelling {
		strictSpell = 1
	}

	_, err := r.db.sqlDB.ExecContext(
		ctx,
		query,
		next.Fretboard.FretCount,
		next.Fretboard.TuningID,
		string(next.Fretboard.DefaultLabelMode),
		string(next.Fretboard.DefaultViewMode),
		string(next.Fretboard.PreferredAccidental),
		next.Audio.InputDeviceID,
		next.Audio.InputDeviceName,
		string(next.Audio.ChannelMode),
		next.Audio.DetectionThreshold,
		next.Audio.ReferenceA4Hz,
		string(next.Practice.DefaultDifficulty),
		strictSpell,
		next.Practice.DefaultQuestionCount,
		next.Appearance.UIScale,
	)
	if err != nil {
		return fmt.Errorf("save app_settings: %w", err)
	}

	return nil
}
