package practice_test

import (
	"errors"
	"fretless/internal/domain"
	"fretless/internal/domain/music"
	"fretless/internal/domain/practice"
	"math"
	"math/rand/v2"
	"slices"
	"testing"
	"time"
)

func newTestInstrument(t *testing.T, tuningID string, frets int) music.InstrumentConfig {
	t.Helper()

	catalog := music.NewDefaultCatalog()
	tuning, err := catalog.GetTuning(tuningID)
	if err != nil {
		t.Fatalf("GetTuning(%q): %v", tuningID, err)
	}
	return music.InstrumentConfig{Tuning: tuning, FretCount: frets}
}

func newTestScale(t *testing.T, scaleID, rootStr string) music.ScaleInstance {
	t.Helper()

	catalog := music.NewDefaultCatalog()
	root, err := music.ParseSpelledNote(rootStr)
	if err != nil {
		t.Fatalf("ParseSpelledNote(%q): %v", rootStr, err)
	}
	inst, err := catalog.InstantiateScale(scaleID, root)
	if err != nil {
		t.Fatalf("InstantiateScale(%q, %q): %v", scaleID, rootStr, err)
	}
	return inst
}

func newDeterministicRNG() *rand.Rand {
	return rand.New(rand.NewPCG(42, 99)) //nolint:gosec // Deterministic PRNG for unit tests.
}

func TestPresetForDifficulty(t *testing.T) {
	t.Parallel()

	std22 := newTestInstrument(t, "standard_6", 22)
	std12 := newTestInstrument(t, "standard_6", 12)

	cases := []struct {
		name       string
		level      practice.DifficultyLevel
		instrument music.InstrumentConfig
		wantFret   music.FretRange
		wantString music.StringRange
	}{
		{
			name:       "beginner on 22 frets",
			level:      practice.DifficultyBeginner,
			instrument: std22,
			wantFret:   music.FretRange{Min: 0, Max: 5},
			wantString: music.StringRange{Min: 1, Max: 4},
		},
		{
			name:       "intermediate on 22 frets",
			level:      practice.DifficultyIntermediate,
			instrument: std22,
			wantFret:   music.FretRange{Min: 0, Max: 12},
			wantString: music.StringRange{Min: 1, Max: 6},
		},
		{
			name:       "advanced on 22 frets",
			level:      practice.DifficultyAdvanced,
			instrument: std22,
			wantFret:   music.FretRange{Min: 0, Max: 22},
			wantString: music.StringRange{Min: 1, Max: 6},
		},
		{
			name:       "advanced clamps to 12 frets",
			level:      practice.DifficultyAdvanced,
			instrument: std12,
			wantFret:   music.FretRange{Min: 0, Max: 12},
			wantString: music.StringRange{Min: 1, Max: 6},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := practice.PresetForDifficulty(tc.level, tc.instrument)
			if got.FretRange != tc.wantFret || got.StringRange != tc.wantString {
				t.Errorf("PresetForDifficulty(%s) = (%+v, %+v), want (%+v, %+v)", tc.level, got.FretRange, got.StringRange, tc.wantFret, tc.wantString)
			}
		})
	}
}

func TestGenerateQuestions_DeterministicAndInRange(t *testing.T) {
	t.Parallel()

	instrument := newTestInstrument(t, "standard_6", 22)
	amp := newTestScale(t, "minor_pentatonic", "A")
	fullRange := music.FretRange{Min: 0, Max: 12}
	allStrings := music.StringRange{Min: 1, Max: 6}

	t.Run("note_id deterministic", func(t *testing.T) {
		t.Parallel()
		assertNoteIDDeterministic(t, instrument, allStrings, fullRange)
	})
	t.Run("note_id scoped to position locations", func(t *testing.T) {
		t.Parallel()
		assertNoteIDScoped(t, instrument, amp, allStrings, fullRange)
	})
	t.Run("find_note has >= 1 match in range", func(t *testing.T) {
		t.Parallel()
		assertFindNoteInRange(t, instrument)
	})
	t.Run("scale_id varies sub-windows inside configured range", func(t *testing.T) {
		t.Parallel()
		assertScaleIDSubWindows(t, instrument, amp, allStrings, fullRange)
	})
	t.Run("degree_id avoids consecutive repeats", func(t *testing.T) {
		t.Parallel()
		assertDegreeIDNoConsecutiveRepeats(t, instrument, amp, allStrings, fullRange)
	})
}

