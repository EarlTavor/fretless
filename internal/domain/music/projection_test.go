package music_test

import (
	"errors"
	"fretless/internal/domain"
	"fretless/internal/domain/music"
	"math"
	"testing"
)

func countActiveAndRootNotes(notes []music.ProjectedNote) (active, roots int) {
	for _, n := range notes {
		if n.State == music.NoteStateRoot || n.State == music.NoteStateScale {
			active++
		}
		if n.State == music.NoteStateRoot {
			roots++
		}
	}

	return active, roots
}

func TestProjectFretboard_PositionVsFullPreservesIdentity(t *testing.T) {
	t.Parallel()

	catalog := music.NewDefaultCatalog()
	tuning, _ := catalog.GetTuning("standard_6")
	inst, _ := catalog.InstantiateScale(testScaleMinorPentatonic, music.SpelledNote{Letter: music.LetterA})
	strategy, _ := catalog.GetStrategy(testStrategyPentatonic5)
	instrument := music.InstrumentConfig{Tuning: tuning, FretCount: 22}

	posProj, err := music.ProjectFretboard(music.ProjectionRequest{
		Instance:       inst,
		Instrument:     instrument,
		Strategy:       strategy,
		ViewMode:       music.ViewModePosition,
		LabelMode:      music.LabelModeNote,
		ActivePosition: 1,
	})
	if err != nil {
		t.Fatalf("position projection error: %v", err)
	}

	fullProj, err := music.ProjectFretboard(music.ProjectionRequest{
		Instance:       inst,
		Instrument:     instrument,
		Strategy:       strategy,
		ViewMode:       music.ViewModeFull,
		LabelMode:      music.LabelModeNote,
		ActivePosition: 1,
	})
	if err != nil {
		t.Fatalf("full projection error: %v", err)
	}

	if posProj.Scale.Definition.ID != fullProj.Scale.Definition.ID ||
		posProj.Scale.Root != fullProj.Scale.Root ||
		posProj.TeachingSystemID != fullProj.TeachingSystemID {
		t.Errorf("scale identity or teaching system changed across view toggle")
	}
	if fullProj.ViewportFocusRange != (music.FretRange{Min: 0, Max: 22}) {
		t.Errorf("full ViewportFocusRange = %+v, want {0 22}", fullProj.ViewportFocusRange)
	}
	if posProj.ViewportFocusRange != (music.FretRange{Min: 4, Max: 9}) {
		t.Errorf("position 1 ViewportFocusRange = %+v, want {4 9}", posProj.ViewportFocusRange)
	}

	activeCount, rootCount := countActiveAndRootNotes(posProj.Notes)
	if activeCount != 12 || rootCount != 3 {
		t.Errorf("position 1 counts = (%d active, %d roots), want (12, 3)", activeCount, rootCount)
	}
}

func TestProjectFretboard_FullModeWithoutStrategyAndErrors(t *testing.T) {
	t.Parallel()

	catalog := music.NewDefaultCatalog()
	dadgad, _ := catalog.GetTuning("dadgad")
	std, _ := catalog.GetTuning("standard_6")
	inst, _ := catalog.InstantiateScale(testScaleMinorPentatonic, music.SpelledNote{Letter: music.LetterA})
	strategy, _ := catalog.GetStrategy(testStrategyPentatonic5)

	t.Run("full mode without strategy works on dadgad", func(t *testing.T) {
		t.Parallel()

		proj, err := music.ProjectFretboard(music.ProjectionRequest{
			Instance:   inst,
			Instrument: music.InstrumentConfig{Tuning: dadgad, FretCount: 22},
			ViewMode:   music.ViewModeFull,
			LabelMode:  music.LabelModeDegree,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(proj.Positions) != 0 {
			t.Errorf("expected empty positions without strategy, got %d", len(proj.Positions))
		}
		if len(proj.Notes) == 0 {
			t.Errorf("expected projected notes")
		}
	})

	t.Run("position mode without strategy returns ErrInvalidInput", func(t *testing.T) {
		t.Parallel()

		_, err := music.ProjectFretboard(music.ProjectionRequest{
			Instance:   inst,
			Instrument: music.InstrumentConfig{Tuning: std, FretCount: 22},
			ViewMode:   music.ViewModePosition,
			LabelMode:  music.LabelModeNote,
		})
		if !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("error = %v, want ErrInvalidInput", err)
		}
	})

	t.Run("incompatible strategy returns ErrIncompatibleStrategy", func(t *testing.T) {
		t.Parallel()

		_, err := music.ProjectFretboard(music.ProjectionRequest{
			Instance:   inst,
			Instrument: music.InstrumentConfig{Tuning: dadgad, FretCount: 22},
			Strategy:   strategy,
			ViewMode:   music.ViewModeFull,
			LabelMode:  music.LabelModeNote,
		})
		if !errors.Is(err, domain.ErrIncompatibleStrategy) {
			t.Errorf("error = %v, want ErrIncompatibleStrategy", err)
		}
	})

	t.Run("out of range active position returns ErrInvalidInput", func(t *testing.T) {
		t.Parallel()

		_, err := music.ProjectFretboard(music.ProjectionRequest{
			Instance:       inst,
			Instrument:     music.InstrumentConfig{Tuning: std, FretCount: 22},
			Strategy:       strategy,
			ViewMode:       music.ViewModePosition,
			LabelMode:      music.LabelModeNote,
			ActivePosition: 99,
		})
		if !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("error = %v, want ErrInvalidInput", err)
		}
	})
}

