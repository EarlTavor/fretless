package music

import (
	"fmt"
	"slices"
)

// ScaleCategory groups scale definitions by family.
type ScaleCategory string

// Supported scale categories.
const (
	CategoryPentatonic ScaleCategory = "pentatonic"
	CategoryMajorMinor ScaleCategory = "major_minor"
	CategoryBlues      ScaleCategory = "blues"
)

// ScaleDefinition is a root-independent, instrument-independent scale formula.
type ScaleDefinition struct {
	ID          string
	Name        string
	Category    ScaleCategory
	Degrees     []ScaleDegree
	StepPattern string
	Description string
}

// ScaleNote pairs a spelled note with its pitch class and functional degree in a scale instance.
type ScaleNote struct {
	Spelled    SpelledNote
	PitchClass PitchClass
	Degree     ScaleDegree
}

// ScaleInstance binds a ScaleDefinition to a concrete root SpelledNote.
type ScaleInstance struct {
	Definition ScaleDefinition
	Root       SpelledNote
	Notes      []ScaleNote
}

func cloneScaleDefinition(def ScaleDefinition) ScaleDefinition {
	def.Degrees = slices.Clone(def.Degrees)
	return def
}

func defaultScales() []ScaleDefinition {
	return []ScaleDefinition{
		{
			ID:          "minor_pentatonic",
			Name:        "Minor Pentatonic",
			Category:    CategoryPentatonic,
			StepPattern: "m3 - W - W - m3 - W",
			Description: "Five-note minor scale omitting the 2nd and 6th degrees.",
			Degrees: []ScaleDegree{
				newScaleDegree(0, 0, QualityPerfect, "1"),
				newScaleDegree(3, 2, QualityMinor, "b3"),
				newScaleDegree(5, 3, QualityPerfect, "4"),
				newScaleDegree(7, 4, QualityPerfect, "5"),
				newScaleDegree(10, 6, QualityMinor, "b7"),
			},
		},
		{
			ID:          "major_pentatonic",
			Name:        "Major Pentatonic",
			Category:    CategoryPentatonic,
			StepPattern: "W - W - m3 - W - m3",
			Description: "Five-note major scale omitting the 4th and 7th degrees.",
			Degrees: []ScaleDegree{
				newScaleDegree(0, 0, QualityPerfect, "1"),
				newScaleDegree(2, 1, QualityMajor, "2"),
				newScaleDegree(4, 2, QualityMajor, "3"),
				newScaleDegree(7, 4, QualityPerfect, "5"),
				newScaleDegree(9, 5, QualityMajor, "6"),
			},
		},
		{
			ID:          "major_scale",
			Name:        "Major Scale",
			Category:    CategoryMajorMinor,
			StepPattern: "W - W - H - W - W - W - H",
			Description: "Seven-note diatonic major (Ionian) scale.",
			Degrees: []ScaleDegree{
				newScaleDegree(0, 0, QualityPerfect, "1"),
				newScaleDegree(2, 1, QualityMajor, "2"),
				newScaleDegree(4, 2, QualityMajor, "3"),
				newScaleDegree(5, 3, QualityPerfect, "4"),
				newScaleDegree(7, 4, QualityPerfect, "5"),
				newScaleDegree(9, 5, QualityMajor, "6"),
				newScaleDegree(11, 6, QualityMajor, "7"),
			},
		},
		{
			ID:          "natural_minor",
			Name:        "Natural Minor",
			Category:    CategoryMajorMinor,
			StepPattern: "W - H - W - W - H - W - W",
			Description: "Seven-note diatonic minor (Aeolian) scale.",
			Degrees: []ScaleDegree{
				newScaleDegree(0, 0, QualityPerfect, "1"),
				newScaleDegree(2, 1, QualityMajor, "2"),
				newScaleDegree(3, 2, QualityMinor, "b3"),
				newScaleDegree(5, 3, QualityPerfect, "4"),
				newScaleDegree(7, 4, QualityPerfect, "5"),
				newScaleDegree(8, 5, QualityMinor, "b6"),
				newScaleDegree(10, 6, QualityMinor, "b7"),
			},
		},
		{
			ID:          "minor_blues",
			Name:        "Minor Blues",
			Category:    CategoryBlues,
			StepPattern: "m3 - W - H - H - m3 - W",
			Description: "Minor pentatonic with an added b5 blue note.",
			Degrees: []ScaleDegree{
				newScaleDegree(0, 0, QualityPerfect, "1"),
				newScaleDegree(3, 2, QualityMinor, "b3"),
				newScaleDegree(5, 3, QualityPerfect, "4"),
				newScaleDegree(6, 4, QualityDiminished, "b5"),
				newScaleDegree(7, 4, QualityPerfect, "5"),
				newScaleDegree(10, 6, QualityMinor, "b7"),
			},
		},
		{
			ID:          "major_blues",
			Name:        "Major Blues",
			Category:    CategoryBlues,
			StepPattern: "W - H - H - m3 - W - m3",
			Description: "Major pentatonic with an added b3 blue note.",
			Degrees: []ScaleDegree{
				newScaleDegree(0, 0, QualityPerfect, "1"),
				newScaleDegree(2, 1, QualityMajor, "2"),
				newScaleDegree(3, 2, QualityMinor, "b3"),
				newScaleDegree(4, 2, QualityMajor, "3"),
				newScaleDegree(7, 4, QualityPerfect, "5"),
				newScaleDegree(9, 5, QualityMajor, "6"),
			},
		},
	}
}

func instantiateScale(def ScaleDefinition, root SpelledNote) (ScaleInstance, error) {
	if err := root.Validate(); err != nil {
		return ScaleInstance{}, err
	}

	notes := make([]ScaleNote, len(def.Degrees))
	for i, deg := range def.Degrees {
		spelled, err := spellDegree(root, deg)
		if err != nil {
			return ScaleInstance{}, fmt.Errorf("spell degree %s for scale %s: %w", deg.Label, def.ID, err)
		}
		notes[i] = ScaleNote{
			Spelled:    spelled,
			PitchClass: spelled.PitchClass(),
			Degree:     deg,
		}
	}

	return ScaleInstance{
		Definition: cloneScaleDefinition(def),
		Root:       root,
		Notes:      notes,
	}, nil
}

// ContainsPitchClass reports whether the given pitch class belongs to the scale instance.
func (s ScaleInstance) ContainsPitchClass(pc PitchClass) bool {
	norm := pc % semitonesPerOct
	for _, n := range s.Notes {
		if n.PitchClass == norm {
			return true
		}
	}

	return false
}

// DegreeOf returns the functional scale degree matching the pitch class, if present.
func (s ScaleInstance) DegreeOf(pc PitchClass) (*ScaleDegree, bool) {
	norm := pc % semitonesPerOct
	for i := range s.Notes {
		if s.Notes[i].PitchClass == norm {
			deg := s.Notes[i].Degree
			return &deg, true
		}
	}

	return nil, false
}

// NoteOf returns the spelled ScaleNote matching the pitch class, if present.
func (s ScaleInstance) NoteOf(pc PitchClass) (*ScaleNote, bool) {
	norm := pc % semitonesPerOct
	for i := range s.Notes {
		if s.Notes[i].PitchClass == norm {
			note := s.Notes[i]
			return &note, true
		}
	}

	return nil, false
}

func (s ScaleInstance) rootPitchClass() PitchClass {
	return s.Root.PitchClass()
}