func assertNoteIDDeterministic(t *testing.T, instrument music.InstrumentConfig, sr music.StringRange, fr music.FretRange) {
	t.Helper()
	cfg := practice.ExerciseConfig{
		Category:      practice.CategoryNoteID,
		Difficulty:    practice.DifficultyIntermediate,
		StringRange:   sr,
		FretRange:     fr,
		QuestionCount: 10,
	}
	q1, err := practice.GenerateQuestions(cfg, instrument, nil, nil, "auto", newDeterministicRNG())
	if err != nil {
		t.Fatalf("GenerateQuestions: %v", err)
	}
	q2, err := practice.GenerateQuestions(cfg, instrument, nil, nil, "auto", newDeterministicRNG())
	if err != nil {
		t.Fatalf("GenerateQuestions second run: %v", err)
	}
	if len(q1) != 10 {
		t.Fatalf("len(q1) = %d, want 10", len(q1))
	}
	for i := range q1 {
		if q1[i].TargetLocation == nil || q2[i].TargetLocation == nil || *q1[i].TargetLocation != *q2[i].TargetLocation {
			t.Fatalf("question %d not deterministic: %+v vs %+v", i, q1[i].TargetLocation, q2[i].TargetLocation)
		}
		loc := *q1[i].TargetLocation
		if loc.Fret < 0 || loc.Fret > 12 || loc.StringNumber < 1 || loc.StringNumber > 6 || q1[i].Expected.SpelledNote == nil {
			t.Errorf("question %d invalid: %+v", i, q1[i])
		}
	}
}

func assertNoteIDScoped(t *testing.T, instrument music.InstrumentConfig, amp music.ScaleInstance, sr music.StringRange, fr music.FretRange) {
	t.Helper()
	scoped := []music.FretLocation{
		{StringNumber: 6, Fret: 5},
		{StringNumber: 6, Fret: 8},
		{StringNumber: 5, Fret: 5},
	}
	cfg := practice.ExerciseConfig{
		Category:      practice.CategoryNoteID,
		Difficulty:    practice.DifficultyBeginner,
		StringRange:   sr,
		FretRange:     fr,
		QuestionCount: 10,
	}
	qs, err := practice.GenerateQuestions(cfg, instrument, &amp, scoped, "auto", newDeterministicRNG())
	if err != nil {
		t.Fatalf("GenerateQuestions: %v", err)
	}
	for i, q := range qs {
		if q.TargetLocation == nil || !slices.Contains(scoped, *q.TargetLocation) {
			t.Errorf("q[%d] location %+v not in scoped list", i, q.TargetLocation)
		}
		if i > 0 && *q.TargetLocation == *qs[i-1].TargetLocation {
			t.Errorf("q[%d] repeated previous location %+v", i, *q.TargetLocation)
		}
	}
}

func assertFindNoteInRange(t *testing.T, instrument music.InstrumentConfig) {
	t.Helper()
	cfg := practice.ExerciseConfig{
		Category:      practice.CategoryFindNote,
		Difficulty:    practice.DifficultyBeginner,
		StringRange:   music.StringRange{Min: 1, Max: 4},
		FretRange:     music.FretRange{Min: 0, Max: 5},
		QuestionCount: 10,
	}
	qs, err := practice.GenerateQuestions(cfg, instrument, nil, nil, "auto", newDeterministicRNG())
	if err != nil {
		t.Fatalf("GenerateQuestions: %v", err)
	}
	for i, q := range qs {
		if q.TargetPitchLabel == "" || len(q.Expected.Locations) == 0 {
			t.Errorf("q[%d] invalid find_note question: %+v", i, q)
		}
	}
}

func assertScaleIDSubWindows(t *testing.T, instrument music.InstrumentConfig, amp music.ScaleInstance, sr music.StringRange, fr music.FretRange) {
	t.Helper()
	cfg := practice.ExerciseConfig{
		Category:      practice.CategoryScaleID,
		Difficulty:    practice.DifficultyIntermediate,
		StringRange:   sr,
		FretRange:     fr,
		QuestionCount: 10,
	}
	qs, err := practice.GenerateQuestions(cfg, instrument, &amp, nil, "auto", newDeterministicRNG())
	if err != nil {
		t.Fatalf("GenerateQuestions: %v", err)
	}
	distinctWindows := make(map[[4]int]bool)
	for i, q := range qs {
		if q.FretRange.Min < 0 || q.FretRange.Max > 12 || q.StringRange.Min < 1 || q.StringRange.Max > 6 || len(q.Expected.Locations) == 0 {
			t.Errorf("q[%d] invalid sub-window: str=%+v fret=%+v locs=%d", i, q.StringRange, q.FretRange, len(q.Expected.Locations))
		}
		distinctWindows[[4]int{q.StringRange.Min, q.StringRange.Max, q.FretRange.Min, q.FretRange.Max}] = true
	}
	if len(distinctWindows) < 2 {
		t.Errorf("expected varied sub-windows across 10 scale_id questions, got %d unique", len(distinctWindows))
	}
}

