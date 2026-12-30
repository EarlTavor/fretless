package wails_test

import (
	"context"
	"errors"
	"fretless/internal/domain"
	"fretless/internal/domain/music"
	"slices"
	"strings"
	"testing"

	settingsapp "fretless/internal/application/settings"
	wailsdelivery "fretless/internal/delivery/wails"
	domainsettings "fretless/internal/domain/settings"
)

type stubRepo struct {
	stored  domainsettings.AppSettings
	getErr  error
	saveErr error
}

func (s *stubRepo) Get(_ context.Context) (domainsettings.AppSettings, error) {
	if s.getErr != nil {
		return domainsettings.AppSettings{}, s.getErr
	}
	return s.stored, nil
}

func (s *stubRepo) Save(_ context.Context, next domainsettings.AppSettings) error {
	if s.saveErr != nil {
		return s.saveErr
	}
	s.stored = next
	return nil
}

type stubCloser struct {
	closed bool
	err    error
}

func (c *stubCloser) Close() error {
	c.closed = true
	return c.err
}

type stubEmitter struct {
	emitted []domainsettings.AppSettings
}

func (e *stubEmitter) EmitSettingsUpdated(next domainsettings.AppSettings) {
	e.emitted = append(e.emitted, next)
}

func newTestSettingsService(repo settingsapp.Repository, emitter settingsapp.EventEmitter, closer *stubCloser) *wailsdelivery.SettingsService {
	catalog := music.NewDefaultCatalog()
	uc := settingsapp.NewUseCases(repo, catalog, emitter)
	return wailsdelivery.NewSettingsService(uc, closer)
}

func TestSettingsService_GetUpdateResetAndShutdown(t *testing.T) {
	t.Parallel()

	repo := &stubRepo{stored: domainsettings.Default()}
	emitter := &stubEmitter{}
	closer := &stubCloser{}
	svc := newTestSettingsService(repo, emitter, closer)

	got, err := svc.GetSettings()
	if err != nil {
		t.Fatalf("GetSettings: %v", err)
	}
	if got.Fretboard.FretCount != 22 || got.Fretboard.TuningID != "standard_6" {
		t.Errorf("unexpected default DTO: %+v", got)
	}

	next := got
	next.Fretboard.FretCount = 24
	next.Fretboard.TuningID = "drop_d"
	next.Audio.DetectionThreshold = -40.0
	next.Audio.ReferenceA4Hz = 442.0
	next.Audio.ChannelMode = "left"
	next.Practice.StrictSpelling = true
	next.Practice.DefaultQuestionCount = 20
	next.Appearance.UIScale = 1.1

	updated, err := svc.UpdateSettings(next)
	if err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if updated != next {
		t.Errorf("updated = %+v, want %+v", updated, next)
	}
	if len(emitter.emitted) != 1 {
		t.Errorf("emitted = %d, want 1", len(emitter.emitted))
	}

	reset, err := svc.ResetSettings()
	if err != nil {
		t.Fatalf("ResetSettings: %v", err)
	}
	if reset.Fretboard.FretCount != 22 || reset.Appearance.UIScale != 1.0 {
		t.Errorf("ResetSettings did not restore defaults: %+v", reset)
	}
	if len(emitter.emitted) != 2 {
		t.Errorf("emitted = %d, want 2", len(emitter.emitted))
	}

	if err := svc.ServiceShutdown(); err != nil {
		t.Fatalf("ServiceShutdown: %v", err)
	}
	if !closer.closed {
		t.Errorf("expected closer.Close() to be called on ServiceShutdown")
	}
}

func TestSettingsService_ListTunings(t *testing.T) {
	t.Parallel()

	svc := newTestSettingsService(&stubRepo{stored: domainsettings.Default()}, &stubEmitter{}, &stubCloser{})
	tunings := svc.ListTunings()

	if len(tunings) != 4 {
		t.Fatalf("len(ListTunings()) = %d, want 4", len(tunings))
	}
	std := tunings[0]
	if std.ID != "standard_6" || std.StringCount != 6 {
		t.Errorf("unexpected first tuning: %+v", std)
	}
	if want := []string{"E", "A", "D", "G", "B", "e"}; !slices.Equal(std.Labels, want) {
		t.Errorf("standard_6 labels = %v, want %v", std.Labels, want)
	}
}

func TestSettingsService_ErrorSanitization(t *testing.T) {
	t.Parallel()

	t.Run("validation error returns clean message", func(t *testing.T) {
		t.Parallel()

		repo := &stubRepo{stored: domainsettings.Default()}
		svc := newTestSettingsService(repo, &stubEmitter{}, &stubCloser{})

		got, _ := svc.GetSettings()
		got.Appearance.UIScale = 1.15
		_, err := svc.UpdateSettings(got)
		if err == nil {
			t.Fatalf("expected error for invalid uiScale")
		}
		if !strings.Contains(err.Error(), "uiScale") {
			t.Errorf("expected field error message, got %q", err.Error())
		}
	})

	t.Run("internal SQL error is sanitized", func(t *testing.T) {
		t.Parallel()

		rawErr := errors.New(`sqlite error: SELECT * FROM app_settings at C:\Users\secret\fretless.db`)
		svc := newTestSettingsService(&stubRepo{getErr: rawErr}, &stubEmitter{}, &stubCloser{})

		_, err := svc.GetSettings()
		if err == nil {
			t.Fatalf("expected sanitized error")
		}
		if strings.Contains(err.Error(), "SELECT") || strings.Contains(err.Error(), "sqlite") || strings.Contains(err.Error(), "fretless.db") {
			t.Errorf("raw internal error leaked to IPC: %q", err.Error())
		}
		if errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("unexpected ErrInvalidInput wrapping")
		}
	})
}
