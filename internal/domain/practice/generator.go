package practice

import (
	"fmt"
	"fretless/internal/domain"
	"fretless/internal/domain/music"
	"math/rand/v2"
	"slices"
)

const (
	minScaleWindowFrets   = 4
	maxScaleWindowFrets   = 5
	minScaleWindowStrings = 2
	maxScaleWindowStrings = 3
)

// PresetForDifficulty returns clamped default string and fret ranges for level.
func PresetForDifficulty(level DifficultyLevel, instrument music.InstrumentConfig) DifficultyPreset {
	strCount := len(instrument.Tuning.Strings)
	fretCount := instrument.FretCount

	switch level {
	case DifficultyBeginner:
		return DifficultyPreset{
			Level:       level,
			StringRange: music.StringRange{Min: 1, Max: min(4, strCount)},
			FretRange:   music.FretRange{Min: 0, Max: min(5, fretCount)},
		}
	case DifficultyIntermediate:
		return DifficultyPreset{
			Level:       level,
			StringRange: music.StringRange{Min: 1, Max: strCount},
			FretRange:   music.FretRange{Min: 0, Max: min(12, fretCount)},
		}
	case DifficultyAdvanced:
		return DifficultyPreset{
			Level:       level,
			StringRange: music.StringRange{Min: 1, Max: strCount},
			FretRange:   music.FretRange{Min: 0, Max: fretCount},
		}
	default:
		return DifficultyPreset{
			Level:       DifficultyBeginner,
			StringRange: music.StringRange{Min: 1, Max: min(4, strCount)},
			FretRange:   music.FretRange{Min: 0, Max: min(5, fretCount)},
		}
	}
}

// GenerateQuestions builds QuestionCount randomized drill prompts with expected answers.
func GenerateQuestions(
	cfg ExerciseConfig,
	instrument music.InstrumentConfig,
	instance *music.ScaleInstance,
	scopedLocations []music.FretLocation,
	preferredAccidental string,
	rng *rand.Rand,
) ([]ExerciseQuestion, error) {
	if err := validateGenerationInputs(cfg, instrument, instance); err != nil {
		return nil, err
	}
	if rng == nil {
		return nil, fmt.Errorf("%w: rng must not be nil", domain.ErrInvalidInput)
	}

	switch cfg.Category {
	case CategoryNoteID:
		return generateNoteIDQuestions(cfg, instrument, instance, scopedLocations, preferredAccidental, rng)
	case CategoryFindNote:
		return generateFindNoteQuestions(cfg, instrument, preferredAccidental, rng)
	case CategoryScaleID:
		return generateScaleIDQuestions(cfg, instrument, *instance, rng)
	case CategoryDegreeID:
		return generateDegreeIDQuestions(cfg, instrument, *instance, rng)
	default:
		return nil, fmt.Errorf("%w: invalid exercise category %q", domain.ErrInvalidInput, cfg.Category)
	}
}

func validateGenerationInputs(cfg ExerciseConfig, instrument music.InstrumentConfig, instance *music.ScaleInstance) error {
	if err := instrument.Validate(); err != nil {
		return err
	}
	if err := ValidateCategory(cfg.Category); err != nil {
		return err
	}
	if err := ValidateDifficulty(cfg.Difficulty); err != nil {
		return err
	}
	if cfg.QuestionCount < MinQuestionCount || cfg.QuestionCount > MaxQuestionCount {
		return fmt.Errorf("%w: question count %d must be between %d and %d", domain.ErrInvalidInput, cfg.QuestionCount, MinQuestionCount, MaxQuestionCount)
	}
	if err := cfg.StringRange.Validate(len(instrument.Tuning.Strings)); err != nil {
		return err
	}
	if err := cfg.FretRange.Validate(instrument.FretCount); err != nil {
		return err
	}
	if (cfg.Category == CategoryScaleID || cfg.Category == CategoryDegreeID) && instance == nil {
		return fmt.Errorf("%w: %s requires a scale selection", domain.ErrInvalidInput, cfg.Category)
	}

	return nil
}