func assertDegreeIDNoConsecutiveRepeats(t *testing.T, instrument music.InstrumentConfig, amp music.ScaleInstance, sr music.StringRange, fr music.FretRange) {
	t.Helper()
	cfg := practice.ExerciseConfig{
		Category:      practice.CategoryDegreeID,
		Difficulty:    practice.DifficultyIntermediate,
		StringRange:   sr,
		FretRange:     fr,
		QuestionCount: 10,
	}
	qs, err := practice.GenerateQuestions(cfg, instrument, &amp, nil, "auto", newDeterministicRNG())
	if err != nil {
		t.Fatalf("GenerateQuestions: %v", err)
	}
	for i, q := range qs {
		if q.TargetDegreeLabel == "" || len(q.Expected.Locations) == 0 {
			t.Errorf("q[%d] invalid degree_id question: %+v", i, q)
		}
		if i > 0 && q.TargetDegreeLabel == qs[i-1].TargetDegreeLabel {
			t.Errorf("q[%d] repeated previous degree %q", i, q.TargetDegreeLabel)
		}
	}
}

func TestGenerateQuestions_PreferredAccidentalAndValidation(t *testing.T) {
	t.Parallel()

	instrument := newTestInstrument(t, "standard_6", 22)
	cfgSharp := practice.ExerciseConfig{
		Category:      practice.CategoryNoteID,
		Difficulty:    practice.DifficultyIntermediate,
		StringRange:   music.StringRange{Min: 6, Max: 6},
		FretRange:     music.FretRange{Min: 2, Max: 2}, // F# / Gb on low E
		QuestionCount: 5,
	}

	sharpQs, err := practice.GenerateQuestions(cfgSharp, instrument, nil, nil, "sharp", newDeterministicRNG())
	if err != nil {
		t.Fatalf("sharp GenerateQuestions: %v", err)
	}
	if sharpQs[0].Expected.SpelledNote.String() != "F#" {
		t.Errorf("sharp spelling = %q, want F#", sharpQs[0].Expected.SpelledNote.String())
	}

	flatQs, err := practice.GenerateQuestions(cfgSharp, instrument, nil, nil, "flat", newDeterministicRNG())
	if err != nil {
		t.Fatalf("flat GenerateQuestions: %v", err)
	}
	if flatQs[0].Expected.SpelledNote.String() != "Gb" {
		t.Errorf("flat spelling = %q, want Gb", flatQs[0].Expected.SpelledNote.String())
	}

	_, err = practice.GenerateQuestions(practice.ExerciseConfig{
		Category:      practice.CategoryScaleID,
		Difficulty:    practice.DifficultyBeginner,
		StringRange:   music.StringRange{Min: 1, Max: 6},
		FretRange:     music.FretRange{Min: 0, Max: 5},
		QuestionCount: 5,
	}, instrument, nil, nil, "auto", newDeterministicRNG())
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("scale_id without instance error = %v, want ErrInvalidInput", err)
	}

	_, err = practice.GenerateQuestions(practice.ExerciseConfig{
		Category:      practice.CategoryNoteID,
		Difficulty:    practice.DifficultyBeginner,
		StringRange:   music.StringRange{Min: 1, Max: 6},
		FretRange:     music.FretRange{Min: 0, Max: 5},
		QuestionCount: 4,
	}, instrument, nil, nil, "auto", newDeterministicRNG())
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("questionCount=4 error = %v, want ErrInvalidInput", err)
	}
}

