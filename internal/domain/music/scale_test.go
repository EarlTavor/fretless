package music_test

import (
	"errors"
	"fretless/internal/domain"
	"fretless/internal/domain/music"
	"slices"
	"testing"
)

const (
	testScaleMinorPentatonic = "minor_pentatonic"
	testScaleMajorScale      = "major_scale"
	testScaleMinorBlues      = "minor_blues"
	testScaleMajorBlues      = "major_blues"
	testStrategyPentatonic5  = "pentatonic_5pos"
	testStrategyCAGED        = "caged"
	testStrategy3NPS         = "3nps"
	testTuningStandard6      = "standard_6"
	testTuningDropD          = "drop_d"
	testTuningDADGAD         = "dadgad"
)

func assertScaleInstance(t *testing.T, catalog *music.Catalog, scaleID string, root music.SpelledNote, wantCount int) {
	t.Helper()

	inst, err := catalog.InstantiateScale(scaleID, root)
	if err != nil {
		t.Fatalf("InstantiateScale(%q, %s) error: %v", scaleID, root, err)
	}
	if len(inst.Notes) != wantCount {
		t.Fatalf("len(Notes) = %d, want %d", len(inst.Notes), wantCount)
	}
	if inst.Notes[0].Degree.Interval.Semitones != 0 || !inst.Notes[0].Degree.IsRoot {
		t.Errorf("first note must be root with Semitones=0, got %+v", inst.Notes[0].Degree)
	}

	seenPC := make(map[music.PitchClass]bool, len(inst.Notes))
	for _, n := range inst.Notes {
		if seenPC[n.PitchClass] {
			t.Errorf("duplicate pitch class %d in %s %s", n.PitchClass, root, scaleID)
		}
		seenPC[n.PitchClass] = true
		if !inst.ContainsPitchClass(n.PitchClass) {
			t.Errorf("ContainsPitchClass(%d) = false, want true", n.PitchClass)
		}
		deg, found := inst.DegreeOf(n.PitchClass)
		if !found || deg == nil || deg.Label != n.Degree.Label {
			t.Errorf("DegreeOf(%d) = (%v, %v), want %q", n.PitchClass, deg, found, n.Degree.Label)
		}
	}
}

func TestScaleCatalog_AllSixScalesAcrossTwelveKeys(t *testing.T) {
	t.Parallel()

	catalog := music.NewDefaultCatalog()
	scales := catalog.ListScales()
	keys := music.CanonicalRootKeys()

	wantCounts := map[string]int{
		testScaleMinorPentatonic: 5,
		"major_pentatonic":       5,
		testScaleMajorScale:      7,
		"natural_minor":          7,
		testScaleMinorBlues:      6,
		testScaleMajorBlues:      6,
	}

	if len(scales) != len(wantCounts) {
		t.Fatalf("len(ListScales()) = %d, want %d", len(scales), len(wantCounts))
	}

	for _, def := range scales {
		wantCount, ok := wantCounts[def.ID]
		if !ok {
			t.Fatalf("unexpected scale ID %q", def.ID)
		}
		if len(def.Degrees) != wantCount {
			t.Errorf("scale %q degree count = %d, want %d", def.ID, len(def.Degrees), wantCount)
		}

		for _, root := range keys {
			t.Run(def.ID+"_"+root.String(), func(t *testing.T) {
				t.Parallel()
				assertScaleInstance(t, catalog, def.ID, root, wantCount)
			})
		}
	}
}

