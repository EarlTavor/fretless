package practice

import (
	"fmt"
	"fretless/internal/domain"
	"fretless/internal/domain/music"
)

const semitonesPerOctave = 12

// BuildPositionConnectionView validates adjacent position indices, aligns wraparound
// octave variants when canonical positions do not intersect, and classifies overlap.
func BuildPositionConnectionView(
	positions []music.ScalePosition,
	primaryIndex, adjacentIndex, fretCount int,
) (PositionConnectionView, error) {
	if len(positions) < 2 {
		return PositionConnectionView{}, fmt.Errorf("%w: at least two positions are required for connection view", domain.ErrInvalidInput)
	}
	if primaryIndex < 1 || primaryIndex > len(positions) {
		return PositionConnectionView{}, fmt.Errorf("%w: primary position %d out of range [1, %d]", domain.ErrInvalidInput, primaryIndex, len(positions))
	}
	if adjacentIndex < 1 || adjacentIndex > len(positions) {
		return PositionConnectionView{}, fmt.Errorf("%w: adjacent position %d out of range [1, %d]", domain.ErrInvalidInput, adjacentIndex, len(positions))
	}
	if !arePositionsAdjacent(primaryIndex, adjacentIndex, len(positions)) {
		return PositionConnectionView{}, fmt.Errorf("%w: positions %d and %d are not adjacent", domain.ErrInvalidInput, primaryIndex, adjacentIndex)
	}

	primary := positions[primaryIndex-1]
	adjacent := positions[adjacentIndex-1]
	conn := music.ConnectPositions(primary, adjacent)

	if len(conn.SharedLocations) == 0 {
		primary, adjacent, conn = alignOctaveOverlap(primary, adjacent, fretCount)
	}

	return PositionConnectionView{
		PrimaryPosition:  primary,
		AdjacentPosition: adjacent,
		Connection:       conn,
	}, nil
}

func arePositionsAdjacent(a, b, total int) bool {
	if a == b {
		return false
	}
	diff := a - b
	if diff == 1 || diff == -1 {
		return true
	}
	if total > 2 && ((a == 1 && b == total) || (a == total && b == 1)) {
		return true
	}

	return false
}

func alignOctaveOverlap(
	primary, adjacent music.ScalePosition,
	fretCount int,
) (alignedPrimary, alignedAdjacent music.ScalePosition, conn music.PositionConnection) {
	shifts := []struct {
		shiftPrimary bool
		delta        int
	}{
		{shiftPrimary: true, delta: -semitonesPerOctave},
		{shiftPrimary: true, delta: semitonesPerOctave},
		{shiftPrimary: false, delta: -semitonesPerOctave},
		{shiftPrimary: false, delta: semitonesPerOctave},
	}

	for _, attempt := range shifts {
		p := primary
		a := adjacent
		var ok bool
		if attempt.shiftPrimary {
			p, ok = shiftPositionByOctave(primary, attempt.delta, fretCount)
		} else {
			a, ok = shiftPositionByOctave(adjacent, attempt.delta, fretCount)
		}
		if !ok {
			continue
		}
		candidate := music.ConnectPositions(p, a)
		if len(candidate.SharedLocations) > 0 {
			return p, a, candidate
		}
	}

	return primary, adjacent, music.ConnectPositions(primary, adjacent)
}

func shiftPositionByOctave(pos music.ScalePosition, delta, fretCount int) (music.ScalePosition, bool) {
	newMin := pos.FretRange.Min + delta
	newMax := pos.FretRange.Max + delta
	if newMin < 0 || newMax > fretCount {
		return music.ScalePosition{}, false
	}

	shifted := make([]music.FretLocation, len(pos.Locations))
	for i, loc := range pos.Locations {
		fret := loc.Fret + delta
		if fret < 0 || fret > fretCount {
			return music.ScalePosition{}, false
		}
		shifted[i] = music.FretLocation{StringNumber: loc.StringNumber, Fret: fret}
	}

	return music.ScalePosition{
		Index:          pos.Index,
		Label:          pos.Label,
		FretRange:      music.FretRange{Min: newMin, Max: newMax},
		OctaveVariants: pos.OctaveVariants,
		Locations:      shifted,
	}, true
}