func generateNoteIDQuestions(
	cfg ExerciseConfig,
	instrument music.InstrumentConfig,
	instance *music.ScaleInstance,
	scopedLocations []music.FretLocation,
	preferredAccidental string,
	rng *rand.Rand,
) ([]ExerciseQuestion, error) {
	pool := buildNoteIDPool(cfg, scopedLocations)
	if len(pool) == 0 {
		return nil, fmt.Errorf("%w: no fretboard locations available in range", domain.ErrInvalidInput)
	}

	questions := make([]ExerciseQuestion, cfg.QuestionCount)
	prevIdx := -1
	for i := range cfg.QuestionCount {
		idx := pickIndexAvoidingPrev(len(pool), prevIdx, rng)
		prevIdx = idx
		loc := pool[idx]

		midi, err := music.PitchAt(instrument.Tuning, loc)
		if err != nil {
			return nil, err
		}
		spelled, err := spellExpectedNote(midi.PitchClass(), instance, preferredAccidental)
		if err != nil {
			return nil, err
		}

		locCopy := loc
		spelledCopy := spelled
		questions[i] = ExerciseQuestion{
			Index:          i,
			Category:       CategoryNoteID,
			PromptText:     fmt.Sprintf("What note is at String %d, Fret %d?", loc.StringNumber, loc.Fret),
			TargetLocation: &locCopy,
			StringRange:    cfg.StringRange,
			FretRange:      cfg.FretRange,
			Expected:       ExerciseAnswer{SpelledNote: &spelledCopy},
		}
	}

	return questions, nil
}

func buildNoteIDPool(cfg ExerciseConfig, scopedLocations []music.FretLocation) []music.FretLocation {
	if len(scopedLocations) > 0 {
		return slices.Clone(scopedLocations)
	}

	pool := make([]music.FretLocation, 0, (cfg.StringRange.Max-cfg.StringRange.Min+1)*(cfg.FretRange.Max-cfg.FretRange.Min+1))
	for s := cfg.StringRange.Min; s <= cfg.StringRange.Max; s++ {
		for f := cfg.FretRange.Min; f <= cfg.FretRange.Max; f++ {
			pool = append(pool, music.FretLocation{StringNumber: s, Fret: f})
		}
	}

	return pool
}

func spellExpectedNote(pc music.PitchClass, instance *music.ScaleInstance, preferredAccidental string) (music.SpelledNote, error) {
	if instance != nil {
		if note, ok := instance.NoteOf(pc); ok {
			return note.Spelled, nil
		}
	}

	return music.ParseSpelledNote(music.FormatPitchClass(pc, preferredAccidental))
}

func generateFindNoteQuestions(
	cfg ExerciseConfig,
	instrument music.InstrumentConfig,
	preferredAccidental string,
	rng *rand.Rand,
) ([]ExerciseQuestion, error) {
	type candidate struct {
		label string
		locs  []music.FretLocation
	}

	pitchClasses := allowedPitchClassesForDifficulty(cfg.Difficulty)
	candidates := make([]candidate, 0, len(pitchClasses))
	for _, pc := range pitchClasses {
		locs := filterLocationsInRange(music.LocationsForPitchClass(instrument, pc), cfg.StringRange, cfg.FretRange)
		if len(locs) == 0 {
			continue
		}
		sortLocationsLowToHigh(locs)
		candidates = append(candidates, candidate{
			label: music.FormatPitchClass(pc, preferredAccidental),
			locs:  locs,
		})
	}
	if len(candidates) == 0 {
		return nil, fmt.Errorf("%w: no target notes exist in the selected range", domain.ErrInvalidInput)
	}

	questions := make([]ExerciseQuestion, cfg.QuestionCount)
	prevIdx := -1
	for i := range cfg.QuestionCount {
		idx := pickIndexAvoidingPrev(len(candidates), prevIdx, rng)
		prevIdx = idx
		c := candidates[idx]
		questions[i] = ExerciseQuestion{
			Index:            i,
			Category:         CategoryFindNote,
			PromptText:       fmt.Sprintf("Find every occurrence of %s in the highlighted range.", c.label),
			TargetPitchLabel: c.label,
			StringRange:      cfg.StringRange,
			FretRange:        cfg.FretRange,
			Expected:         ExerciseAnswer{Locations: slices.Clone(c.locs)},
		}
	}

	return questions, nil
}