func TestInstantiateScale_ExactDiatonicSpelling(t *testing.T) {
	t.Parallel()

	catalog := music.NewDefaultCatalog()

	tests := []struct {
		name      string
		scaleID   string
		root      music.SpelledNote
		wantNotes []string
		wantDegs  []string
	}{
		{
			name:      "C Major",
			scaleID:   testScaleMajorScale,
			root:      music.SpelledNote{Letter: music.LetterC},
			wantNotes: []string{"C", "D", "E", "F", "G", "A", "B"},
			wantDegs:  []string{"1", "2", "3", "4", "5", "6", "7"},
		},
		{
			name:      "F Major uses Bb",
			scaleID:   testScaleMajorScale,
			root:      music.SpelledNote{Letter: music.LetterF},
			wantNotes: []string{"F", "G", "A", "Bb", "C", "D", "E"},
			wantDegs:  []string{"1", "2", "3", "4", "5", "6", "7"},
		},
		{
			name:      "Db Major",
			scaleID:   testScaleMajorScale,
			root:      music.SpelledNote{Letter: music.LetterD, Accidental: -1},
			wantNotes: []string{"Db", "Eb", "F", "Gb", "Ab", "Bb", "C"},
			wantDegs:  []string{"1", "2", "3", "4", "5", "6", "7"},
		},
		{
			name:      "A Natural Minor",
			scaleID:   "natural_minor",
			root:      music.SpelledNote{Letter: music.LetterA},
			wantNotes: []string{"A", "B", "C", "D", "E", "F", "G"},
			wantDegs:  []string{"1", "2", "b3", "4", "5", "b6", "b7"},
		},
		{
			name:      "A Minor Pentatonic",
			scaleID:   testScaleMinorPentatonic,
			root:      music.SpelledNote{Letter: music.LetterA},
			wantNotes: []string{"A", "C", "D", "E", "G"},
			wantDegs:  []string{"1", "b3", "4", "5", "b7"},
		},
		{
			name:      "C Major Pentatonic",
			scaleID:   "major_pentatonic",
			root:      music.SpelledNote{Letter: music.LetterC},
			wantNotes: []string{"C", "D", "E", "G", "A"},
			wantDegs:  []string{"1", "2", "3", "5", "6"},
		},
		{
			name:      "A Minor Blues uses b5 blue note",
			scaleID:   testScaleMinorBlues,
			root:      music.SpelledNote{Letter: music.LetterA},
			wantNotes: []string{"A", "C", "D", "Eb", "E", "G"},
			wantDegs:  []string{"1", "b3", "4", "b5", "5", "b7"},
		},
		{
			name:      "C Major Blues uses b3 blue note",
			scaleID:   "major_blues",
			root:      music.SpelledNote{Letter: music.LetterC},
			wantNotes: []string{"C", "D", "Eb", "E", "G", "A"},
			wantDegs:  []string{"1", "2", "b3", "3", "5", "6"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			inst, err := catalog.InstantiateScale(tt.scaleID, tt.root)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			gotNotes := make([]string, len(inst.Notes))
			gotDegs := make([]string, len(inst.Notes))
			for i, n := range inst.Notes {
				gotNotes[i] = n.Spelled.String()
				gotDegs[i] = n.Degree.Label
			}

			if !slices.Equal(gotNotes, tt.wantNotes) {
				t.Errorf("notes = %v, want %v", gotNotes, tt.wantNotes)
			}
			if !slices.Equal(gotDegs, tt.wantDegs) {
				t.Errorf("degrees = %v, want %v", gotDegs, tt.wantDegs)
			}
		})
	}

	t.Run("unknown scale returns ErrNotFound", func(t *testing.T) {
		t.Parallel()

		if _, err := catalog.InstantiateScale("unknown", music.SpelledNote{Letter: music.LetterC}); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("error = %v, want ErrNotFound", err)
		}
	})
}

func assertIndependentKeySpellings(t *testing.T, catalog *music.Catalog) {
	t.Helper()

	tests := []struct {
		name      string
		scaleID   string
		root      string
		wantNotes []string
		wantDegs  []string
	}{
		{
			name:      "F# Major",
			scaleID:   testScaleMajorScale,
			root:      "F#",
			wantNotes: []string{"F#", "G#", "A#", "B", "C#", "D#", "E#"},
			wantDegs:  []string{"1", "2", "3", "4", "5", "6", "7"},
		},
		{
			name:      "Eb Natural Minor",
			scaleID:   "natural_minor",
			root:      "Eb",
			wantNotes: []string{"Eb", "F", "Gb", "Ab", "Bb", "Cb", "Db"},
			wantDegs:  []string{"1", "2", "b3", "4", "5", "b6", "b7"},
		},
		{
			name:      "E Major Pentatonic",
			scaleID:   "major_pentatonic",
			root:      "E",
			wantNotes: []string{"E", "F#", "G#", "B", "C#"},
			wantDegs:  []string{"1", "2", "3", "5", "6"},
		},
		{
			name:      "F Minor Blues",
			scaleID:   testScaleMinorBlues,
			root:      "F",
			wantNotes: []string{"F", "Ab", "Bb", "Cb", "C", "Eb"},
			wantDegs:  []string{"1", "b3", "4", "b5", "5", "b7"},
		},
		{
			name:      "Eb Minor Blues",
			scaleID:   testScaleMinorBlues,
			root:      "Eb",
			wantNotes: []string{"Eb", "Gb", "Ab", "Bbb", "Bb", "Db"},
			wantDegs:  []string{"1", "b3", "4", "b5", "5", "b7"},
		},
		{
			name:      "Bb Major Blues",
			scaleID:   testScaleMajorBlues,
			root:      "Bb",
			wantNotes: []string{"Bb", "C", "Db", "D", "F", "G"},
			wantDegs:  []string{"1", "2", "b3", "3", "5", "6"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			root, err := music.ParseSpelledNote(tt.root)
			if err != nil {
				t.Fatalf("ParseSpelledNote(%q): %v", tt.root, err)
			}
			inst, err := catalog.InstantiateScale(tt.scaleID, root)
			if err != nil {
				t.Fatalf("InstantiateScale(%q, %q): %v", tt.scaleID, tt.root, err)
			}

			gotNotes := make([]string, len(inst.Notes))
			gotDegs := make([]string, len(inst.Notes))
			for i, n := range inst.Notes {
				gotNotes[i] = n.Spelled.String()
				gotDegs[i] = n.Degree.Label
			}
			if !slices.Equal(gotNotes, tt.wantNotes) {
				t.Errorf("notes = %v, want %v", gotNotes, tt.wantNotes)
			}
			if !slices.Equal(gotDegs, tt.wantDegs) {
				t.Errorf("degrees = %v, want %v", gotDegs, tt.wantDegs)
			}
		})
	}
}

