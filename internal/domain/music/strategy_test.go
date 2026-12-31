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
		{scaleID: testScaleMajorBlues, root: music.SpelledNote{Letter: music.LetterC}, bluePC: 3},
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

func findPositionByLabel(t *testing.T, positions []music.ScalePosition, label string) music.ScalePosition {
	t.Helper()

	for _, pos := range positions {
		if pos.Label == label {
			return pos
		}
	}
	t.Fatalf("position %q not found in %v", label, positions)
	return music.ScalePosition{}
}

func assertExactLocations(t *testing.T, label string, got, want []music.FretLocation) {
	t.Helper()

	if !slices.Equal(got, want) {
		t.Errorf("%s locations =\n  got:  %v\n  want: %v", label, got, want)
	}
}

func TestCAGED_AShapeIncludesFourthDegree(t *testing.T) {
	t.Parallel()

	catalog := music.NewDefaultCatalog()
	tuning, _ := catalog.GetTuning(testTuningStandard6)
	caged, _ := catalog.GetStrategy(testStrategyCAGED)
	instrument := music.InstrumentConfig{Tuning: tuning, FretCount: 22}

	wantCMajorAShape := []music.FretLocation{
		{StringNumber: 6, Fret: 3},
		{StringNumber: 6, Fret: 5},
		{StringNumber: 5, Fret: 2},
		{StringNumber: 5, Fret: 3},
		{StringNumber: 5, Fret: 5},
		{StringNumber: 4, Fret: 2},
		{StringNumber: 4, Fret: 3},
		{StringNumber: 4, Fret: 5},
		{StringNumber: 3, Fret: 2},
		{StringNumber: 3, Fret: 4},
		{StringNumber: 3, Fret: 5},
		{StringNumber: 2, Fret: 3},
		{StringNumber: 2, Fret: 5},
		{StringNumber: 2, Fret: 6},
		{StringNumber: 1, Fret: 3},
		{StringNumber: 1, Fret: 5},
	}

	t.Run("C Major A Shape includes F4 at string 2 fret 6", func(t *testing.T) {
		t.Parallel()

		inst, _ := catalog.InstantiateScale(testScaleMajorScale, music.SpelledNote{Letter: music.LetterC})
		positions, err := caged.Generate(inst, instrument)
		if err != nil {
			t.Fatalf("Generate: %v", err)
		}
		aShape := findPositionByLabel(t, positions, "A Shape")
		if aShape.FretRange != (music.FretRange{Min: 2, Max: 6}) {
			t.Errorf("FretRange = %+v, want {2 6}", aShape.FretRange)
		}
		assertExactLocations(t, "C Major A Shape", aShape.Locations, wantCMajorAShape)
	})

	t.Run("A Natural Minor A Shape includes F4 b6 at string 2 fret 6", func(t *testing.T) {
		t.Parallel()

		inst, _ := catalog.InstantiateScale("natural_minor", music.SpelledNote{Letter: music.LetterA})
		positions, err := caged.Generate(inst, instrument)
		if err != nil {
			t.Fatalf("Generate: %v", err)
		}
		aShape := findPositionByLabel(t, positions, "A Shape")
		if aShape.FretRange != (music.FretRange{Min: 2, Max: 6}) {
			t.Errorf("FretRange = %+v, want {2 6}", aShape.FretRange)
		}
		assertExactLocations(t, "A Natural Minor A Shape", aShape.Locations, wantCMajorAShape)
	})

	t.Run("C Major Pentatonic A Shape remains frets 2-5 with 12 notes", func(t *testing.T) {
		t.Parallel()

		inst, _ := catalog.InstantiateScale("major_pentatonic", music.SpelledNote{Letter: music.LetterC})
		positions, err := caged.Generate(inst, instrument)
		if err != nil {
			t.Fatalf("Generate: %v", err)
		}
		aShape := findPositionByLabel(t, positions, "A Shape")
		if aShape.FretRange != (music.FretRange{Min: 2, Max: 5}) || len(aShape.Locations) != 12 {
			t.Errorf("C Major Pentatonic A Shape = (%+v, %d notes), want ({2 5}, 12)", aShape.FretRange, len(aShape.Locations))
		}
	})
}

