CREATE TABLE IF NOT EXISTS app_settings (
    id                      INTEGER PRIMARY KEY CHECK (id = 1),
    fret_count              INTEGER NOT NULL DEFAULT 22
                            CHECK (fret_count BETWEEN 12 AND 24),
    tuning_id               TEXT    NOT NULL DEFAULT 'standard_6',
    default_label_mode      TEXT    NOT NULL DEFAULT 'note'
                            CHECK (default_label_mode IN ('note', 'degree', 'hidden')),
    default_view_mode       TEXT    NOT NULL DEFAULT 'full'
                            CHECK (default_view_mode IN ('position', 'full')),
    preferred_accidental    TEXT    NOT NULL DEFAULT 'auto'
                            CHECK (preferred_accidental IN ('auto', 'sharp', 'flat')),
    audio_input_device_id   TEXT    NOT NULL DEFAULT '',
    audio_input_device_name TEXT    NOT NULL DEFAULT '',
    audio_channel_mode      TEXT    NOT NULL DEFAULT 'auto'
                            CHECK (audio_channel_mode IN ('auto', 'left', 'right', 'mono_mix')),
    audio_threshold_dbfs    REAL    NOT NULL DEFAULT -45.0
                            CHECK (audio_threshold_dbfs BETWEEN -80.0 AND -5.0),
    audio_reference_a4_hz   REAL    NOT NULL DEFAULT 440.0
                            CHECK (audio_reference_a4_hz BETWEEN 415.0 AND 466.0),
    practice_difficulty     TEXT    NOT NULL DEFAULT 'beginner'
                            CHECK (practice_difficulty IN ('beginner', 'intermediate', 'advanced')),
    practice_strict_spell   INTEGER NOT NULL DEFAULT 0
                            CHECK (practice_strict_spell IN (0, 1)),
    practice_question_count INTEGER NOT NULL DEFAULT 10
                            CHECK (practice_question_count BETWEEN 5 AND 50),
    ui_scale                REAL    NOT NULL DEFAULT 1.0
                            CHECK (ui_scale IN (0.9, 1.0, 1.1, 1.25)),
    updated_at              TEXT    NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);

INSERT OR IGNORE INTO app_settings (id) VALUES (1);