func TestCatalog_ListTeachingSystems(t *testing.T) {
	t.Parallel()

	catalog := music.NewDefaultCatalog()

	majorSystems := catalog.ListTeachingSystems(testScaleMajorScale)
	if len(majorSystems) != 2 {
		t.Fatalf("major_scale teaching systems = %d, want 2 (caged, 3nps)", len(majorSystems))
	}

	pentSystems := catalog.ListTeachingSystems(testScaleMinorPentatonic)
	if len(pentSystems) != 2 {
		t.Fatalf("minor_pentatonic teaching systems = %d, want 2 (pentatonic_5pos, caged)", len(pentSystems))
	}

	bluesSystems := catalog.ListTeachingSystems(testScaleMinorBlues)
	if len(bluesSystems) != 1 || bluesSystems[0].ID != testStrategyPentatonic5 {
		t.Fatalf("minor_blues teaching systems = %v, want [%s]", bluesSystems, testStrategyPentatonic5)
	}
}

func TestProjectFretboard_ReferenceA4Hz(t *testing.T) {
	t.Parallel()

	catalog := music.NewDefaultCatalog()
	std, _ := catalog.GetTuning("standard_6")
	inst, _ := catalog.InstantiateScale(testScaleMinorPentatonic, music.SpelledNote{Letter: music.LetterA})
	instrument := music.InstrumentConfig{Tuning: std, FretCount: 22}

	findA4 := func(t *testing.T, notes []music.ProjectedNote) music.FrequencyHz {
		t.Helper()
		for _, n := range notes {
			if n.Pitch == 69 {
				return n.Frequency
			}
		}
		t.Fatal("A4 (MIDI 69) not found in projected notes")
		return 0
	}

	t.Run("zero defaults to 440 Hz", func(t *testing.T) {
		t.Parallel()

		proj, err := music.ProjectFretboard(music.ProjectionRequest{
			Instance:      inst,
			Instrument:    instrument,
			ViewMode:      music.ViewModeFull,
			LabelMode:     music.LabelModeNote,
			ReferenceA4Hz: 0,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got := float64(findA4(t, proj.Notes)); math.Abs(got-440.0) > 1e-6 {
			t.Errorf("A4 frequency = %.6f, want 440.0", got)
		}
	})

	t.Run("custom 432 Hz propagates to projected frequencies", func(t *testing.T) {
		t.Parallel()

		proj, err := music.ProjectFretboard(music.ProjectionRequest{
			Instance:      inst,
			Instrument:    instrument,
			ViewMode:      music.ViewModeFull,
			LabelMode:     music.LabelModeNote,
			ReferenceA4Hz: 432.0,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got := float64(findA4(t, proj.Notes)); math.Abs(got-432.0) > 1e-6 {
			t.Errorf("A4 frequency = %.6f, want 432.0", got)
		}
	})

	for _, tc := range []struct {
		name string
		ref  float64
	}{
		{name: "negative", ref: -440.0},
		{name: "NaN", ref: math.NaN()},
		{name: "Inf", ref: math.Inf(1)},
	} {
		t.Run("rejects "+tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := music.ProjectFretboard(music.ProjectionRequest{
				Instance:      inst,
				Instrument:    instrument,
				ViewMode:      music.ViewModeFull,
				LabelMode:     music.LabelModeNote,
				ReferenceA4Hz: tc.ref,
			})
			if !errors.Is(err, domain.ErrInvalidInput) {
				t.Errorf("error = %v, want ErrInvalidInput", err)
			}
		})
	}
}
