package music

import (
	"fmt"
	"fretless/internal/domain"
)

type threeNPSStrategy struct{}

func (threeNPSStrategy) System() TeachingSystem {
	return TeachingSystem{
		ID:                 "3nps",
		Name:               "Three-Notes-Per-String",
		Description:        "Seven mode-indexed patterns placing strictly three consecutive scale notes on every string.",
		CompatibleScaleIDs: []string{scaleMajorScale, scaleNaturalMinor},
	}
}

func (threeNPSStrategy) Supports(scale ScaleDefinition, _ Tuning) bool {
	return len(scale.Degrees) == diatonicLetters
}

func (s threeNPSStrategy) Generate(instance ScaleInstance, instrument InstrumentConfig) ([]ScalePosition, error) {
	if err := instrument.Validate(); err != nil {
		return nil, err
	}
	if !s.Supports(instance.Definition, instrument.Tuning) {
		return nil, fmt.Errorf("%w: %s requires a 7-note scale", domain.ErrIncompatibleStrategy, s.System().ID)
	}

	pcSet := make(map[PitchClass]bool, len(instance.Notes))
	for _, n := range instance.Notes {
		pcSet[n.PitchClass] = true
	}

	modeNames := [diatonicLetters]string{"Ionian", "Dorian", "Phrygian", "Lydian", "Mixolydian", "Aeolian", "Locrian"}
	strings := instrument.Tuning.orderedStringsLowToHigh()
	positions := make([]ScalePosition, diatonicLetters)

	for i := range diatonicLetters {
		startPC := instance.Notes[i].PitchClass
		startFret := lowestFretForPC(strings[0].OpenPitch, startPC)
		startMIDI := int(strings[0].OpenPitch) + startFret
		locs, underflow := buildThreeNPSLocations(strings, startMIDI, pcSet)
		if underflow {
			shifted, shiftedUnderflow := buildThreeNPSLocations(strings, startMIDI+semitonesPerOct, pcSet)
			if !shiftedUnderflow && fretRangeFromLocations(shifted).Max <= instrument.FretCount {
				locs = shifted
			}
		}
		locs = normalizeLocationsToNeck(locs, instrument.FretCount)
		sortLocationsLowToHigh(locs)

		label := fmt.Sprintf("Pattern %d", i+1)
		if instance.Definition.ID == scaleMajorScale {
			label = fmt.Sprintf("Pattern %d (%s)", i+1, modeNames[i])
		}

		fretRange := fretRangeFromLocations(locs)
		positions[i] = ScalePosition{
			Index:          i + 1,
			Label:          label,
			FretRange:      fretRange,
			OctaveVariants: computeOctaveVariants(fretRange, instrument.FretCount),
			Locations:      locs,
		}
	}

	return positions, nil
}

func buildThreeNPSLocations(strings []StringSpec, startMIDI int, pcSet map[PitchClass]bool) ([]FretLocation, bool) {
	locs := make([]FretLocation, 0, len(strings)*3)
	prevLast := startMIDI - 1
	underflow := false

	for _, spec := range strings {
		if nextPitchInSet(prevLast+1, pcSet) < int(spec.OpenPitch) {
			underflow = true
		}
		// Clamp search to open pitch so wide tuning intervals (e.g., Drop D / DADGAD) never emit negative frets.
		searchStart := max(prevLast+1, int(spec.OpenPitch))
		n1 := nextPitchInSet(searchStart, pcSet)
		n2 := nextPitchInSet(n1+1, pcSet)
		n3 := nextPitchInSet(n2+1, pcSet)

		locs = append(locs,
			FretLocation{StringNumber: spec.Number, Fret: n1 - int(spec.OpenPitch)},
			FretLocation{StringNumber: spec.Number, Fret: n2 - int(spec.OpenPitch)},
			FretLocation{StringNumber: spec.Number, Fret: n3 - int(spec.OpenPitch)},
		)
		prevLast = n3
	}

	return locs, underflow
}
