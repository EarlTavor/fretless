package music

import (
	"fmt"
	"fretless/internal/domain"
)

// IntervalQuality classifies an interval as perfect, minor, major, augmented, or diminished.
type IntervalQuality string

// Supported interval quality designations.
const (
	QualityPerfect    IntervalQuality = "P"
	QualityMinor      IntervalQuality = "m"
	QualityMajor      IntervalQuality = "M"
	QualityAugmented  IntervalQuality = "A"
	QualityDiminished IntervalQuality = "d"
)

// Interval describes both chromatic semitone distance and generic diatonic letter distance.
type Interval struct {
	Semitones   int
	GenericStep int
	Quality     IntervalQuality
	Symbol      string
}

// ScaleDegree represents a functional degree relative to a scale root.
type ScaleDegree struct {
	Interval Interval
	Label    string
	IsRoot   bool
}

func newScaleDegree(semitones, genericStep int, quality IntervalQuality, symbol string) ScaleDegree {
	return ScaleDegree{
		Interval: Interval{
			Semitones:   semitones,
			GenericStep: genericStep,
			Quality:     quality,
			Symbol:      symbol,
		},
		Label:  symbol,
		IsRoot: semitones == 0,
	}
}

func spellDegree(root SpelledNote, degree ScaleDegree) (SpelledNote, error) {
	if err := root.Validate(); err != nil {
		return SpelledNote{}, err
	}

	targetLetterIdx := (int(root.Letter) + degree.Interval.GenericStep) % diatonicLetters
	targetPC := (int(root.PitchClass()) + degree.Interval.Semitones) % semitonesPerOct
	natPC := naturalPitchClasses()[targetLetterIdx]

	rawDiff := (targetPC - natPC + semitonesPerOct) % semitonesPerOct
	if rawDiff > semitonesPerOct/2 {
		rawDiff -= semitonesPerOct
	}

	var letter Letter
	if targetLetterIdx >= 0 && targetLetterIdx < diatonicLetters {
		letter = Letter(targetLetterIdx)
	}
	note := SpelledNote{
		Letter:     letter,
		Accidental: Accidental(rawDiff),
	}
	if err := note.Validate(); err != nil {
		return SpelledNote{}, fmt.Errorf("%w: spelling %s from %s requires %d accidental offset", domain.ErrInvalidInput, degree.Label, root, rawDiff)
	}

	return note, nil
}
