package music

import (
	"fmt"
	"fretless/internal/domain"
	"slices"
)

const (
	scaleMinorPentatonic = "minor_pentatonic"
	scaleMajorPentatonic = "major_pentatonic"
	scaleMinorBlues      = "minor_blues"
	scaleMajorBlues      = "major_blues"
)

type pentatonic5PosStrategy struct{}

func (pentatonic5PosStrategy) System() TeachingSystem {
	return TeachingSystem{
		ID:                 "pentatonic_5pos",
		Name:               "5-Position Pentatonic",
		Description:        "Five interlocking two-notes-per-string boxes covering pentatonic and blues scales.",
		CompatibleScaleIDs: []string{scaleMinorPentatonic, scaleMajorPentatonic, scaleMinorBlues, scaleMajorBlues},
	}
}

func (s pentatonic5PosStrategy) Supports(scale ScaleDefinition, tuning Tuning) bool {
	if !hasStandardSixStringIntervals(tuning) {
		return false
	}
	return slices.Contains(s.System().CompatibleScaleIDs, scale.ID)
}

func (s pentatonic5PosStrategy) Generate(instance ScaleInstance, instrument InstrumentConfig) ([]ScalePosition, error) {
	if err := instrument.Validate(); err != nil {
		return nil, err
	}
	if !s.Supports(instance.Definition, instrument.Tuning) {
		return nil, fmt.Errorf("%w: %s does not support %s on %s", domain.ErrIncompatibleStrategy, s.System().ID, instance.Definition.ID, instrument.Tuning.ID)
	}

	pentSet, bluePC, hasBlue := extractPentatonicSkeleton(instance)
	strings := instrument.Tuning.orderedStringsLowToHigh()
	rootLowFret := lowestFretForPC(strings[0].OpenPitch, instance.rootPitchClass())
	startMIDI := int(strings[0].OpenPitch) + rootLowFret

	positions := make([]ScalePosition, 5)
	for posIdx := range 5 {
		locs := buildTwoNPSLocations(strings, startMIDI, pentSet)
		locs = normalizeLocationsToNeck(locs, instrument.FretCount)

		if hasBlue {
			locs = addBlueNotesToBox(strings, locs, bluePC, instrument.FretCount)
			locs = normalizeLocationsToNeck(locs, instrument.FretCount)
		}

		sortLocationsLowToHigh(locs)
		fretRange := fretRangeFromLocations(locs)
		positions[posIdx] = ScalePosition{
			Index:          posIdx + 1,
			Label:          fmt.Sprintf("Position %d", posIdx+1),
			FretRange:      fretRange,
			OctaveVariants: computeOctaveVariants(fretRange, instrument.FretCount),
			Locations:      locs,
		}

		startMIDI = nextPitchInSet(startMIDI+1, pentSet)
	}

	return positions, nil
}

func extractPentatonicSkeleton(instance ScaleInstance) (pentSet map[PitchClass]bool, bluePC PitchClass, hasBlue bool) {
	pentSet = make(map[PitchClass]bool, 5)
	for _, n := range instance.Notes {
		if (instance.Definition.ID == scaleMinorBlues && n.Degree.Label == "b5") ||
			(instance.Definition.ID == scaleMajorBlues && n.Degree.Label == "b3") {
			bluePC = n.PitchClass
			hasBlue = true
			continue
		}
		pentSet[n.PitchClass] = true
	}

	return pentSet, bluePC, hasBlue
}

func buildTwoNPSLocations(strings []StringSpec, startMIDI int, pcSet map[PitchClass]bool) []FretLocation {
	locs := make([]FretLocation, 0, len(strings)*2)
	prevLast := startMIDI - 1

	for _, spec := range strings {
		searchStart := max(prevLast+1, int(spec.OpenPitch))
		first := nextPitchInSet(searchStart, pcSet)
		second := nextPitchInSet(first+1, pcSet)

		locs = append(locs,
			FretLocation{StringNumber: spec.Number, Fret: first - int(spec.OpenPitch)},
			FretLocation{StringNumber: spec.Number, Fret: second - int(spec.OpenPitch)},
		)
		prevLast = second
	}

	return locs
}