func assertCMajorFretSanityChecks(t *testing.T, catalog *music.Catalog) {
	t.Helper()

	tuning, err := catalog.GetTuning(testTuningStandard6)
	if err != nil {
		t.Fatalf("GetTuning: %v", err)
	}
	inst, err := catalog.InstantiateScale(testScaleMajorScale, music.SpelledNote{Letter: music.LetterC})
	if err != nil {
		t.Fatalf("InstantiateScale: %v", err)
	}
	proj, err := music.ProjectFretboard(music.ProjectionRequest{
		Instance:   inst,
		Instrument: music.InstrumentConfig{Tuning: tuning, FretCount: music.DefaultFretCount},
		ViewMode:   music.ViewModeFull,
		LabelMode:  music.LabelModeNote,
	})
	if err != nil {
		t.Fatalf("ProjectFretboard: %v", err)
	}

	byLoc := make(map[music.FretLocation]music.ProjectedNote, len(proj.Notes))
	for _, n := range proj.Notes {
		byLoc[n.Location] = n
	}

	checks := []struct {
		loc        music.FretLocation
		wantMIDI   music.MIDINote
		wantNote   string
		wantOctave int
		wantDegree string
	}{
		{loc: music.FretLocation{StringNumber: 6, Fret: 8}, wantMIDI: 48, wantNote: "C", wantOctave: 3, wantDegree: "1"},
		{loc: music.FretLocation{StringNumber: 6, Fret: 10}, wantMIDI: 50, wantNote: "D", wantOctave: 3, wantDegree: "2"},
		{loc: music.FretLocation{StringNumber: 6, Fret: 12}, wantMIDI: 52, wantNote: "E", wantOctave: 3, wantDegree: "3"},
		{loc: music.FretLocation{StringNumber: 5, Fret: 3}, wantMIDI: 48, wantNote: "C", wantOctave: 3, wantDegree: "1"},
		{loc: music.FretLocation{StringNumber: 5, Fret: 5}, wantMIDI: 50, wantNote: "D", wantOctave: 3, wantDegree: "2"},
		{loc: music.FretLocation{StringNumber: 5, Fret: 7}, wantMIDI: 52, wantNote: "E", wantOctave: 3, wantDegree: "3"},
		{loc: music.FretLocation{StringNumber: 4, Fret: 5}, wantMIDI: 55, wantNote: "G", wantOctave: 3, wantDegree: "5"},
		{loc: music.FretLocation{StringNumber: 3, Fret: 5}, wantMIDI: 60, wantNote: "C", wantOctave: 4, wantDegree: "1"},
		{loc: music.FretLocation{StringNumber: 2, Fret: 1}, wantMIDI: 60, wantNote: "C", wantOctave: 4, wantDegree: "1"},
		{loc: music.FretLocation{StringNumber: 1, Fret: 8}, wantMIDI: 72, wantNote: "C", wantOctave: 5, wantDegree: "1"},
	}

	for _, c := range checks {
		got, ok := byLoc[c.loc]
		if !ok {
			t.Errorf("missing projected note at %+v", c.loc)
			continue
		}
		if got.Pitch != c.wantMIDI || got.Spelled.String() != c.wantNote || got.Octave != c.wantOctave || got.Degree == nil || got.Degree.Label != c.wantDegree {
			t.Errorf("at %+v got (midi=%d, note=%s%d, deg=%v), want (midi=%d, note=%s%d, deg=%s)",
				c.loc, got.Pitch, got.Spelled.String(), got.Octave, got.Degree,
				c.wantMIDI, c.wantNote, c.wantOctave, c.wantDegree)
		}
	}
}

func TestScaleCatalog_IndependentAllSixScalesKeySpotChecksAndSanity(t *testing.T) {
	t.Parallel()

	catalog := music.NewDefaultCatalog()

	t.Run("tricky enharmonic key spellings across all six scales", func(t *testing.T) {
		t.Parallel()
		assertIndependentKeySpellings(t, catalog)
	})

	t.Run("C Major standard tuning fret sanity checks", func(t *testing.T) {
		t.Parallel()
		assertCMajorFretSanityChecks(t, catalog)
	})
}