func TestPentatonic5Pos_EMajorAndEbMajorPosition1NoSkippedThird(t *testing.T) {
	t.Parallel()

	catalog := music.NewDefaultCatalog()
	pent, _ := catalog.GetStrategy(testStrategyPentatonic5)
	std, _ := catalog.GetTuning(testTuningStandard6)
	eb, _ := catalog.GetTuning("eb_standard")

	wantPos1 := []music.FretLocation{
		{StringNumber: 6, Fret: 12},
		{StringNumber: 6, Fret: 14},
		{StringNumber: 5, Fret: 11},
		{StringNumber: 5, Fret: 14},
		{StringNumber: 4, Fret: 11},
		{StringNumber: 4, Fret: 14},
		{StringNumber: 3, Fret: 11},
		{StringNumber: 3, Fret: 13},
		{StringNumber: 2, Fret: 12},
		{StringNumber: 2, Fret: 14},
		{StringNumber: 1, Fret: 12},
		{StringNumber: 1, Fret: 14},
	}

	t.Run("E Major Pentatonic Position 1 on standard_6", func(t *testing.T) {
		t.Parallel()

		inst, _ := catalog.InstantiateScale("major_pentatonic", music.SpelledNote{Letter: music.LetterE})
		positions, err := pent.Generate(inst, music.InstrumentConfig{Tuning: std, FretCount: 22})
		if err != nil {
			t.Fatalf("Generate: %v", err)
		}
		p1 := positions[0]
		if p1.FretRange != (music.FretRange{Min: 11, Max: 14}) {
			t.Errorf("FretRange = %+v, want {11 14}", p1.FretRange)
		}
		assertExactLocations(t, "E Major Pentatonic Pos 1", p1.Locations, wantPos1)
	})

	t.Run("E Major Blues Position 1 on standard_6 has G3 and G4 with zero gaps", func(t *testing.T) {
		t.Parallel()

		inst, _ := catalog.InstantiateScale(testScaleMajorBlues, music.SpelledNote{Letter: music.LetterE})
		instrument := music.InstrumentConfig{Tuning: std, FretCount: 22}
		positions, err := pent.Generate(inst, instrument)
		if err != nil {
			t.Fatalf("Generate: %v", err)
		}
		p1 := positions[0]
		for _, wantLoc := range []music.FretLocation{{StringNumber: 6, Fret: 15}, {StringNumber: 3, Fret: 12}} {
			if !slices.Contains(p1.Locations, wantLoc) {
				t.Errorf("E Major Blues Pos 1 missing %+v (got %v)", wantLoc, p1.Locations)
			}
		}
		assertPositionPitchContinuity(t, inst, instrument, p1)
	})

	t.Run("Eb Major Pentatonic Position 1 on eb_standard", func(t *testing.T) {
		t.Parallel()

		inst, _ := catalog.InstantiateScale("major_pentatonic", music.SpelledNote{Letter: music.LetterE, Accidental: -1})
		positions, err := pent.Generate(inst, music.InstrumentConfig{Tuning: eb, FretCount: 22})
		if err != nil {
			t.Fatalf("Generate: %v", err)
		}
		p1 := positions[0]
		if p1.FretRange != (music.FretRange{Min: 11, Max: 14}) {
			t.Errorf("FretRange = %+v, want {11 14}", p1.FretRange)
		}
		assertExactLocations(t, "Eb Major Pentatonic Pos 1", p1.Locations, wantPos1)
	})
}