func allowedPitchClassesForDifficulty(level DifficultyLevel) []music.PitchClass {
	switch level {
	case DifficultyBeginner:
		return []music.PitchClass{0, 2, 4, 5, 7, 9, 11}
	case DifficultyIntermediate:
		return []music.PitchClass{0, 2, 3, 4, 5, 6, 7, 9, 10, 11}
	case DifficultyAdvanced:
		return []music.PitchClass{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}
	default:
		return []music.PitchClass{0, 2, 4, 5, 7, 9, 11}
	}
}

type scaleWindow struct {
	stringRange music.StringRange
	fretRange   music.FretRange
	locs        []music.FretLocation
}

func generateScaleIDQuestions(
	cfg ExerciseConfig,
	instrument music.InstrumentConfig,
	instance music.ScaleInstance,
	rng *rand.Rand,
) ([]ExerciseQuestion, error) {
	windows, err := buildScaleWindows(cfg, instrument, instance)
	if err != nil {
		return nil, err
	}
	if len(windows) == 0 {
		return nil, fmt.Errorf("%w: no scale notes exist in the selected range", domain.ErrInvalidInput)
	}

	questions := make([]ExerciseQuestion, cfg.QuestionCount)
	prevIdx := -1
	scaleLabel := fmt.Sprintf("%s %s", instance.Root.String(), instance.Definition.Name)
	for i := range cfg.QuestionCount {
		idx := pickIndexAvoidingPrev(len(windows), prevIdx, rng)
		prevIdx = idx
		w := windows[idx]
		questions[i] = ExerciseQuestion{
			Index:       i,
			Category:    CategoryScaleID,
			PromptText:  fmt.Sprintf("Identify all notes of %s in the highlighted area (Strings %d–%d, Frets %d–%d).", scaleLabel, w.stringRange.Min, w.stringRange.Max, w.fretRange.Min, w.fretRange.Max),
			StringRange: w.stringRange,
			FretRange:   w.fretRange,
			Expected:    ExerciseAnswer{Locations: slices.Clone(w.locs)},
		}
	}

	return questions, nil
}

func buildScaleWindows(cfg ExerciseConfig, instrument music.InstrumentConfig, instance music.ScaleInstance) ([]scaleWindow, error) {
	fretSpan := cfg.FretRange.Max - cfg.FretRange.Min + 1
	strSpan := cfg.StringRange.Max - cfg.StringRange.Min + 1

	var (
		candidates []scaleWindow
		err        error
	)
	if fretSpan > maxScaleWindowFrets {
		candidates, err = buildFretSubWindows(cfg, instrument, instance)
	} else if strSpan >= minScaleWindowStrings {
		candidates, err = buildStringSubWindows(cfg, instrument, instance)
	}
	if err != nil {
		return nil, err
	}

	if len(candidates) == 0 {
		w, wErr := newScaleWindow(instrument, instance, cfg.StringRange, cfg.FretRange)
		if wErr != nil {
			return nil, wErr
		}
		if len(w.locs) > 0 {
			candidates = append(candidates, w)
		}
	}

	return candidates, nil
}

func buildFretSubWindows(cfg ExerciseConfig, instrument music.InstrumentConfig, instance music.ScaleInstance) ([]scaleWindow, error) {
	var candidates []scaleWindow
	for width := minScaleWindowFrets; width <= maxScaleWindowFrets; width++ {
		for minF := cfg.FretRange.Min; minF+width-1 <= cfg.FretRange.Max; minF++ {
			fr := music.FretRange{Min: minF, Max: minF + width - 1}
			w, err := newScaleWindow(instrument, instance, cfg.StringRange, fr)
			if err != nil {
				return nil, err
			}
			if len(w.locs) > 0 {
				candidates = append(candidates, w)
			}
		}
	}
	return candidates, nil
}