func normalizeLocationsToNeck(locs []FretLocation, fretCount int) []FretLocation {
	fr := fretRangeFromLocations(locs)
	if fr.Max <= fretCount || fr.Min < semitonesPerOct {
		return locs
	}

	shifted := make([]FretLocation, len(locs))
	for i, loc := range locs {
		shifted[i] = FretLocation{StringNumber: loc.StringNumber, Fret: loc.Fret - semitonesPerOct}
	}

	return shifted
}

type stringPairSpan struct {
	spec    StringSpec
	minMIDI int
	maxMIDI int
}

func addBlueNotesToBox(strings []StringSpec, locs []FretLocation, bluePC PitchClass, fretCount int) []FretLocation {
	spans := make([]stringPairSpan, len(strings))
	for i, spec := range strings {
		lo, hi := 0, 0
		found := false
		for _, loc := range locs {
			if loc.StringNumber != spec.Number {
				continue
			}
			p := int(spec.OpenPitch) + loc.Fret
			if !found {
				lo, hi = p, p
				found = true
			} else {
				lo = min(lo, p)
				hi = max(hi, p)
			}
		}
		spans[i] = stringPairSpan{spec: spec, minMIDI: lo, maxMIDI: hi}
	}

	boxMin := spans[0].minMIDI
	boxMax := spans[len(spans)-1].maxMIDI
	boxFretRange := fretRangeFromLocations(locs)
	out := slices.Clone(locs)

	for midi := boxMin; midi <= boxMax; midi++ {
		if pitchClassFromInt(midi) != bluePC {
			continue
		}
		if loc, ok := chooseBlueNoteLocation(spans, midi, boxFretRange, fretCount); ok {
			out = append(out, loc)
		}
	}

	return out
}

func chooseBlueNoteLocation(spans []stringPairSpan, midi int, boxRange FretRange, fretCount int) (FretLocation, bool) {
	// Prefer placing the blue note strictly inside a string's existing two-note span.
	for _, sp := range spans {
		if midi > sp.minMIDI && midi < sp.maxMIDI {
			fret := midi - int(sp.spec.OpenPitch)
			if fret >= 0 && fret <= fretCount {
				return FretLocation{StringNumber: sp.spec.Number, Fret: fret}, true
			}
		}
	}

	// Otherwise place it on whichever adjacent string yields the tightest per-string fret span.
	for i := range len(spans) - 1 {
		lower := spans[i]
		upper := spans[i+1]
		if midi > lower.maxMIDI && midi < upper.minMIDI {
			return pickTightestAdjacent(lower, upper, midi, boxRange, fretCount)
		}
	}

	return FretLocation{}, false
}

func pickTightestAdjacent(lower, upper stringPairSpan, midi int, boxRange FretRange, fretCount int) (FretLocation, bool) {
	lowerFret := midi - int(lower.spec.OpenPitch)
	upperFret := midi - int(upper.spec.OpenPitch)
	lowerValid := lowerFret >= 0 && lowerFret <= fretCount
	upperValid := upperFret >= 0 && upperFret <= fretCount

	if !lowerValid && !upperValid {
		return FretLocation{}, false
	}
	if lowerValid && !upperValid {
		return FretLocation{StringNumber: lower.spec.Number, Fret: lowerFret}, true
	}
	if !lowerValid && upperValid {
		return FretLocation{StringNumber: upper.spec.Number, Fret: upperFret}, true
	}

	lowerSpan := max(lower.maxMIDI, midi) - min(lower.minMIDI, midi)
	upperSpan := max(upper.maxMIDI, midi) - min(upper.minMIDI, midi)
	if lowerSpan < upperSpan {
		return FretLocation{StringNumber: lower.spec.Number, Fret: lowerFret}, true
	}
	if upperSpan < lowerSpan {
		return FretLocation{StringNumber: upper.spec.Number, Fret: upperFret}, true
	}

	lowerBoxGrow := max(0, lowerFret-boxRange.Max) + max(0, boxRange.Min-lowerFret)
	upperBoxGrow := max(0, upperFret-boxRange.Max) + max(0, boxRange.Min-upperFret)
	if upperBoxGrow < lowerBoxGrow {
		return FretLocation{StringNumber: upper.spec.Number, Fret: upperFret}, true
	}

	return FretLocation{StringNumber: lower.spec.Number, Fret: lowerFret}, true
}