func Test3NPS_DropDAndDADGADNoSkippedNotes(t *testing.T) {
	t.Parallel()

	catalog := music.NewDefaultCatalog()
	tnps, _ := catalog.GetStrategy(testStrategy3NPS)
	dropD, _ := catalog.GetTuning(testTuningDropD)
	inst, _ := catalog.InstantiateScale(testScaleMajorScale, music.SpelledNote{Letter: music.LetterC})
	instrument := music.InstrumentConfig{Tuning: dropD, FretCount: 22}

	positions, err := tnps.Generate(inst, instrument)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	p2 := positions[1]
	wantLocs := []music.FretLocation{
		{StringNumber: 6, Fret: 12},
		{StringNumber: 6, Fret: 14},
		{StringNumber: 6, Fret: 15},
		{StringNumber: 5, Fret: 10},
		{StringNumber: 5, Fret: 12},
		{StringNumber: 5, Fret: 14},
		{StringNumber: 4, Fret: 10},
		{StringNumber: 4, Fret: 12},
		{StringNumber: 4, Fret: 14},
		{StringNumber: 3, Fret: 10},
		{StringNumber: 3, Fret: 12},
		{StringNumber: 3, Fret: 14},
		{StringNumber: 2, Fret: 12},
		{StringNumber: 2, Fret: 13},
		{StringNumber: 2, Fret: 15},
		{StringNumber: 1, Fret: 12},
		{StringNumber: 1, Fret: 13},
		{StringNumber: 1, Fret: 15},
	}
	if p2.FretRange != (music.FretRange{Min: 10, Max: 15}) {
		t.Errorf("FretRange = %+v, want {10 15}", p2.FretRange)
	}
	assertExactLocations(t, "C Major 3NPS Pattern 2 Drop D", p2.Locations, wantLocs)
	assertPositionPitchContinuity(t, inst, instrument, p2)
}

func assertPositionPitchContinuity(t *testing.T, inst music.ScaleInstance, instrument music.InstrumentConfig, pos music.ScalePosition) {
	t.Helper()

	if len(pos.Locations) == 0 {
		t.Errorf("pos %d (%s) is empty", pos.Index, pos.Label)
		return
	}
	seenLoc := make(map[music.FretLocation]bool, len(pos.Locations))
	seenMIDI := make(map[music.MIDINote]bool, len(pos.Locations))
	minMIDI := music.MIDINote(127)
	maxMIDI := music.MIDINote(0)

	for _, loc := range pos.Locations {
		if loc.Fret < 0 || loc.Fret > instrument.FretCount {
			t.Errorf("pos %d (%s) fret out of bounds: %+v (max %d)", pos.Index, pos.Label, loc, instrument.FretCount)
			continue
		}
		if seenLoc[loc] {
			t.Errorf("pos %d (%s) duplicate location %+v", pos.Index, pos.Label, loc)
		}
		seenLoc[loc] = true

		midi, err := music.PitchAt(instrument.Tuning, loc)
		if err != nil {
			t.Errorf("pos %d PitchAt(%+v): %v", pos.Index, loc, err)
			continue
		}
		if !inst.ContainsPitchClass(midi.PitchClass()) {
			t.Errorf("pos %d (%s) non-scale location %+v (midi %d)", pos.Index, pos.Label, loc, midi)
		}
		if seenMIDI[midi] {
			t.Errorf("pos %d (%s) duplicate MIDI pitch %d", pos.Index, pos.Label, midi)
		}
		seenMIDI[midi] = true
		minMIDI = min(minMIDI, midi)
		maxMIDI = max(maxMIDI, midi)
	}

	for m := minMIDI; m <= maxMIDI; m++ {
		if inst.ContainsPitchClass(m.PitchClass()) && !seenMIDI[m] {
			t.Errorf("pos %d (%s) skipped scale MIDI pitch %d in [%d, %d]", pos.Index, pos.Label, m, minMIDI, maxMIDI)
		}
	}
}

