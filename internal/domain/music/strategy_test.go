package music_test

import (
	"errors"
	"fretless/internal/domain"
	"fretless/internal/domain/music"
	"slices"
	"testing"
)

func assertContainsLocations(t *testing.T, got, want []music.FretLocation) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("len(SharedLocations) = %d, want %d (%v)", len(got), len(want), got)
	}
	for _, w := range want {
		if !slices.Contains(got, w) {
			t.Errorf("SharedLocations missing %v (got %v)", w, got)
		}
	}
}

func TestPentatonic5Pos_AMinorPentatonic(t *testing.T) {
	t.Parallel()

	catalog := music.NewDefaultCatalog()
	tuning, err := catalog.GetTuning("standard_6")
	if err != nil {
		t.Fatalf("GetTuning: %v", err)
	}
	inst, err := catalog.InstantiateScale(testScaleMinorPentatonic, music.SpelledNote{Letter: music.LetterA})
	if err != nil {
		t.Fatalf("InstantiateScale: %v", err)
	}
	strategy, err := catalog.GetStrategy(testStrategyPentatonic5)
	if err != nil {
		t.Fatalf("GetStrategy: %v", err)
	}

	positions, err := strategy.Generate(inst, music.InstrumentConfig{Tuning: tuning, FretCount: 22})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if len(positions) != 5 {
		t.Fatalf("len(positions) = %d, want 5", len(positions))
	}

	wantRanges := []music.FretRange{
		{Min: 5, Max: 8},
		{Min: 7, Max: 10},
		{Min: 9, Max: 13},
		{Min: 12, Max: 15},
		{Min: 14, Max: 17},
	}
	for i, want := range wantRanges {
		if positions[i].FretRange != want || len(positions[i].Locations) != 12 {
			t.Errorf("pos[%d] = (%+v, %d notes), want (%+v, 12)", i+1, positions[i].FretRange, len(positions[i].Locations), want)
		}
	}

	assertOctaveVariant(t, positions[0], music.FretRange{Min: 17, Max: 20})
	assertOctaveVariant(t, positions[3], music.FretRange{Min: 0, Max: 3})
	assertOctaveVariant(t, positions[4], music.FretRange{Min: 2, Max: 5})

	conn := music.ConnectPositions(positions[0], positions[1])
	assertContainsLocations(t, conn.SharedLocations, []music.FretLocation{
		{StringNumber: 6, Fret: 8},
		{StringNumber: 5, Fret: 7},
		{StringNumber: 4, Fret: 7},
		{StringNumber: 3, Fret: 7},
		{StringNumber: 2, Fret: 8},
		{StringNumber: 1, Fret: 8},
	})
}

func assertOctaveVariant(t *testing.T, pos music.ScalePosition, want music.FretRange) {
	t.Helper()

	if !slices.Contains(pos.OctaveVariants, want) {
		t.Errorf("pos %d OctaveVariants = %v, want to contain %+v", pos.Index, pos.OctaveVariants, want)
	}
}

func TestPentatonic5Pos_BluesBlueNotesComplete(t *testing.T) {
	t.Parallel()

	catalog := music.NewDefaultCatalog()
	tuning, _ := catalog.GetTuning("standard_6")
	strategy, _ := catalog.GetStrategy(testStrategyPentatonic5)
	instrument := music.InstrumentConfig{Tuning: tuning, FretCount: 22}

	for _, tc := range []struct {
		scaleID string
		root    music.SpelledNote
		bluePC  music.PitchClass
	}{
		{scaleID: testScaleMinorBlues, root: music.SpelledNote{Letter: music.LetterA}, bluePC: 3},
		{scaleID: "major_blues", root: music.SpelledNote{Letter: music.LetterC}, bluePC: 3},
	} {
		t.Run(tc.scaleID, func(t *testing.T) {
			t.Parallel()
			assertBluesPositions(t, catalog, strategy, instrument, tc.scaleID, tc.root, tc.bluePC)
		})
	}
}

