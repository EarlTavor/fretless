CREATE TABLE IF NOT EXISTS practice_sessions (
    id                 TEXT    PRIMARY KEY,
    module             TEXT    NOT NULL
                       CHECK (module IN ('pattern_trainer', 'fretboard_trainer')),
    category           TEXT    NOT NULL
                       CHECK (category IN ('note_id', 'find_note', 'scale_id', 'degree_id')),
    scale_id           TEXT    NOT NULL DEFAULT '',
    root_key           TEXT    NOT NULL DEFAULT '',
    teaching_system_id TEXT    NOT NULL DEFAULT '',
    position_index     INTEGER NOT NULL DEFAULT 0,
    difficulty         TEXT    NOT NULL
                       CHECK (difficulty IN ('beginner', 'intermediate', 'advanced')),
    status             TEXT    NOT NULL
                       CHECK (status IN ('in_progress', 'completed', 'abandoned')),
    started_at         TEXT    NOT NULL,
    ended_at           TEXT,
    duration_seconds   INTEGER NOT NULL DEFAULT 0
                       CHECK (duration_seconds >= 0),
    total_questions    INTEGER NOT NULL DEFAULT 0
                       CHECK (total_questions >= 0),
    correct_count      INTEGER NOT NULL DEFAULT 0
                       CHECK (correct_count >= 0 AND correct_count <= total_questions)
);

CREATE INDEX IF NOT EXISTS idx_practice_sessions_status_ended
    ON practice_sessions (status, ended_at DESC);

CREATE INDEX IF NOT EXISTS idx_practice_sessions_started_at
    ON practice_sessions (started_at DESC);

CREATE TABLE IF NOT EXISTS exercise_attempts (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    session_id       TEXT    NOT NULL
                     REFERENCES practice_sessions(id) ON DELETE CASCADE,
    question_index   INTEGER NOT NULL,
    category         TEXT    NOT NULL
                     CHECK (category IN ('note_id', 'find_note', 'scale_id', 'degree_id')),
    prompt_json      TEXT    NOT NULL,
    expected_json    TEXT    NOT NULL,
    submitted_json   TEXT    NOT NULL,
    is_correct       INTEGER NOT NULL
                     CHECK (is_correct IN (0, 1)),
    response_time_ms INTEGER NOT NULL DEFAULT 0
                     CHECK (response_time_ms >= 0),
    answered_at      TEXT    NOT NULL,
    UNIQUE (session_id, question_index)
);

CREATE INDEX IF NOT EXISTS idx_exercise_attempts_session_order
    ON exercise_attempts (session_id, question_index ASC);