func assertShortNeckBounds(t *testing.T, inst music.ScaleInstance, instrument music.InstrumentConfig, strategy music.PositionStrategy, positions []music.ScalePosition) {
	t.Helper()

	for _, pos := range positions {
		if len(pos.Locations) == 0 {
			t.Errorf("fretCount=%d %s %s pos %d is empty", instrument.FretCount, strategy.System().ID, inst.Root, pos.Index)
			continue
		}
		if err := pos.FretRange.Validate(instrument.FretCount); err != nil {
			t.Errorf("fretCount=%d %s %s pos %d invalid range %+v: %v", instrument.FretCount, strategy.System().ID, inst.Root, pos.Index, pos.FretRange, err)
		}
		for _, loc := range pos.Locations {
			if loc.Fret < 0 || loc.Fret > instrument.FretCount {
				t.Errorf("fretCount=%d %s %s pos %d OOB loc %+v", instrument.FretCount, strategy.System().ID, inst.Root, pos.Index, loc)
			}
			midi, err := music.PitchAt(instrument.Tuning, loc)
			if err != nil || !inst.ContainsPitchClass(midi.PitchClass()) {
				t.Errorf("fretCount=%d %s %s pos %d bad loc %+v (err=%v)", instrument.FretCount, strategy.System().ID, inst.Root, pos.Index, loc, err)
			}
		}

		proj, err := music.ProjectFretboard(music.ProjectionRequest{
			Instance:       inst,
			Instrument:     instrument,
			Strategy:       strategy,
			ViewMode:       music.ViewModePosition,
			LabelMode:      music.LabelModeNote,
			ActivePosition: pos.Index,
		})
		if err != nil {
			t.Fatalf("ProjectFretboard(pos=%d): %v", pos.Index, err)
		}
		activeCount := 0
		for _, n := range proj.Notes {
			if n.PositionID == pos.Index {
				activeCount++
			}
		}
		if activeCount != len(pos.Locations) {
			t.Errorf("fretCount=%d %s pos %d projection activeCount=%d, want %d", instrument.FretCount, inst.Root, pos.Index, activeCount, len(pos.Locations))
		}
	}
}

func assertStrategyAcrossFretCounts(
	t *testing.T,
	catalog *music.Catalog,
	strategy music.PositionStrategy,
	fretCounts []int,
	checkFn func(t *testing.T, inst music.ScaleInstance, instrument music.InstrumentConfig, strategy music.PositionStrategy, positions []music.ScalePosition),
) {
	t.Helper()

	scales := catalog.ListScales()
	tunings := catalog.ListTunings()
	roots := music.CanonicalRootKeys()

	for _, fretCount := range fretCounts {
		for _, tuning := range tunings {
			instrument := music.InstrumentConfig{Tuning: tuning, FretCount: fretCount}
			for _, scale := range scales {
				if !strategy.Supports(scale, tuning) {
					continue
				}
				for _, root := range roots {
					inst, err := catalog.InstantiateScale(scale.ID, root)
					if err != nil {
						t.Fatalf("InstantiateScale: %v", err)
					}
					positions, err := strategy.Generate(inst, instrument)
					if err != nil {
						t.Fatalf("Generate(%s, %s, %s, %s, %d): %v", strategy.System().ID, scale.ID, root, tuning.ID, fretCount, err)
					}
					checkFn(t, inst, instrument, strategy, positions)
				}
			}
		}
	}
}

func TestStrategies_ExhaustivePitchContinuityAndBounds(t *testing.T) {
	t.Parallel()

	catalog := music.NewDefaultCatalog()

	fullNeckCheck := func(t *testing.T, inst music.ScaleInstance, instrument music.InstrumentConfig, _ music.PositionStrategy, positions []music.ScalePosition) {
		t.Helper()
		for _, pos := range positions {
			assertPositionPitchContinuity(t, inst, instrument, pos)
		}
	}

	for _, strategyID := range []string{testStrategyPentatonic5, testStrategyCAGED, testStrategy3NPS} {
		strategy, _ := catalog.GetStrategy(strategyID)
		t.Run("full_necks_"+strategyID, func(t *testing.T) {
			t.Parallel()
			assertStrategyAcrossFretCounts(t, catalog, strategy, []int{22, 24}, fullNeckCheck)
		})

		t.Run("short_necks_"+strategyID, func(t *testing.T) {
			t.Parallel()
			assertStrategyAcrossFretCounts(t, catalog, strategy, []int{12, 14, 15, 16}, assertShortNeckBounds)
		})
	}
}

