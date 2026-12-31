package sqlite_test

import (
	"fretless/internal/infrastructure/sqlite"
	"path/filepath"
	"testing"

	domainsettings "fretless/internal/domain/settings"
)

func openTestDB(t *testing.T) (*sqlite.DB, string) {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "fretless.db")
	db, err := sqlite.Open(t.Context(), dbPath)
	if err != nil {
		t.Fatalf("sqlite.Open: %v", err)
	}
	if err := db.Migrate(t.Context()); err != nil {
		_ = db.Close()
		t.Fatalf("db.Migrate: %v", err)
	}

	return db, dbPath
}

func assertSQLitePragmasAndConstraints(t *testing.T, db *sqlite.DB) {
	t.Helper()

	var journalMode string
	if err := db.SQL().QueryRowContext(t.Context(), "PRAGMA journal_mode;").Scan(&journalMode); err != nil {
		t.Fatalf("query journal_mode: %v", err)
	}
	if journalMode != "wal" {
		t.Errorf("journal_mode = %q, want wal", journalMode)
	}

	var foreignKeys int
	if err := db.SQL().QueryRowContext(t.Context(), "PRAGMA foreign_keys;").Scan(&foreignKeys); err != nil {
		t.Fatalf("query foreign_keys: %v", err)
	}
	if foreignKeys != 1 {
		t.Errorf("foreign_keys = %d, want 1", foreignKeys)
	}

	var migrationCount int
	if err := db.SQL().QueryRowContext(t.Context(), "SELECT COUNT(*) FROM schema_migrations WHERE version = ?", "001_initial.sql").Scan(&migrationCount); err != nil {
		t.Fatalf("query schema_migrations: %v", err)
	}
	if migrationCount != 1 {
		t.Errorf("schema_migrations count for 001_initial.sql = %d, want 1", migrationCount)
	}

	if _, err := db.SQL().ExecContext(t.Context(), "INSERT INTO app_settings (id) VALUES (2)"); err == nil {
		t.Errorf("expected CHECK (id = 1) to reject id = 2")
	}
	if _, err := db.SQL().ExecContext(t.Context(), "UPDATE app_settings SET ui_scale = 1.15 WHERE id = 1"); err == nil {
		t.Errorf("expected CHECK constraint to reject ui_scale = 1.15")
	}
}

func TestOpenAndMigrate_PragmasSingletonAndIdempotency(t *testing.T) {
	t.Parallel()

	db, dbPath := openTestDB(t)
	assertSQLitePragmasAndConstraints(t, db)

	custom := domainsettings.Default()
	custom.Fretboard.TuningID = "drop_d"
	if err := sqlite.NewSettingsRepo(db).Save(t.Context(), custom); err != nil {
		t.Fatalf("Save custom: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	reopened, err := sqlite.Open(t.Context(), dbPath)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer func() { _ = reopened.Close() }()

	if err := reopened.Migrate(t.Context()); err != nil {
		t.Fatalf("re-migrate: %v", err)
	}

	got, err := sqlite.NewSettingsRepo(reopened).Get(t.Context())
	if err != nil {
		t.Fatalf("Get after reopen: %v", err)
	}
	if got.Fretboard.TuningID != "drop_d" {
		t.Errorf("TuningID = %q after re-migrate, want drop_d", got.Fretboard.TuningID)
	}
}

func TestSettingsRepo_RoundTripAcrossAllSections(t *testing.T) {
	t.Parallel()

	db, dbPath := openTestDB(t)
	repo := sqlite.NewSettingsRepo(db)

	gotDefault, err := repo.Get(t.Context())
	if err != nil {
		t.Fatalf("Get default: %v", err)
	}
	if gotDefault != domainsettings.Default() {
		t.Errorf("initial row = %+v, want %+v", gotDefault, domainsettings.Default())
	}

	next := domainsettings.AppSettings{
		Fretboard: domainsettings.FretboardSettings{
			FretCount:           24,
			TuningID:            "eb_standard",
			DefaultLabelMode:    "degree",
			DefaultViewMode:     "position",
			PreferredAccidental: domainsettings.AccidentalFlat,
		},
		Audio: domainsettings.AudioSettings{
			InputDeviceID:      "dev-123",
			InputDeviceName:    "USB Guitar Interface",
			ChannelMode:        domainsettings.ChannelLeft,
			DetectionThreshold: -38.5,
			ReferenceA4Hz:      442.0,
		},
		Practice: domainsettings.PracticeSettings{
			DefaultDifficulty:    domainsettings.DifficultyAdvanced,
			StrictSpelling:       true,
			DefaultQuestionCount: 25,
		},
		Appearance: domainsettings.AppearanceSettings{
			UIScale: 1.25,
		},
	}

	if err := repo.Save(t.Context(), next); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	reopened, err := sqlite.Open(t.Context(), dbPath)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer func() { _ = reopened.Close() }()

	got, err := sqlite.NewSettingsRepo(reopened).Get(t.Context())
	if err != nil {
		t.Fatalf("Get after reopen: %v", err)
	}
	if got != next {
		t.Errorf("round-trip mismatch:\ngot:  %+v\nwant: %+v", got, next)
	}
}
