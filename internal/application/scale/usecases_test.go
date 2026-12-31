package scale_test

import (
	"context"
	"errors"
	"fretless/internal/domain"
	"fretless/internal/domain/music"
	"math"
	"testing"
	"time"

	scaleapp "fretless/internal/application/scale"
	domainsettings "fretless/internal/domain/settings"
)

const (
	testUseCaseScaleMinorPent = "minor_pentatonic"
	testUseCaseSystemPent5    = "pentatonic_5pos"
)

type stubSettingsReader struct {
	settings domainsettings.AppSettings
	err      error
}

func (s *stubSettingsReader) GetSettings(_ context.Context) (domainsettings.AppSettings, error) {
	if s.err != nil {
		return domainsettings.AppSettings{}, s.err
	}
	return s.settings, nil
}

type stubHistoryRepo struct {
	records []scaleapp.StudyRecord
	err     error
}

func (r *stubHistoryRepo) RecordStudy(_ context.Context, record scaleapp.StudyRecord) error {
	if r.err != nil {
		return r.err
	}
	r.records = append(r.records, record)
	return nil
}

func (r *stubHistoryRepo) ListRecent(_ context.Context, _ int) ([]scaleapp.StudyRecord, error) {
	return r.records, r.err
}

func newUseCases(cfg domainsettings.AppSettings) (*scaleapp.UseCases, *stubHistoryRepo) {
	repo := &stubHistoryRepo{}
	fixed := time.Date(2026, 12, 30, 15, 30, 0, 0, time.UTC)
	uc := scaleapp.NewUseCases(music.NewDefaultCatalog(), &stubSettingsReader{settings: cfg}, repo).
		WithClock(func() time.Time { return fixed })
	return uc, repo
}

func TestUseCases_ListCatalogAndTeachingSystems(t *testing.T) {
	t.Parallel()

	cfg := domainsettings.Default()
	cfg.Fretboard.TuningID = "dadgad"
	uc, _ := newUseCases(cfg)

	if len(uc.ListScales()) != 6 {
		t.Fatalf("len(ListScales()) = %d, want 6", len(uc.ListScales()))
	}
	if len(uc.ListRootKeys()) != 12 {
		t.Fatalf("len(ListRootKeys()) = %d, want 12", len(uc.ListRootKeys()))
	}

	avail, err := uc.ListTeachingSystems(t.Context(), "major_scale")
	if err != nil {
		t.Fatalf("ListTeachingSystems: %v", err)
	}
	if len(avail) != 2 {
		t.Fatalf("len(avail) = %d, want 2", len(avail))
	}
	compatByID := make(map[string]bool, len(avail))
	for _, a := range avail {
		compatByID[a.System.ID] = a.Compatible
	}
	if !compatByID["3nps"] || compatByID["caged"] {
		t.Errorf("unexpected dadgad major_scale compatibility: %+v", compatByID)
	}
}

func TestUseCases_ProjectFretboard_DefaultStrategyAndNoHistoryWrite(t *testing.T) {
	t.Parallel()

	cfg := domainsettings.Default()
	cfg.Audio.ReferenceA4Hz = 432.0
	uc, repo := newUseCases(cfg)

	out, err := uc.ProjectFretboard(t.Context(), scaleapp.ProjectionQuery{
		ScaleID:        testUseCaseScaleMinorPent,
		RootKey:        "A",
		ViewMode:       music.ViewModePosition,
		LabelMode:      music.LabelModeNote,
		ActivePosition: 1,
	})
	if err != nil {
		t.Fatalf("ProjectFretboard: %v", err)
	}

	if !out.PositionsAvailable || out.PositionsUnavailableReason != "" {
		t.Errorf("expected positions available, got available=%v reason=%q", out.PositionsAvailable, out.PositionsUnavailableReason)
	}
	if out.Projection.TeachingSystemID != testUseCaseSystemPent5 {
		t.Errorf("TeachingSystemID = %q, want pentatonic_5pos", out.Projection.TeachingSystemID)
	}
	if out.ReferenceA4Hz != 432.0 {
		t.Errorf("ReferenceA4Hz = %.2f, want 432.00", out.ReferenceA4Hz)
	}
	if len(repo.records) != 0 {
		t.Errorf("ProjectFretboard must not write study_history, got %d writes", len(repo.records))
	}

	var foundA4 bool
	for _, n := range out.Projection.Notes {
		if n.Pitch == 69 {
			foundA4 = true
			if math.Abs(float64(n.Frequency)-432.0) > 1e-6 {
				t.Errorf("A4 frequency = %.6f, want 432.0", n.Frequency)
			}
		}
	}
	if !foundA4 {
		t.Errorf("expected A4 note in projection")
	}
}