func assertBluesPositions(t *testing.T, catalog *music.Catalog, strategy music.PositionStrategy, instrument music.InstrumentConfig, scaleID string, root music.SpelledNote, bluePC music.PitchClass) {
	t.Helper()

	inst, err := catalog.InstantiateScale(scaleID, root)
	if err != nil {
		t.Fatalf("InstantiateScale: %v", err)
	}
	positions, err := strategy.Generate(inst, instrument)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if len(positions) != 5 {
		t.Fatalf("len(positions) = %d, want 5", len(positions))
	}

	for _, pos := range positions {
		blueCount := 0
		for _, loc := range pos.Locations {
			midi, err := music.PitchAt(instrument.Tuning, loc)
			if err != nil {
				t.Fatalf("PitchAt(%v): %v", loc, err)
			}
			if !inst.ContainsPitchClass(midi.PitchClass()) {
				t.Errorf("pos %d contains non-scale location %v (midi %d)", pos.Index, loc, midi)
			}
			if midi.PitchClass() == bluePC {
				blueCount++
			}
		}
		if blueCount < 2 {
			t.Errorf("pos %d has %d blue notes, want >= 2 (locs: %v)", pos.Index, blueCount, pos.Locations)
		}
	}
}

func TestCAGED_CMajor(t *testing.T) {
	t.Parallel()

	catalog := music.NewDefaultCatalog()
	tuning, _ := catalog.GetTuning("standard_6")
	inst, _ := catalog.InstantiateScale(testScaleMajorScale, music.SpelledNote{Letter: music.LetterC})
	instrument := music.InstrumentConfig{Tuning: tuning, FretCount: 22}

	caged, err := catalog.GetStrategy("caged")
	if err != nil {
		t.Fatalf("GetStrategy(caged): %v", err)
	}
	positions, err := caged.Generate(inst, instrument)
	if err != nil {
		t.Fatalf("caged.Generate: %v", err)
	}
	if len(positions) != 5 {
		t.Fatalf("len(positions) = %d, want 5", len(positions))
	}

	var eShape *music.ScalePosition
	for i := range positions {
		if positions[i].Label == "E Shape" {
			eShape = &positions[i]
			break
		}
	}
	if eShape == nil {
		t.Fatalf("E Shape not found in %v", positions)
	}
	if eShape.FretRange != (music.FretRange{Min: 7, Max: 10}) {
		t.Errorf("E Shape FretRange = %+v, want {7 10}", eShape.FretRange)
	}
	if len(eShape.Locations) != 17 {
		t.Errorf("E Shape len(Locations) = %d, want 17 (%v)", len(eShape.Locations), eShape.Locations)
	}
}

func Test3NPS_CMajor(t *testing.T) {
	t.Parallel()

	catalog := music.NewDefaultCatalog()
	tuning, _ := catalog.GetTuning("standard_6")
	inst, _ := catalog.InstantiateScale(testScaleMajorScale, music.SpelledNote{Letter: music.LetterC})
	instrument := music.InstrumentConfig{Tuning: tuning, FretCount: 22}

	tnps, err := catalog.GetStrategy("3nps")
	if err != nil {
		t.Fatalf("GetStrategy(3nps): %v", err)
	}
	positions, err := tnps.Generate(inst, instrument)
	if err != nil {
		t.Fatalf("3nps.Generate: %v", err)
	}
	if len(positions) != 7 {
		t.Fatalf("len(positions) = %d, want 7", len(positions))
	}

	p1 := positions[0]
	if p1.FretRange != (music.FretRange{Min: 8, Max: 13}) || len(p1.Locations) != 18 {
		t.Errorf("Pattern 1 = (%+v, %d notes), want ({8 13}, 18)", p1.FretRange, len(p1.Locations))
	}

	for _, pos := range positions {
		perString := make(map[int]int, 6)
		for _, loc := range pos.Locations {
			perString[loc.StringNumber]++
		}
		for s := 1; s <= 6; s++ {
			if perString[s] != 3 {
				t.Errorf("%s string %d has %d notes, want 3", pos.Label, s, perString[s])
			}
		}
	}
}