func TestEvaluateAnswer(t *testing.T) {
	t.Parallel()

	instrument := newTestInstrument(t, "standard_6", 12)
	bb, _ := music.ParseSpelledNote("Bb")
	aSharp, _ := music.ParseSpelledNote("A#")
	loc := music.FretLocation{StringNumber: 3, Fret: 3}

	t.Run("note_id strict vs non-strict spelling", func(t *testing.T) {
		t.Parallel()
		q := practice.ExerciseQuestion{
			Index:          0,
			Category:       practice.CategoryNoteID,
			TargetLocation: &loc,
			Expected:       practice.ExerciseAnswer{SpelledNote: &bb},
		}

		resLoose, err := practice.EvaluateAnswer(q, practice.ExerciseAnswer{SpelledNote: &aSharp}, instrument.Tuning, false)
		if err != nil || !resLoose.IsCorrect {
			t.Errorf("non-strict A# vs Bb = (%+v, %v), want correct", resLoose, err)
		}

		resStrict, err := practice.EvaluateAnswer(q, practice.ExerciseAnswer{SpelledNote: &aSharp}, instrument.Tuning, true)
		if err != nil || resStrict.IsCorrect {
			t.Errorf("strict A# vs Bb = (%+v, %v), want incorrect", resStrict, err)
		}
	})

	t.Run("find_note missing open string G", func(t *testing.T) {
		t.Parallel()
		expected := []music.FretLocation{
			{StringNumber: 6, Fret: 3},
			{StringNumber: 5, Fret: 10},
			{StringNumber: 4, Fret: 5},
			{StringNumber: 3, Fret: 0},
			{StringNumber: 3, Fret: 12},
			{StringNumber: 2, Fret: 8},
			{StringNumber: 1, Fret: 3},
		}
		submitted := []music.FretLocation{
			{StringNumber: 6, Fret: 3},
			{StringNumber: 5, Fret: 10},
			{StringNumber: 4, Fret: 5},
			{StringNumber: 3, Fret: 12},
			{StringNumber: 2, Fret: 8},
			{StringNumber: 1, Fret: 3},
		}
		q := practice.ExerciseQuestion{
			Index:            1,
			Category:         practice.CategoryFindNote,
			TargetPitchLabel: "G",
			Expected:         practice.ExerciseAnswer{Locations: expected},
		}

		res, err := practice.EvaluateAnswer(q, practice.ExerciseAnswer{Locations: submitted}, instrument.Tuning, false)
		if err != nil {
			t.Fatalf("EvaluateAnswer: %v", err)
		}
		if res.IsCorrect {
			t.Errorf("expected incorrect when missing open string")
		}
		if len(res.MatchedLocations) != 6 {
			t.Errorf("len(MatchedLocations) = %d, want 6", len(res.MatchedLocations))
		}
		wantMissed := []music.FretLocation{{StringNumber: 3, Fret: 0}}
		if !slices.Equal(res.MissedLocations, wantMissed) {
			t.Errorf("MissedLocations = %v, want %v", res.MissedLocations, wantMissed)
		}
	})

	t.Run("degree_id with extra wrong location", func(t *testing.T) {
		t.Parallel()
		expected := []music.FretLocation{{StringNumber: 6, Fret: 8}, {StringNumber: 3, Fret: 5}, {StringNumber: 1, Fret: 8}}
		submitted := []music.FretLocation{{StringNumber: 6, Fret: 8}, {StringNumber: 3, Fret: 5}, {StringNumber: 1, Fret: 8}, {StringNumber: 4, Fret: 7}}
		q := practice.ExerciseQuestion{
			Index:             2,
			Category:          practice.CategoryDegreeID,
			TargetDegreeLabel: "b3",
			Expected:          practice.ExerciseAnswer{Locations: expected},
		}

		res, err := practice.EvaluateAnswer(q, practice.ExerciseAnswer{Locations: submitted}, instrument.Tuning, false)
		if err != nil {
			t.Fatalf("EvaluateAnswer: %v", err)
		}
		if res.IsCorrect || len(res.IncorrectLocations) != 1 || res.IncorrectLocations[0] != (music.FretLocation{StringNumber: 4, Fret: 7}) {
			t.Errorf("unexpected result: %+v", res)
		}
	})
}

