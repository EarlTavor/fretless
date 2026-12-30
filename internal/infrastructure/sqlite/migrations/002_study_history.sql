CREATE TABLE IF NOT EXISTS study_history (
    scale_id           TEXT NOT NULL,
    root_key           TEXT NOT NULL,
    teaching_system_id TEXT NOT NULL DEFAULT '',
    last_studied_at    TEXT NOT NULL,
    PRIMARY KEY (scale_id, root_key, teaching_system_id)
);

CREATE INDEX IF NOT EXISTS idx_study_history_last_studied_at
    ON study_history (last_studied_at DESC);
