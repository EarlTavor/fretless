package sqlite_test

import (
	"fretless/internal/infrastructure/sqlite"
	"testing"
	"time"

	scaleapp "fretless/internal/application/scale"
)

const (
	testHistoryScaleMinorPent = "minor_pentatonic"
	testHistoryScaleMajor     = "major_scale"
	testHistorySystemPent5    = "pentatonic_5pos"
)

func TestMigrate_AppliesStudyHistoryMigration(t *testing.T) {
	t.Parallel()

	db, _ := openTestDB(t)
	defer func() { _ = db.Close() }()

	for _, version := range []string{"001_initial.sql", "002_study_history.sql"} {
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

func TestHistoryRepo_RecordStudyUpsertAndEmptySystemID(t *testing.T) {
	t.Parallel()

	db, dbPath := openTestDB(t)
	repo := sqlite.NewHistoryRepo(db)

	t1 := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 12, 30, 11, 0, 0, 0, time.UTC)
	t3 := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)

	records := []scaleapp.StudyRecord{
		{ScaleID: testHistoryScaleMinorPent, RootKey: "A", TeachingSystemID: testHistorySystemPent5, LastStudiedAt: t1},
		{ScaleID: testHistoryScaleMinorPent, RootKey: "A", TeachingSystemID: testHistorySystemPent5, LastStudiedAt: t2},
		{ScaleID: testHistoryScaleMinorPent, RootKey: "A", TeachingSystemID: "", LastStudiedAt: t1},
		{ScaleID: testHistoryScaleMinorPent, RootKey: "A", TeachingSystemID: "", LastStudiedAt: t3},
	}

	for _, rec := range records {
		if err := repo.RecordStudy(t.Context(), rec); err != nil {
			t.Fatalf("RecordStudy(%+v): %v", rec, err)
		}
	}

	if err := db.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	reopened, err := sqlite.Open(t.Context(), dbPath)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer func() { _ = reopened.Close() }()

	got, err := sqlite.NewHistoryRepo(reopened).ListRecent(t.Context(), 10)
	if err != nil {
		t.Fatalf("ListRecent: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len(ListRecent) = %d, want 2 (%+v)", len(got), got)
	}
	if got[0].TeachingSystemID != "" || !got[0].LastStudiedAt.Equal(t3) {
		t.Errorf("got[0] = %+v, want empty system at %v", got[0], t3)
	}
	if got[1].TeachingSystemID != testHistorySystemPent5 || !got[1].LastStudiedAt.Equal(t2) {
		t.Errorf("got[1] = %+v, want pentatonic_5pos at %v", got[1], t2)
	}
}

func TestHistoryRepo_ListRecentOrderingAndLimitClamp(t *testing.T) {
	t.Parallel()

	db, _ := openTestDB(t)
	defer func() { _ = db.Close() }()

	repo := sqlite.NewHistoryRepo(db)
	base := time.Date(2026, 12, 30, 8, 0, 0, 0, time.UTC)

	seed := []scaleapp.StudyRecord{
		{ScaleID: testHistoryScaleMinorPent, RootKey: "A", TeachingSystemID: testHistorySystemPent5, LastStudiedAt: base},
		{ScaleID: testHistoryScaleMajor, RootKey: "C", TeachingSystemID: "3nps", LastStudiedAt: base.Add(1 * time.Minute)},
		{ScaleID: "natural_minor", RootKey: "E", TeachingSystemID: "caged", LastStudiedAt: base.Add(2 * time.Minute)},
	}
	for _, rec := range seed {
		if err := repo.RecordStudy(t.Context(), rec); err != nil {
			t.Fatalf("RecordStudy: %v", err)
		}
	}

	top2, err := repo.ListRecent(t.Context(), 2)
	if err != nil {
		t.Fatalf("ListRecent(2): %v", err)
	}
	if len(top2) != 2 {
		t.Fatalf("len(top2) = %d, want 2", len(top2))
	}
	if top2[0].ScaleID != "natural_minor" || top2[1].ScaleID != testHistoryScaleMajor {
		t.Errorf("unexpected order: %+v", top2)
	}

	clamped, err := repo.ListRecent(t.Context(), 0)
	if err != nil {
		t.Fatalf("ListRecent(0): %v", err)
	}
	if len(clamped) != 3 {
		t.Errorf("len(clamped) = %d, want 3", len(clamped))
	}
}

func TestHistoryRepo_ListRecentStudies(t *testing.T) {
	t.Parallel()

	db, _ := openTestDB(t)
	defer func() { _ = db.Close() }()

	repo := sqlite.NewHistoryRepo(db)
	t1 := time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC)
	t2 := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)

	if err := repo.RecordStudy(t.Context(), scaleapp.StudyRecord{
		ScaleID:          testHistoryScaleMinorPent,
		RootKey:          "A",
		TeachingSystemID: testHistorySystemPent5,
		LastStudiedAt:    t1,
	}); err != nil {
		t.Fatalf("RecordStudy 1: %v", err)
	}
	if err := repo.RecordStudy(t.Context(), scaleapp.StudyRecord{
		ScaleID:          testHistoryScaleMajor,
		RootKey:          "C",
		TeachingSystemID: "caged",
		LastStudiedAt:    t2,
	}); err != nil {
		t.Fatalf("RecordStudy 2: %v", err)
	}

	got, err := repo.ListRecentStudies(t.Context(), 5)
	if err != nil {
		t.Fatalf("ListRecentStudies: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len(got) = %d, want 2", len(got))
	}
	if got[0].ScaleID != testHistoryScaleMajor || got[1].ScaleID != testHistoryScaleMinorPent {
		t.Errorf("unexpected order: %+v", got)
	}
}
