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
	testScaleMajorPentatonic = "major_pentatonic"
	testScaleMajorScale      = "major_scale"
	testScaleNaturalMinor    = "natural_minor"
	testScaleMinorBlues      = "minor_blues"
	testScaleMajorBlues      = "major_blues"
	testStrategyPentatonic5  = "pentatonic_5pos"
	testStrategyCAGED        = "caged"
	testStrategy3NPS         = "3nps"
	testTuningStandard6      = "standard_6"
	testTuningDropD          = "drop_d"
	testTuningDADGAD         = "dadgad"
	testNoteBbb              = "Bbb"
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
		testScaleMajorPentatonic: 5,
		testScaleMajorScale:      7,
		testScaleNaturalMinor:    7,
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
			scaleID:   testScaleNaturalMinor,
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
			scaleID:   testScaleMajorPentatonic,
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
			scaleID:   testScaleMajorBlues,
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
			scaleID:   testScaleNaturalMinor,
			root:      "Eb",
			wantNotes: []string{"Eb", "F", "Gb", "Ab", "Bb", "Cb", "Db"},
			wantDegs:  []string{"1", "2", "b3", "4", "5", "b6", "b7"},
		},
		{
			name:      "E Major Pentatonic",
			scaleID:   testScaleMajorPentatonic,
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
			wantNotes: []string{"Eb", "Gb", "Ab", testNoteBbb, "Bb", "Db"},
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

func TestScaleCatalog_IndependentAll72ScaleSpellings(t *testing.T) {
	t.Parallel()

	catalog := music.NewDefaultCatalog()

	wantDegreesByScale := map[string][]string{
		testScaleMinorPentatonic: {"1", "b3", "4", "5", "b7"},
		testScaleMajorPentatonic: {"1", "2", "3", "5", "6"},
		testScaleMajorScale:      {"1", "2", "3", "4", "5", "6", "7"},
		testScaleNaturalMinor:    {"1", "2", "b3", "4", "5", "b6", "b7"},
		testScaleMinorBlues:      {"1", "b3", "4", "b5", "5", "b7"},
		testScaleMajorBlues:      {"1", "2", "b3", "3", "5", "6"},
	}

	// Hardcoded independent music-theory reference for all 6 scales x 12 canonical keys.
	reference := []struct {
		scaleID string
		root    string
		notes   []string
	}{
		// Minor Pentatonic
		{testScaleMinorPentatonic, "C", []string{"C", "Eb", "F", "G", "Bb"}},
		{testScaleMinorPentatonic, "Db", []string{"Db", "Fb", "Gb", "Ab", "Cb"}},
		{testScaleMinorPentatonic, "D", []string{"D", "F", "G", "A", "C"}},
		{testScaleMinorPentatonic, "Eb", []string{"Eb", "Gb", "Ab", "Bb", "Db"}},
		{testScaleMinorPentatonic, "E", []string{"E", "G", "A", "B", "D"}},
		{testScaleMinorPentatonic, "F", []string{"F", "Ab", "Bb", "C", "Eb"}},
		{testScaleMinorPentatonic, "F#", []string{"F#", "A", "B", "C#", "E"}},
		{testScaleMinorPentatonic, "G", []string{"G", "Bb", "C", "D", "F"}},
		{testScaleMinorPentatonic, "Ab", []string{"Ab", "Cb", "Db", "Eb", "Gb"}},
		{testScaleMinorPentatonic, "A", []string{"A", "C", "D", "E", "G"}},
		{testScaleMinorPentatonic, "Bb", []string{"Bb", "Db", "Eb", "F", "Ab"}},
		{testScaleMinorPentatonic, "B", []string{"B", "D", "E", "F#", "A"}},

		// Major Pentatonic
		{testScaleMajorPentatonic, "C", []string{"C", "D", "E", "G", "A"}},
		{testScaleMajorPentatonic, "Db", []string{"Db", "Eb", "F", "Ab", "Bb"}},
		{testScaleMajorPentatonic, "D", []string{"D", "E", "F#", "A", "B"}},
		{testScaleMajorPentatonic, "Eb", []string{"Eb", "F", "G", "Bb", "C"}},
		{testScaleMajorPentatonic, "E", []string{"E", "F#", "G#", "B", "C#"}},
		{testScaleMajorPentatonic, "F", []string{"F", "G", "A", "C", "D"}},
		{testScaleMajorPentatonic, "F#", []string{"F#", "G#", "A#", "C#", "D#"}},
		{testScaleMajorPentatonic, "G", []string{"G", "A", "B", "D", "E"}},
		{testScaleMajorPentatonic, "Ab", []string{"Ab", "Bb", "C", "Eb", "F"}},
		{testScaleMajorPentatonic, "A", []string{"A", "B", "C#", "E", "F#"}},
		{testScaleMajorPentatonic, "Bb", []string{"Bb", "C", "D", "F", "G"}},
		{testScaleMajorPentatonic, "B", []string{"B", "C#", "D#", "F#", "G#"}},

		// Major Scale
		{testScaleMajorScale, "C", []string{"C", "D", "E", "F", "G", "A", "B"}},
		{testScaleMajorScale, "Db", []string{"Db", "Eb", "F", "Gb", "Ab", "Bb", "C"}},
		{testScaleMajorScale, "D", []string{"D", "E", "F#", "G", "A", "B", "C#"}},
		{testScaleMajorScale, "Eb", []string{"Eb", "F", "G", "Ab", "Bb", "C", "D"}},
		{testScaleMajorScale, "E", []string{"E", "F#", "G#", "A", "B", "C#", "D#"}},
		{testScaleMajorScale, "F", []string{"F", "G", "A", "Bb", "C", "D", "E"}},
		{testScaleMajorScale, "F#", []string{"F#", "G#", "A#", "B", "C#", "D#", "E#"}},
		{testScaleMajorScale, "G", []string{"G", "A", "B", "C", "D", "E", "F#"}},
		{testScaleMajorScale, "Ab", []string{"Ab", "Bb", "C", "Db", "Eb", "F", "G"}},
		{testScaleMajorScale, "A", []string{"A", "B", "C#", "D", "E", "F#", "G#"}},
		{testScaleMajorScale, "Bb", []string{"Bb", "C", "D", "Eb", "F", "G", "A"}},
		{testScaleMajorScale, "B", []string{"B", "C#", "D#", "E", "F#", "G#", "A#"}},

		// Natural Minor
		{testScaleNaturalMinor, "C", []string{"C", "D", "Eb", "F", "G", "Ab", "Bb"}},
		{testScaleNaturalMinor, "Db", []string{"Db", "Eb", "Fb", "Gb", "Ab", testNoteBbb, "Cb"}},
		{testScaleNaturalMinor, "D", []string{"D", "E", "F", "G", "A", "Bb", "C"}},
		{testScaleNaturalMinor, "Eb", []string{"Eb", "F", "Gb", "Ab", "Bb", "Cb", "Db"}},
		{testScaleNaturalMinor, "E", []string{"E", "F#", "G", "A", "B", "C", "D"}},
		{testScaleNaturalMinor, "F", []string{"F", "G", "Ab", "Bb", "C", "Db", "Eb"}},
		{testScaleNaturalMinor, "F#", []string{"F#", "G#", "A", "B", "C#", "D", "E"}},
		{testScaleNaturalMinor, "G", []string{"G", "A", "Bb", "C", "D", "Eb", "F"}},
		{testScaleNaturalMinor, "Ab", []string{"Ab", "Bb", "Cb", "Db", "Eb", "Fb", "Gb"}},
		{testScaleNaturalMinor, "A", []string{"A", "B", "C", "D", "E", "F", "G"}},
		{testScaleNaturalMinor, "Bb", []string{"Bb", "C", "Db", "Eb", "F", "Gb", "Ab"}},
		{testScaleNaturalMinor, "B", []string{"B", "C#", "D", "E", "F#", "G", "A"}},

		// Minor Blues
		{testScaleMinorBlues, "C", []string{"C", "Eb", "F", "Gb", "G", "Bb"}},
		{testScaleMinorBlues, "Db", []string{"Db", "Fb", "Gb", "Abb", "Ab", "Cb"}},
		{testScaleMinorBlues, "D", []string{"D", "F", "G", "Ab", "A", "C"}},
		{testScaleMinorBlues, "Eb", []string{"Eb", "Gb", "Ab", testNoteBbb, "Bb", "Db"}},
		{testScaleMinorBlues, "E", []string{"E", "G", "A", "Bb", "B", "D"}},
		{testScaleMinorBlues, "F", []string{"F", "Ab", "Bb", "Cb", "C", "Eb"}},
		{testScaleMinorBlues, "F#", []string{"F#", "A", "B", "C", "C#", "E"}},
		{testScaleMinorBlues, "G", []string{"G", "Bb", "C", "Db", "D", "F"}},
		{testScaleMinorBlues, "Ab", []string{"Ab", "Cb", "Db", "Ebb", "Eb", "Gb"}},
		{testScaleMinorBlues, "A", []string{"A", "C", "D", "Eb", "E", "G"}},
		{testScaleMinorBlues, "Bb", []string{"Bb", "Db", "Eb", "Fb", "F", "Ab"}},
		{testScaleMinorBlues, "B", []string{"B", "D", "E", "F", "F#", "A"}},

		// Major Blues
		{testScaleMajorBlues, "C", []string{"C", "D", "Eb", "E", "G", "A"}},
		{testScaleMajorBlues, "Db", []string{"Db", "Eb", "Fb", "F", "Ab", "Bb"}},
		{testScaleMajorBlues, "D", []string{"D", "E", "F", "F#", "A", "B"}},
		{testScaleMajorBlues, "Eb", []string{"Eb", "F", "Gb", "G", "Bb", "C"}},
		{testScaleMajorBlues, "E", []string{"E", "F#", "G", "G#", "B", "C#"}},
		{testScaleMajorBlues, "F", []string{"F", "G", "Ab", "A", "C", "D"}},
		{testScaleMajorBlues, "F#", []string{"F#", "G#", "A", "A#", "C#", "D#"}},
		{testScaleMajorBlues, "G", []string{"G", "A", "Bb", "B", "D", "E"}},
		{testScaleMajorBlues, "Ab", []string{"Ab", "Bb", "Cb", "C", "Eb", "F"}},
		{testScaleMajorBlues, "A", []string{"A", "B", "C", "C#", "E", "F#"}},
		{testScaleMajorBlues, "Bb", []string{"Bb", "C", "Db", "D", "F", "G"}},
		{testScaleMajorBlues, "B", []string{"B", "C#", "D", "D#", "F#", "G#"}},
	}

	if len(reference) != 72 {
		t.Fatalf("reference table has %d entries, want 72", len(reference))
	}

	for _, tc := range reference {
		t.Run(tc.scaleID+"_"+tc.root, func(t *testing.T) {
			t.Parallel()
			assertIndependentScaleSpelling(t, catalog, tc.scaleID, tc.root, tc.notes, wantDegreesByScale[tc.scaleID])
		})
	}
}

func independentPitchClass(name string) music.PitchClass {
	base := map[byte]int{'C': 0, 'D': 2, 'E': 4, 'F': 5, 'G': 7, 'A': 9, 'B': 11}[name[0]]
	acc := 0
	switch name[1:] {
	case "#":
		acc = 1
	case "##":
		acc = 2
	case "b":
		acc = -1
	case "bb":
		acc = -2
	}
	return music.PitchClass(((base+acc)%12 + 12) % 12)
}

func assertIndependentScaleSpelling(t *testing.T, catalog *music.Catalog, scaleID, rootStr string, wantNotes, wantDegs []string) {
	t.Helper()

	root, err := music.ParseSpelledNote(rootStr)
	if err != nil {
		t.Fatalf("ParseSpelledNote(%q): %v", rootStr, err)
	}
	inst, err := catalog.InstantiateScale(scaleID, root)
	if err != nil {
		t.Fatalf("InstantiateScale(%q, %q): %v", scaleID, rootStr, err)
	}

	gotNotes := make([]string, len(inst.Notes))
	gotDegs := make([]string, len(inst.Notes))
	for i, n := range inst.Notes {
		gotNotes[i] = n.Spelled.String()
		gotDegs[i] = n.Degree.Label
		if i < len(wantNotes) && n.PitchClass != independentPitchClass(wantNotes[i]) {
			t.Errorf("degree %s PC = %d, want %d for %q", n.Degree.Label, n.PitchClass, independentPitchClass(wantNotes[i]), wantNotes[i])
		}
	}

	if !slices.Equal(gotNotes, wantNotes) {
		t.Errorf("notes = %v, want %v", gotNotes, wantNotes)
	}
	if !slices.Equal(gotDegs, wantDegs) {
		t.Errorf("degrees = %v, want %v", gotDegs, wantDegs)
	}
}