func assertStrategyScaleMembership(t *testing.T, catalog *music.Catalog, strategy music.PositionStrategy, scale music.ScaleDefinition, instrument music.InstrumentConfig) {
	t.Helper()

	supported := strategy.Supports(scale, instrument.Tuning)
	for _, root := range music.CanonicalRootKeys() {
		inst, err := catalog.InstantiateScale(scale.ID, root)
		if err != nil {
			t.Fatalf("InstantiateScale: %v", err)
		}
		positions, err := strategy.Generate(inst, instrument)
		if !supported {
			if !errors.Is(err, domain.ErrIncompatibleStrategy) {
				t.Fatalf("expected ErrIncompatibleStrategy, got %v", err)
			}
			continue
		}
		if err != nil {
			t.Fatalf("Generate(%s, %s, %s): %v", strategy.System().ID, root, instrument.Tuning.ID, err)
		}
		assertPositionsInScale(t, inst, instrument, positions)
	}
}

func assertPositionsInScale(t *testing.T, inst music.ScaleInstance, instrument music.InstrumentConfig, positions []music.ScalePosition) {
	t.Helper()

	if len(positions) == 0 {
		t.Fatalf("expected non-empty positions")
	}
	for _, pos := range positions {
		for _, loc := range pos.Locations {
			if loc.Fret < 0 || loc.Fret > instrument.FretCount {
				t.Errorf("fret out of bounds: %+v", loc)
			}
			midi, err := music.PitchAt(instrument.Tuning, loc)
			if err != nil {
				t.Errorf("PitchAt(%+v): %v", loc, err)
			}
			if !inst.ContainsPitchClass(midi.PitchClass()) {
				t.Errorf("non-scale note %+v (midi %d) in pos %d", loc, midi, pos.Index)
			}
		}
	}
}

func TestStrategies_ScaleMembershipInvariantAndAllTunings(t *testing.T) {
	t.Parallel()

	catalog := music.NewDefaultCatalog()
	scales := catalog.ListScales()
	tunings := catalog.ListTunings()

	for _, strategyID := range []string{testStrategyPentatonic5, testStrategyCAGED, testStrategy3NPS} {
		strategy, err := catalog.GetStrategy(strategyID)
		if err != nil {
			t.Fatalf("GetStrategy(%q): %v", strategyID, err)
		}
		for _, tuning := range tunings {
			instrument := music.InstrumentConfig{Tuning: tuning, FretCount: 22}
			for _, scale := range scales {
				t.Run(strategyID+"_"+tuning.ID+"_"+scale.ID, func(t *testing.T) {
					t.Parallel()
					assertStrategyScaleMembership(t, catalog, strategy, scale, instrument)
				})
			}
		}
	}
}

func TestStrategies_IncompatibleCombinations(t *testing.T) {
	t.Parallel()

	catalog := music.NewDefaultCatalog()

	cases := []struct {
		name       string
		strategyID string
		scaleID    string
		tuning     string
	}{
		{name: "pentatonic_5pos on dadgad", strategyID: testStrategyPentatonic5, scaleID: testScaleMinorPentatonic, tuning: testTuningDADGAD},
		{name: "caged on dadgad", strategyID: testStrategyCAGED, scaleID: testScaleMajorScale, tuning: testTuningDADGAD},
		{name: "pentatonic_5pos on drop_d", strategyID: testStrategyPentatonic5, scaleID: testScaleMinorPentatonic, tuning: testTuningDropD},
		{name: "caged on drop_d", strategyID: testStrategyCAGED, scaleID: testScaleMajorScale, tuning: testTuningDropD},
		{name: "3nps on minor_pentatonic", strategyID: testStrategy3NPS, scaleID: testScaleMinorPentatonic, tuning: testTuningStandard6},
		{name: "3nps on minor_blues", strategyID: testStrategy3NPS, scaleID: testScaleMinorBlues, tuning: testTuningStandard6},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			strategy, _ := catalog.GetStrategy(tc.strategyID)
			tuning, _ := catalog.GetTuning(tc.tuning)
			inst, _ := catalog.InstantiateScale(tc.scaleID, music.SpelledNote{Letter: music.LetterA})

			if strategy.Supports(inst.Definition, tuning) {
				t.Errorf("Supports = true, want false")
			}
			_, err := strategy.Generate(inst, music.InstrumentConfig{Tuning: tuning, FretCount: 22})
			if !errors.Is(err, domain.ErrIncompatibleStrategy) {
				t.Errorf("Generate error = %v, want ErrIncompatibleStrategy", err)
			}
		})
	}
}