func TestBuildPositionConnectionView(t *testing.T) {
	t.Parallel()

	catalog := music.NewDefaultCatalog()
	instrument := newTestInstrument(t, "standard_6", 22)
	amp := newTestScale(t, "minor_pentatonic", "A")
	strategy, err := catalog.GetStrategy("pentatonic_5pos")
	if err != nil {
		t.Fatalf("GetStrategy: %v", err)
	}
	positions, err := strategy.Generate(amp, instrument)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	t.Run("pos 1 and pos 2 share 6 notes", func(t *testing.T) {
		t.Parallel()
		view, err := practice.BuildPositionConnectionView(positions, 1, 2, 22)
		if err != nil {
			t.Fatalf("BuildPositionConnectionView: %v", err)
		}
		want := []music.FretLocation{
			{StringNumber: 6, Fret: 8},
			{StringNumber: 5, Fret: 7},
			{StringNumber: 4, Fret: 7},
			{StringNumber: 3, Fret: 7},
			{StringNumber: 2, Fret: 8},
			{StringNumber: 1, Fret: 8},
		}
		if !slices.Equal(view.Connection.SharedLocations, want) {
			t.Errorf("SharedLocations = %v, want %v", view.Connection.SharedLocations, want)
		}
	})

	t.Run("wraparound pos 5 and pos 1 shifts octave to share 6 notes", func(t *testing.T) {
		t.Parallel()
		view, err := practice.BuildPositionConnectionView(positions, 5, 1, 22)
		if err != nil {
			t.Fatalf("BuildPositionConnectionView wraparound: %v", err)
		}
		if len(view.Connection.SharedLocations) != 6 {
			t.Fatalf("len(SharedLocations) = %d, want 6 (%v)", len(view.Connection.SharedLocations), view.Connection.SharedLocations)
		}
		if view.PrimaryPosition.FretRange != (music.FretRange{Min: 2, Max: 5}) {
			t.Errorf("shifted primary range = %+v, want {2 5}", view.PrimaryPosition.FretRange)
		}
	})

	t.Run("rejects non-adjacent pair", func(t *testing.T) {
		t.Parallel()
		if _, err := practice.BuildPositionConnectionView(positions, 1, 3, 22); !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("non-adjacent error = %v, want ErrInvalidInput", err)
		}
	})
}

func TestComputeDashboardSummary(t *testing.T) {
	t.Parallel()

	t.Run("zero attempts produce zero accuracy without NaN", func(t *testing.T) {
		t.Parallel()
		assertEmptyDashboardSummary(t)
	})
	t.Run("quick resume picks newer timestamp and tie-breaks to session", func(t *testing.T) {
		t.Parallel()
		assertQuickResumeOrdering(t)
	})
	t.Run("preserves total completed sessions beyond recent cap", func(t *testing.T) {
		t.Parallel()
		sessions := make([]practice.PracticeSession, 6)
		for i := range 6 {
			sessions[i] = practice.PracticeSession{ID: "s"}
		}
		summary := practice.ComputeDashboardSummary(nil, sessions, practice.CompletedStats{TotalSessions: 6}, 5)
		if summary.TotalCompletedSessions != 6 || len(summary.RecentSessions) != 5 {
			t.Errorf("got total=%d recent=%d, want total=6 recent=5", summary.TotalCompletedSessions, len(summary.RecentSessions))
		}
	})
}

func assertEmptyDashboardSummary(t *testing.T) {
	t.Helper()
	summary := practice.ComputeDashboardSummary(nil, nil, practice.CompletedStats{}, 5)
	if math.IsNaN(summary.OverallAccuracy) || summary.OverallAccuracy != 0 || summary.QuickResumeTarget != nil || len(summary.CategoryAccuracies) != 4 {
		t.Fatalf("unexpected empty summary: %+v", summary)
	}
	for _, ca := range summary.CategoryAccuracies {
		if ca.TotalCount != 0 || ca.Accuracy != 0 || math.IsNaN(ca.Accuracy) {
			t.Errorf("unexpected category accuracy: %+v", ca)
		}
	}
}