func TestUseCases_ProjectFretboard_IncompatibleTuningFallbackAndError(t *testing.T) {
	t.Parallel()

	cfg := domainsettings.Default()
	cfg.Fretboard.TuningID = "drop_d"
	uc, repo := newUseCases(cfg)

	t.Run("empty teaching system gracefully falls back to full view", func(t *testing.T) {
		t.Parallel()

		out, err := uc.ProjectFretboard(t.Context(), scaleapp.ProjectionQuery{
			ScaleID:        testUseCaseScaleMinorPent,
			RootKey:        "A",
			ViewMode:       music.ViewModePosition,
			LabelMode:      music.LabelModeNote,
			ActivePosition: 1,
		})
		if err != nil {
			t.Fatalf("ProjectFretboard fallback error: %v", err)
		}
		if out.PositionsAvailable {
			t.Errorf("expected PositionsAvailable = false")
		}
		if out.PositionsUnavailableReason == "" {
			t.Errorf("expected non-empty PositionsUnavailableReason")
		}
		if out.Projection.ViewMode != music.ViewModeFull {
			t.Errorf("ViewMode = %q, want %q", out.Projection.ViewMode, music.ViewModeFull)
		}
		if out.Projection.TeachingSystemID != "" {
			t.Errorf("TeachingSystemID = %q, want empty", out.Projection.TeachingSystemID)
		}
		if len(out.Projection.Positions) != 0 {
			t.Errorf("len(Positions) = %d, want 0", len(out.Projection.Positions))
		}
		if len(out.Projection.Notes) == 0 {
			t.Errorf("expected projected notes in fallback full view")
		}
		if len(repo.records) != 0 {
			t.Errorf("expected zero study_history writes on read")
		}
	})

	t.Run("explicit incompatible strategy returns ErrIncompatibleStrategy", func(t *testing.T) {
		t.Parallel()

		_, err := uc.ProjectFretboard(t.Context(), scaleapp.ProjectionQuery{
			ScaleID:          testUseCaseScaleMinorPent,
			RootKey:          "A",
			TeachingSystemID: testUseCaseSystemPent5,
			ViewMode:         music.ViewModeFull,
			LabelMode:        music.LabelModeNote,
		})
		if !errors.Is(err, domain.ErrIncompatibleStrategy) {
			t.Errorf("error = %v, want ErrIncompatibleStrategy", err)
		}
	})
}

func TestUseCases_RecordScaleStudy_Valid(t *testing.T) {
	t.Parallel()

	t.Run("records valid study tuple with canonical root and UTC timestamp", func(t *testing.T) {
		t.Parallel()

		uc, repo := newUseCases(domainsettings.Default())
		if err := uc.RecordScaleStudy(t.Context(), "major_scale", " Db ", "3nps"); err != nil {
			t.Fatalf("RecordScaleStudy: %v", err)
		}
		if len(repo.records) != 1 {
			t.Fatalf("len(records) = %d, want 1", len(repo.records))
		}
		got := repo.records[0]
		if got.ScaleID != "major_scale" || got.RootKey != "Db" || got.TeachingSystemID != "3nps" {
			t.Errorf("unexpected record: %+v", got)
		}
		wantTime := time.Date(2026, 12, 30, 15, 30, 0, 0, time.UTC)
		if !got.LastStudiedAt.Equal(wantTime) {
			t.Errorf("LastStudiedAt = %v, want %v", got.LastStudiedAt, wantTime)
		}
	})

	t.Run("allows empty teaching system when tuning has no compatible strategy", func(t *testing.T) {
		t.Parallel()

		cfg := domainsettings.Default()
		cfg.Fretboard.TuningID = "drop_d"
		uc, repo := newUseCases(cfg)

		if err := uc.RecordScaleStudy(t.Context(), testUseCaseScaleMinorPent, "A", ""); err != nil {
			t.Fatalf("RecordScaleStudy: %v", err)
		}
		if len(repo.records) != 1 || repo.records[0].TeachingSystemID != "" {
			t.Errorf("unexpected records: %+v", repo.records)
		}
	})
}

func TestUseCases_RecordScaleStudy_ValidationErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		tuningID string
		scaleID  string
		rootKey  string
		systemID string
		wantErr  error
	}{
		{name: "empty system when compatible exists", tuningID: "standard_6", scaleID: testUseCaseScaleMinorPent, rootKey: "A", systemID: "", wantErr: domain.ErrInvalidInput},
		{name: "incompatible system", tuningID: "drop_d", scaleID: testUseCaseScaleMinorPent, rootKey: "A", systemID: testUseCaseSystemPent5, wantErr: domain.ErrIncompatibleStrategy},
		{name: "unknown scale", tuningID: "standard_6", scaleID: "bad_scale", rootKey: "A", systemID: testUseCaseSystemPent5, wantErr: domain.ErrNotFound},
		{name: "invalid root key", tuningID: "standard_6", scaleID: testUseCaseScaleMinorPent, rootKey: "h#", systemID: testUseCaseSystemPent5, wantErr: domain.ErrInvalidInput},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cfg := domainsettings.Default()
			cfg.Fretboard.TuningID = tt.tuningID
			uc, _ := newUseCases(cfg)

			err := uc.RecordScaleStudy(t.Context(), tt.scaleID, tt.rootKey, tt.systemID)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