type expectedProjectedNote struct {
	midi   music.MIDINote
	note   string
	octave int
	degree string
	isRoot bool
}

func assertProjectedPositionNotes(t *testing.T, notes []music.ProjectedNote, posID int, want map[music.FretLocation]expectedProjectedNote) {
	t.Helper()

	gotCount := 0
	for _, n := range notes {
		if n.PositionID != posID {
			continue
		}
		gotCount++
		exp, ok := want[n.Location]
		if !ok {
			t.Errorf("unexpected Pos %d location %+v (%s%d)", posID, n.Location, n.Spelled.String(), n.Octave)
			continue
		}
		gotDeg := ""
		gotRoot := false
		if n.Degree != nil {
			gotDeg = n.Degree.Label
			gotRoot = n.Degree.IsRoot
		}
		if n.Pitch != exp.midi || n.Spelled.String() != exp.note || n.Octave != exp.octave || gotDeg != exp.degree || gotRoot != exp.isRoot {
			t.Errorf("at %+v got (%d %s%d deg=%s root=%v), want (%d %s%d deg=%s root=%v)",
				n.Location, n.Pitch, n.Spelled.String(), n.Octave, gotDeg, gotRoot,
				exp.midi, exp.note, exp.octave, exp.degree, exp.isRoot)
		}
	}
	if gotCount != len(want) {
		t.Fatalf("Pos %d active note count = %d, want %d", posID, gotCount, len(want))
	}
}

func TestPentatonic5Pos_AMinorPentatonicPos1ExactCoordinates(t *testing.T) {
	t.Parallel()

	catalog := music.NewDefaultCatalog()
	std, err := catalog.GetTuning(testTuningStandard6)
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

	proj, err := music.ProjectFretboard(music.ProjectionRequest{
		Instance:       inst,
		Instrument:     music.InstrumentConfig{Tuning: std, FretCount: 22},
		Strategy:       strategy,
		ViewMode:       music.ViewModePosition,
		LabelMode:      music.LabelModeNote,
		ActivePosition: 1,
	})
	if err != nil {
		t.Fatalf("ProjectFretboard: %v", err)
	}

	want := map[music.FretLocation]expectedProjectedNote{
		{StringNumber: 6, Fret: 5}: {midi: 45, note: "A", octave: 2, degree: "1", isRoot: true},
		{StringNumber: 6, Fret: 8}: {midi: 48, note: "C", octave: 3, degree: "b3", isRoot: false},
		{StringNumber: 5, Fret: 5}: {midi: 50, note: "D", octave: 3, degree: "4", isRoot: false},
		{StringNumber: 5, Fret: 7}: {midi: 52, note: "E", octave: 3, degree: "5", isRoot: false},
		{StringNumber: 4, Fret: 5}: {midi: 55, note: "G", octave: 3, degree: "b7", isRoot: false},
		{StringNumber: 4, Fret: 7}: {midi: 57, note: "A", octave: 3, degree: "1", isRoot: true},
		{StringNumber: 3, Fret: 5}: {midi: 60, note: "C", octave: 4, degree: "b3", isRoot: false},
		{StringNumber: 3, Fret: 7}: {midi: 62, note: "D", octave: 4, degree: "4", isRoot: false},
		{StringNumber: 2, Fret: 5}: {midi: 64, note: "E", octave: 4, degree: "5", isRoot: false},
		{StringNumber: 2, Fret: 8}: {midi: 67, note: "G", octave: 4, degree: "b7", isRoot: false},
		{StringNumber: 1, Fret: 5}: {midi: 69, note: "A", octave: 4, degree: "1", isRoot: true},
		{StringNumber: 1, Fret: 8}: {midi: 72, note: "C", octave: 5, degree: "b3", isRoot: false},
	}

	assertProjectedPositionNotes(t, proj.Notes, 1, want)
}