func buildStringSubWindows(cfg ExerciseConfig, instrument music.InstrumentConfig, instance music.ScaleInstance) ([]scaleWindow, error) {
	var candidates []scaleWindow
	maxWidth := min(maxScaleWindowStrings, cfg.StringRange.Max-cfg.StringRange.Min+1)
	for width := minScaleWindowStrings; width <= maxWidth; width++ {
		for minS := cfg.StringRange.Min; minS+width-1 <= cfg.StringRange.Max; minS++ {
			sr := music.StringRange{Min: minS, Max: minS + width - 1}
			w, err := newScaleWindow(instrument, instance, sr, cfg.FretRange)
			if err != nil {
				return nil, err
			}
			if len(w.locs) > 0 {
				candidates = append(candidates, w)
			}
		}
	}
	return candidates, nil
}

func newScaleWindow(instrument music.InstrumentConfig, instance music.ScaleInstance, sr music.StringRange, fr music.FretRange) (scaleWindow, error) {
	var locs []music.FretLocation
	for s := sr.Max; s >= sr.Min; s-- {
		for f := fr.Min; f <= fr.Max; f++ {
			loc := music.FretLocation{StringNumber: s, Fret: f}
			midi, err := music.PitchAt(instrument.Tuning, loc)
			if err != nil {
				return scaleWindow{}, err
			}
			if instance.ContainsPitchClass(midi.PitchClass()) {
				locs = append(locs, loc)
			}
		}
	}
	sortLocationsLowToHigh(locs)

	return scaleWindow{stringRange: sr, fretRange: fr, locs: locs}, nil
}

func generateDegreeIDQuestions(
	cfg ExerciseConfig,
	instrument music.InstrumentConfig,
	instance music.ScaleInstance,
	rng *rand.Rand,
) ([]ExerciseQuestion, error) {
	type candidate struct {
		degreeLabel string
		locs        []music.FretLocation
	}

	candidates := make([]candidate, 0, len(instance.Notes))
	for _, note := range instance.Notes {
		locs := filterLocationsInRange(music.LocationsForPitchClass(instrument, note.PitchClass), cfg.StringRange, cfg.FretRange)
		if len(locs) == 0 {
			continue
		}
		sortLocationsLowToHigh(locs)
		candidates = append(candidates, candidate{
			degreeLabel: note.Degree.Label,
			locs:        locs,
		})
	}
	if len(candidates) == 0 {
		return nil, fmt.Errorf("%w: no scale degrees exist in the selected range", domain.ErrInvalidInput)
	}

	questions := make([]ExerciseQuestion, cfg.QuestionCount)
	prevIdx := -1
	scaleLabel := fmt.Sprintf("%s %s", instance.Root.String(), instance.Definition.Name)
	for i := range cfg.QuestionCount {
		idx := pickIndexAvoidingPrev(len(candidates), prevIdx, rng)
		prevIdx = idx
		c := candidates[idx]
		questions[i] = ExerciseQuestion{
			Index:             i,
			Category:          CategoryDegreeID,
			PromptText:        fmt.Sprintf("Find every %s of %s in the highlighted range.", c.degreeLabel, scaleLabel),
			TargetDegreeLabel: c.degreeLabel,
			StringRange:       cfg.StringRange,
			FretRange:         cfg.FretRange,
			Expected:          ExerciseAnswer{Locations: slices.Clone(c.locs)},
		}
	}

	return questions, nil
}

func pickIndexAvoidingPrev(poolSize, prevIdx int, rng *rand.Rand) int {
	if poolSize <= 1 {
		return 0
	}
	idx := rng.IntN(poolSize)
	if idx == prevIdx {
		idx = (idx + 1 + rng.IntN(poolSize-1)) % poolSize
	}

	return idx
}

func filterLocationsInRange(locs []music.FretLocation, sr music.StringRange, fr music.FretRange) []music.FretLocation {
	out := make([]music.FretLocation, 0, len(locs))
	for _, loc := range locs {
		if loc.StringNumber >= sr.Min && loc.StringNumber <= sr.Max && loc.Fret >= fr.Min && loc.Fret <= fr.Max {
			out = append(out, loc)
		}
	}

	return out
}

func sortLocationsLowToHigh(locs []music.FretLocation) {
	slices.SortFunc(locs, func(a, b music.FretLocation) int {
		if a.StringNumber != b.StringNumber {
			return b.StringNumber - a.StringNumber
		}
		return a.Fret - b.Fret
	})
}
