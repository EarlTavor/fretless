package music

import (
	"fmt"
	"fretless/internal/domain"
	"slices"
)

const (
	scaleMajorScale   = "major_scale"
	scaleNaturalMinor = "natural_minor"
)

type cagedShapeSpec struct {
	label     string
	minOffset int
	maxOffset int
}

type cagedStrategy struct{}

func (cagedStrategy) System() TeachingSystem {
	return TeachingSystem{
		ID:                 "caged",
		Name:               "CAGED System",
		Description:        "Five chord-anchored fretboard shapes spanning major, natural minor, and pentatonic scales.",
		CompatibleScaleIDs: []string{scaleMajorScale, scaleNaturalMinor, scaleMajorPentatonic, scaleMinorPentatonic},
	}
}

func (s cagedStrategy) Supports(scale ScaleDefinition, tuning Tuning) bool {
	if !hasStandardSixStringIntervals(tuning) {
		return false
	}
	return slices.Contains(s.System().CompatibleScaleIDs, scale.ID)
}

func (s cagedStrategy) Generate(instance ScaleInstance, instrument InstrumentConfig) ([]ScalePosition, error) {
	if err := instrument.Validate(); err != nil {
		return nil, err
	}
	if !s.Supports(instance.Definition, instrument.Tuning) {
		return nil, fmt.Errorf("%w: %s does not support %s on %s", domain.ErrIncompatibleStrategy, s.System().ID, instance.Definition.ID, instrument.Tuning.ID)
	}

	strings := instrument.Tuning.orderedStringsLowToHigh()
	relMajorPC := instance.rootPitchClass()
	if instance.Definition.ID == scaleNaturalMinor || instance.Definition.ID == scaleMinorPentatonic {
		relMajorPC = PitchClass((int(relMajorPC) + 3) % semitonesPerOct)
	}
	r6 := lowestFretForPC(strings[0].OpenPitch, relMajorPC)

	shapes := []cagedShapeSpec{
		{label: "C Shape", minOffset: -8, maxOffset: -5},
		{label: "A Shape", minOffset: -6, maxOffset: -3},
		{label: "G Shape", minOffset: -4, maxOffset: 0},
		{label: "E Shape", minOffset: -1, maxOffset: 2},
		{label: "D Shape", minOffset: 1, maxOffset: 5},
	}

	positions := make([]ScalePosition, len(shapes))
	for i, shape := range shapes {
		minFret := r6 + shape.minOffset
		maxFret := r6 + shape.maxOffset
		for minFret < 0 {
			minFret += semitonesPerOct
			maxFret += semitonesPerOct
		}
		for maxFret > instrument.FretCount && minFret >= semitonesPerOct {
			minFret -= semitonesPerOct
			maxFret -= semitonesPerOct
		}

		locs := collectScaleLocationsInFretWindow(strings, instance, minFret, maxFret, instrument.FretCount)
		sortLocationsLowToHigh(locs)
		fretRange := fretRangeFromLocations(locs)

		positions[i] = ScalePosition{
			Index:          i + 1,
			Label:          shape.label,
			FretRange:      fretRange,
			OctaveVariants: computeOctaveVariants(fretRange, instrument.FretCount),
			Locations:      locs,
		}
	}

	return positions, nil
}

func collectScaleLocationsInFretWindow(strings []StringSpec, instance ScaleInstance, minFret, maxFret, fretCount int) []FretLocation {
	clampedMin := max(0, minFret)
	clampedMax := min(fretCount, maxFret)
	var locs []FretLocation
	for _, spec := range strings {
		openPC := int(spec.OpenPitch) % semitonesPerOct
		for fret := clampedMin; fret <= clampedMax; fret++ {
			pc := pitchClassFromInt(openPC + fret)
			if instance.ContainsPitchClass(pc) {
				locs = append(locs, FretLocation{StringNumber: spec.Number, Fret: fret})
			}
		}
	}

	return locs
}
