package wails_test

import (
	"context"
	"errors"
	"fretless/internal/domain"
	"fretless/internal/domain/music"
	"slices"
	"strings"
	"testing"

	scaleapp "fretless/internal/application/scale"
	wailsdelivery "fretless/internal/delivery/wails"
	domainsettings "fretless/internal/domain/settings"
)

const (
	testWailsScaleMinorPent = "minor_pentatonic"
	testWailsSystemPent5    = "pentatonic_5pos"
)

type stubScaleSettingsReader struct {
	settings domainsettings.AppSettings
	err      error
}

func (s *stubScaleSettingsReader) GetSettings(_ context.Context) (domainsettings.AppSettings, error) {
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

func newTestScaleService(cfg domainsettings.AppSettings, histErr error) (*wailsdelivery.ScaleService, *stubHistoryRepo) {
	history := &stubHistoryRepo{err: histErr}
	uc := scaleapp.NewUseCases(music.NewDefaultCatalog(), &stubScaleSettingsReader{settings: cfg}, history)
	return wailsdelivery.NewScaleService(uc), history
}

func TestScaleService_ListScalesAndRootKeys(t *testing.T) {
	t.Parallel()

	svc, _ := newTestScaleService(domainsettings.Default(), nil)

	scales := svc.ListScales()
	if len(scales) != 6 {
		t.Fatalf("len(ListScales()) = %d, want 6", len(scales))
	}
	if scales[0].ID != testWailsScaleMinorPent || scales[0].Formula != "1 - b3 - 4 - 5 - b7" || scales[0].NoteCount != 5 {
		t.Errorf("unexpected first scale summary: %+v", scales[0])
	}

	roots := svc.ListRootKeys()
	if len(roots) != 12 {
		t.Fatalf("len(ListRootKeys()) = %d, want 12", len(roots))
	}
	if roots[0].Value != "C" || roots[1].Value != "Db" || roots[9].Value != "A" {
		t.Errorf("unexpected root keys: %+v", roots)
	}
}

func TestScaleService_ListTeachingSystemsAndProjection(t *testing.T) {
	t.Parallel()

	svc, history := newTestScaleService(domainsettings.Default(), nil)

	systems, err := svc.ListTeachingSystems("major_scale")
	if err != nil {
		t.Fatalf("ListTeachingSystems: %v", err)
	}
	if len(systems) != 2 {
		t.Fatalf("len(systems) = %d, want 2", len(systems))
	}

	proj, err := svc.GetFretboardProjection(wailsdelivery.FretboardProjectionRequestDTO{
		ScaleID:        testWailsScaleMinorPent,
		RootKey:        "A",
		ViewMode:       "position",
		LabelMode:      "note",
		ActivePosition: 1,
	})
	if err != nil {
		t.Fatalf("GetFretboardProjection: %v", err)
	}
	if proj.TeachingSystemID != testWailsSystemPent5 || !proj.PositionsAvailable {
		t.Errorf("unexpected teaching system state: %+v", proj)
	}

	labels := make([]string, len(proj.Strings))
	for i, s := range proj.Strings {
		labels[i] = s.Label
	}
	wantLabels := []string{"e", "B", "G", "D", "A", "E"}
	if !slices.Equal(labels, wantLabels) {
		t.Errorf("Strings order = %v, want high-to-low %v", labels, wantLabels)
	}
	if len(proj.Positions) != 5 || len(proj.Notes) == 0 {
		t.Errorf("expected 5 positions and non-empty notes")
	}
	if len(history.records) != 0 {
		t.Errorf("GetFretboardProjection must not call RecordStudy, got %d", len(history.records))
	}
}

func TestScaleService_DropDFallback(t *testing.T) {
	t.Parallel()

	cfg := domainsettings.Default()
	cfg.Fretboard.TuningID = "drop_d"
	svc, _ := newTestScaleService(cfg, nil)

	fallback, err := svc.GetFretboardProjection(wailsdelivery.FretboardProjectionRequestDTO{
		ScaleID:   testWailsScaleMinorPent,
		RootKey:   "A",
		ViewMode:  "position",
		LabelMode: "note",
	})
	if err != nil {
		t.Fatalf("fallback projection error: %v", err)
	}
	if fallback.ViewMode != "full" || fallback.PositionsAvailable || fallback.Positions == nil || len(fallback.Positions) != 0 {
		t.Errorf("unexpected fallback DTO: mode=%q available=%v positions=%v", fallback.ViewMode, fallback.PositionsAvailable, fallback.Positions)
	}
	if fallback.PositionsUnavailableReason == "" {
		t.Errorf("expected non-empty PositionsUnavailableReason")
	}

	_, err = svc.GetFretboardProjection(wailsdelivery.FretboardProjectionRequestDTO{
		ScaleID:          testWailsScaleMinorPent,
		RootKey:          "A",
		TeachingSystemID: "pentatonic_5pos",
		ViewMode:         "full",
		LabelMode:        "note",
	})
	if err == nil || !strings.Contains(err.Error(), "incompatible") {
		t.Errorf("expected sanitized incompatible error, got %v", err)
	}
}

func TestScaleService_RecordScaleStudy_ErrorSanitization(t *testing.T) {
	t.Parallel()

	rawErr := errors.New(`sqlite error: INSERT INTO study_history at C:\secret\fretless.db`)
	svcErr, _ := newTestScaleService(domainsettings.Default(), rawErr)
	err := svcErr.RecordScaleStudy(wailsdelivery.RecordScaleStudyRequestDTO{
		ScaleID:          testWailsScaleMinorPent,
		RootKey:          "A",
		TeachingSystemID: "pentatonic_5pos",
	})
	if err == nil {
		t.Fatalf("expected sanitized error")
	}
	if strings.Contains(err.Error(), "sqlite") || strings.Contains(err.Error(), "study_history") || strings.Contains(err.Error(), "fretless.db") {
		t.Errorf("raw SQL error leaked: %q", err.Error())
	}
	if errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("unexpected ErrInvalidInput wrapping")
	}
}
