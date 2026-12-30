package settings_test

import (
	"context"
	"errors"
	"fretless/internal/domain"
	"fretless/internal/domain/music"
	"testing"

	settingsapp "fretless/internal/application/settings"
	domainsettings "fretless/internal/domain/settings"
)

type fakeRepo struct {
	stored  domainsettings.AppSettings
	getErr  error
	saveErr error
	saves   int
}

func (f *fakeRepo) Get(_ context.Context) (domainsettings.AppSettings, error) {
	if f.getErr != nil {
		return domainsettings.AppSettings{}, f.getErr
	}

	return f.stored, nil
}

func (f *fakeRepo) Save(_ context.Context, next domainsettings.AppSettings) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	f.stored = next
	f.saves++

	return nil
}

type fakeEmitter struct {
	emitted []domainsettings.AppSettings
}

func (e *fakeEmitter) EmitSettingsUpdated(next domainsettings.AppSettings) {
	e.emitted = append(e.emitted, next)
}

func TestUseCases_GetSettings(t *testing.T) {
	t.Parallel()

	catalog := music.NewDefaultCatalog()

	t.Run("returns default when repository returns ErrNotFound", func(t *testing.T) {
		t.Parallel()

		repo := &fakeRepo{getErr: domain.ErrNotFound}
		uc := settingsapp.NewUseCases(repo, catalog, &fakeEmitter{})

		got, err := uc.GetSettings(t.Context())
		if err != nil {
			t.Fatalf("GetSettings() unexpected error: %v", err)
		}
		if got != domainsettings.Default() {
			t.Errorf("GetSettings() = %+v, want default", got)
		}
	})

	t.Run("propagates non-ErrNotFound error", func(t *testing.T) {
		t.Parallel()

		boom := errors.New("disk failure")
		repo := &fakeRepo{getErr: boom}
		uc := settingsapp.NewUseCases(repo, catalog, &fakeEmitter{})

		if _, err := uc.GetSettings(t.Context()); !errors.Is(err, boom) {
			t.Errorf("GetSettings() error = %v, want %v", err, boom)
		}
	})
}

func TestUseCases_UpdateSettings(t *testing.T) {
	t.Parallel()

	catalog := music.NewDefaultCatalog()

	t.Run("valid update persists and emits once", func(t *testing.T) {
		t.Parallel()

		repo := &fakeRepo{stored: domainsettings.Default()}
		emitter := &fakeEmitter{}
		uc := settingsapp.NewUseCases(repo, catalog, emitter)

		next := domainsettings.Default()
		next.Fretboard.TuningID = "drop_d"
		next.Fretboard.FretCount = 24
		next.Appearance.UIScale = 1.25

		got, err := uc.UpdateSettings(t.Context(), next)
		if err != nil {
			t.Fatalf("UpdateSettings() unexpected error: %v", err)
		}
		if got != next || repo.stored != next {
			t.Errorf("UpdateSettings() did not persist expected settings")
		}
		if repo.saves != 1 {
			t.Errorf("saves = %d, want 1", repo.saves)
		}
		if len(emitter.emitted) != 1 || emitter.emitted[0] != next {
			t.Errorf("emitted = %+v, want [%+v]", emitter.emitted, next)
		}
	})

	t.Run("invalid update neither saves nor emits", func(t *testing.T) {
		t.Parallel()

		repo := &fakeRepo{stored: domainsettings.Default()}
		emitter := &fakeEmitter{}
		uc := settingsapp.NewUseCases(repo, catalog, emitter)

		bad := domainsettings.Default()
		bad.Fretboard.TuningID = "unknown_tuning"

		if _, err := uc.UpdateSettings(t.Context(), bad); !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("error = %v, want ErrInvalidInput", err)
		}
		if repo.saves != 0 {
			t.Errorf("saves = %d, want 0", repo.saves)
		}
		if len(emitter.emitted) != 0 {
			t.Errorf("emitted = %d, want 0", len(emitter.emitted))
		}
	})

	t.Run("save failure does not emit", func(t *testing.T) {
		t.Parallel()

		boom := errors.New("write failed")
		repo := &fakeRepo{saveErr: boom}
		emitter := &fakeEmitter{}
		uc := settingsapp.NewUseCases(repo, catalog, emitter)

		if _, err := uc.UpdateSettings(t.Context(), domainsettings.Default()); !errors.Is(err, boom) {
			t.Fatalf("error = %v, want %v", err, boom)
		}
		if len(emitter.emitted) != 0 {
			t.Errorf("emitted = %d, want 0", len(emitter.emitted))
		}
	})
}

func TestUseCases_ResetSettingsAndListTunings(t *testing.T) {
	t.Parallel()

	catalog := music.NewDefaultCatalog()
	modified := domainsettings.Default()
	modified.Fretboard.FretCount = 24
	modified.Appearance.UIScale = 1.25

	repo := &fakeRepo{stored: modified}
	emitter := &fakeEmitter{}
	uc := settingsapp.NewUseCases(repo, catalog, emitter)

	got, err := uc.ResetSettings(t.Context())
	if err != nil {
		t.Fatalf("ResetSettings() unexpected error: %v", err)
	}
	if got != domainsettings.Default() || repo.stored != domainsettings.Default() {
		t.Errorf("ResetSettings() did not reset to defaults")
	}
	if len(emitter.emitted) != 1 || emitter.emitted[0] != domainsettings.Default() {
		t.Errorf("emitted = %+v, want [default]", emitter.emitted)
	}

	tunings := uc.ListTunings()
	if len(tunings) != 4 {
		t.Errorf("len(ListTunings()) = %d, want 4", len(tunings))
	}
}
