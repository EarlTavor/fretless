package practice

import (
	"fmt"
	"fretless/internal/domain"
	"fretless/internal/domain/music"
	"slices"
	"strings"
)

// EvaluateAnswer grades submitted against question and returns structured feedback.
func EvaluateAnswer(
	question ExerciseQuestion,
	submitted ExerciseAnswer,
	tuning music.Tuning,
	strictSpelling bool,
) (EvaluationResult, error) {
	switch question.Category {
	case CategoryNoteID:
		return evaluateNoteID(question, submitted, strictSpelling)
	case CategoryFindNote, CategoryScaleID, CategoryDegreeID:
		return evaluateLocations(question, submitted, tuning)
	default:
		return EvaluationResult{}, fmt.Errorf("%w: invalid exercise category %q", domain.ErrInvalidInput, question.Category)
	}
}

func evaluateNoteID(question ExerciseQuestion, submitted ExerciseAnswer, strictSpelling bool) (EvaluationResult, error) {
	if question.Expected.SpelledNote == nil {
		return EvaluationResult{}, fmt.Errorf("%w: question missing expected note", domain.ErrInvalidInput)
	}
	if submitted.SpelledNote == nil {
		return EvaluationResult{}, fmt.Errorf("%w: note answer is required", domain.ErrInvalidInput)
	}
	if err := submitted.SpelledNote.Validate(); err != nil {
		return EvaluationResult{}, err
	}

	expected := *question.Expected.SpelledNote
	got := *submitted.SpelledNote
	isCorrect := got.PitchClass() == expected.PitchClass()
	if strictSpelling {
		isCorrect = got.Letter == expected.Letter && got.Accidental == expected.Accidental
	}

	var explanation string
	switch {
	case isCorrect:
		explanation = fmt.Sprintf("Correct — that location is %s.", expected.String())
	case strictSpelling && got.PitchClass() == expected.PitchClass():
		explanation = fmt.Sprintf("Enharmonic mismatch — strict spelling requires %s, not %s.", expected.String(), got.String())
	default:
		explanation = fmt.Sprintf("Incorrect — expected %s, you answered %s.", expected.String(), got.String())
	}

	expectedCopy := expected
	return EvaluationResult{
		QuestionIndex: question.Index,
		IsCorrect:     isCorrect,
		Explanation:   explanation,
		Expected:      ExerciseAnswer{SpelledNote: &expectedCopy},
	}, nil
}

func evaluateLocations(question ExerciseQuestion, submitted ExerciseAnswer, tuning music.Tuning) (EvaluationResult, error) {
	expectedSet := make(map[music.FretLocation]bool, len(question.Expected.Locations))
	for _, loc := range question.Expected.Locations {
		expectedSet[loc] = true
	}

	submittedSet := make(map[music.FretLocation]bool, len(submitted.Locations))
	for _, loc := range submitted.Locations {
		if _, err := music.PitchAt(tuning, loc); err != nil {
			return EvaluationResult{}, err
		}
		submittedSet[loc] = true
	}

	matched := make([]music.FretLocation, 0, len(expectedSet))
	missed := make([]music.FretLocation, 0)
	for loc := range expectedSet {
		if submittedSet[loc] {
			matched = append(matched, loc)
		} else {
			missed = append(missed, loc)
		}
	}

	incorrect := make([]music.FretLocation, 0)
	for loc := range submittedSet {
		if !expectedSet[loc] {
			incorrect = append(incorrect, loc)
		}
	}

	sortLocationsLowToHigh(matched)
	sortLocationsLowToHigh(missed)
	sortLocationsLowToHigh(incorrect)

	isCorrect := len(missed) == 0 && len(incorrect) == 0
	return EvaluationResult{
		QuestionIndex:      question.Index,
		IsCorrect:          isCorrect,
		Explanation:        formatLocationExplanation(len(expectedSet), matched, missed, incorrect),
		Expected:           ExerciseAnswer{Locations: slices.Clone(question.Expected.Locations)},
		MatchedLocations:   matched,
		MissedLocations:    missed,
		IncorrectLocations: incorrect,
	}, nil
}

func formatLocationExplanation(totalExpected int, matched, missed, incorrect []music.FretLocation) string {
	if len(missed) == 0 && len(incorrect) == 0 {
		return fmt.Sprintf("Correct — found all %d of %d locations.", len(matched), totalExpected)
	}

	parts := make([]string, 0, 2)
	if len(missed) > 0 {
		parts = append(parts, fmt.Sprintf("missed %d (%s)", len(missed), formatLocationSummary(missed)))
	}
	if len(incorrect) > 0 {
		parts = append(parts, fmt.Sprintf("%d incorrect (%s)", len(incorrect), formatLocationSummary(incorrect)))
	}

	return fmt.Sprintf("Matched %d of %d — %s.", len(matched), totalExpected, strings.Join(parts, "; "))
}

func formatLocationSummary(locs []music.FretLocation) string {
	const maxShown = 3
	limit := min(len(locs), maxShown)
	labels := make([]string, limit)
	for i := range limit {
		if locs[i].Fret == 0 {
			labels[i] = fmt.Sprintf("open String %d", locs[i].StringNumber)
		} else {
			labels[i] = fmt.Sprintf("String %d, Fret %d", locs[i].StringNumber, locs[i].Fret)
		}
	}
	if len(locs) > maxShown {
		return fmt.Sprintf("%s, +%d more", strings.Join(labels, ", "), len(locs)-maxShown)
	}

	return strings.Join(labels, ", ")
}
