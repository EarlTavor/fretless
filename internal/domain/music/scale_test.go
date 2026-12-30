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
		"major_blues":            6,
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