func assertQuickResumeOrdering(t *testing.T) {
	t.Helper()
	older := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	newer := time.Date(2026, 12, 30, 11, 0, 0, 0, time.UTC)

	scaleRecs := []practice.StudyRecord{{ScaleID: "major_scale", RootKey: "C", LastStudiedAt: newer}}
	sessions := []practice.PracticeSession{{ID: "s1", Module: practice.ModuleFretboardTrainer, Category: practice.CategoryFindNote, EndedAt: &older}}
	stats := practice.CompletedStats{TotalSessions: 1, TotalDurationSec: 60, TotalQuestions: 10, TotalCorrect: 8}

	gotScale := practice.ComputeDashboardSummary(scaleRecs, sessions, stats, 5)
	if gotScale.QuickResumeTarget == nil || gotScale.QuickResumeTarget.Kind != practice.QuickResumeScale {
		t.Errorf("expected scale quick resume, got %+v", gotScale.QuickResumeTarget)
	}

	scaleSame := []practice.StudyRecord{{ScaleID: "major_scale", RootKey: "C", LastStudiedAt: older}}
	gotTie := practice.ComputeDashboardSummary(scaleSame, sessions, stats, 5)
	if gotTie.QuickResumeTarget == nil || gotTie.QuickResumeTarget.Kind != practice.QuickResumeSession {
		t.Errorf("expected session tie-break, got %+v", gotTie.QuickResumeTarget)
	}
}

func TestBuildPositionConnectionView_AllStrategiesAllKeys22Frets(t *testing.T) {
	t.Parallel()

	catalog := music.NewDefaultCatalog()
	scales := catalog.ListScales()
	tunings := catalog.ListTunings()
	roots := music.CanonicalRootKeys()

	for _, strategyID := range []string{"pentatonic_5pos", "caged", "3nps"} {
		strategy, err := catalog.GetStrategy(strategyID)
		if err != nil {
			t.Fatalf("GetStrategy(%q): %v", strategyID, err)
		}
		t.Run(strategyID, func(t *testing.T) {
			t.Parallel()
			for _, tuning := range tunings {
				instrument := music.InstrumentConfig{Tuning: tuning, FretCount: 22}
				for _, scale := range scales {
					if !strategy.Supports(scale, tuning) {
						continue
					}
					for _, root := range roots {
						inst, instErr := catalog.InstantiateScale(scale.ID, root)
						if instErr != nil {
							t.Fatalf("InstantiateScale: %v", instErr)
						}
						positions, genErr := strategy.Generate(inst, instrument)
						if genErr != nil {
							t.Fatalf("Generate: %v", genErr)
						}
						for i := range positions {
							primary := i + 1
							adjacent := (i+1)%len(positions) + 1
							view, connErr := practice.BuildPositionConnectionView(positions, primary, adjacent, instrument.FretCount)
							if connErr != nil {
								t.Fatalf("BuildPositionConnectionView(%s, %s, %s, %s, %d->%d): %v",
									strategyID, tuning.ID, scale.ID, root, primary, adjacent, connErr)
							}
							if len(view.Connection.SharedLocations) == 0 {
								t.Errorf("zero overlap for %s %s %s %s pair %d->%d",
									strategyID, tuning.ID, scale.ID, root, primary, adjacent)
							}
						}
					}
				}
			}
		})
	}
}

func TestGenerateQuestions_ShortNeck12FretsScopedPositions(t *testing.T) {
	t.Parallel()

	catalog := music.NewDefaultCatalog()
	instrument := newTestInstrument(t, "standard_6", 12)

	cases := []struct {
		name       string
		strategyID string
		scaleID    string
		root       string
		posIndex   int
	}{
		{name: "A Minor Pentatonic Pos 3 on 12 frets", strategyID: "pentatonic_5pos", scaleID: "minor_pentatonic", root: "A", posIndex: 3},
		{name: "C Major 3NPS Pattern 1 on 12 frets", strategyID: "3nps", scaleID: "major_scale", root: "C", posIndex: 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			strategy, err := catalog.GetStrategy(tc.strategyID)
			if err != nil {
				t.Fatalf("GetStrategy: %v", err)
			}
			inst := newTestScale(t, tc.scaleID, tc.root)
			positions, err := strategy.Generate(inst, instrument)
			if err != nil {
				t.Fatalf("Generate: %v", err)
			}
			pos := positions[tc.posIndex-1]
			cfg := practice.ExerciseConfig{
				Category:      practice.CategoryNoteID,
				Difficulty:    practice.DifficultyBeginner,
				StringRange:   music.StringRange{Min: 1, Max: 6},
				FretRange:     pos.FretRange,
				QuestionCount: 5,
			}
			qs, err := practice.GenerateQuestions(cfg, instrument, &inst, pos.Locations, "auto", newDeterministicRNG())
			if err != nil {
				t.Fatalf("GenerateQuestions failed for %s: %v", tc.name, err)
			}
			if len(qs) != 5 {
				t.Fatalf("len(qs) = %d, want 5", len(qs))
			}
		})
	}
}
