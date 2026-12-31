package music

import (
	"fmt"
	"fretless/internal/domain"
)

// ViewMode controls whether the fretboard emphasizes a single position or the full neck.
type ViewMode string

// Supported fretboard viewing modes.
const (
	ViewModePosition ViewMode = "position"
	ViewModeFull     ViewMode = "full"
)

// LabelMode controls what text label is rendered on active fretboard note markers.
type LabelMode string

// Supported fretboard note label modes.
const (
	LabelModeNote   LabelMode = "note"
	LabelModeDegree LabelMode = "degree"
	LabelModeHidden LabelMode = "hidden"
)

// NoteState describes the visual role of a projected fretboard location.
type NoteState string

// Supported visual states for projected fretboard note markers.
const (
	NoteStateRoot     NoteState = "root"
	NoteStateScale    NoteState = "scale"
	NoteStateSelected NoteState = "selected"
	NoteStateDetected NoteState = "detected"
	NoteStateMuted    NoteState = "muted"
)

// ProjectedNote is a fretboard location enriched with sounding pitch, spelling, degree, and UI state.
type ProjectedNote struct {
	Location   FretLocation
	Pitch      MIDINote
	Spelled    SpelledNote
	Octave     int
	Frequency  FrequencyHz
	Degree     *ScaleDegree
	State      NoteState
	PositionID int
}

// ProjectionRequest describes the inputs required to compute a FretboardProjection.
type ProjectionRequest struct {
	Instance       ScaleInstance
	Instrument     InstrumentConfig
	Strategy       PositionStrategy
	ViewMode       ViewMode
	LabelMode      LabelMode
	ActivePosition int
	ReferenceA4Hz  float64
}

// FretboardProjection is the computed output consumed by Position View and Full Fretboard View.
type FretboardProjection struct {
	Scale              ScaleInstance
	Instrument         InstrumentConfig
	TeachingSystemID   string
	ViewMode           ViewMode
	LabelMode          LabelMode
	ActivePosition     int
	ViewportFocusRange FretRange
	Positions          []ScalePosition
	Notes              []ProjectedNote
}

func validateViewMode(vm ViewMode) error {
	switch vm {
	case ViewModePosition, ViewModeFull:
		return nil
	default:
		return fmt.Errorf("%w: invalid view mode %q", domain.ErrInvalidInput, vm)
	}
}

func validateLabelMode(lm LabelMode) error {
	switch lm {
	case LabelModeNote, LabelModeDegree, LabelModeHidden:
		return nil
	default:
		return fmt.Errorf("%w: invalid label mode %q", domain.ErrInvalidInput, lm)
	}
}

// ProjectFretboard computes a view-ready projection for Position View or Full Fretboard View.
func ProjectFretboard(req ProjectionRequest) (FretboardProjection, error) {
	if err := req.Instrument.Validate(); err != nil {
		return FretboardProjection{}, err
	}
	if err := validateViewMode(req.ViewMode); err != nil {
		return FretboardProjection{}, err
	}
	if err := validateLabelMode(req.LabelMode); err != nil {
		return FretboardProjection{}, err
	}

	refA4 := req.ReferenceA4Hz
	if refA4 == 0 {
		refA4 = DefaultReferenceA4Hz
	}
	if err := validateReferenceA4(refA4); err != nil {
		return FretboardProjection{}, err
	}

	positions, systemID, err := resolvePositions(req)
	if err != nil {
		return FretboardProjection{}, err
	}

	activePos, activeSet, focusRange, err := resolveActiveFocus(req, positions)
	if err != nil {
		return FretboardProjection{}, err
	}

	notes, err := buildProjectedNotes(req, refA4, activePos, activeSet)
	if err != nil {
		return FretboardProjection{}, err
	}

	return FretboardProjection{
		Scale:              req.Instance,
		Instrument:         req.Instrument,
		TeachingSystemID:   systemID,
		ViewMode:           req.ViewMode,
		LabelMode:          req.LabelMode,
		ActivePosition:     activePos,
		ViewportFocusRange: focusRange,
		Positions:          positions,
		Notes:              notes,
	}, nil
}

func resolvePositions(req ProjectionRequest) ([]ScalePosition, string, error) {
	if req.Strategy == nil {
		if req.ViewMode == ViewModePosition {
			return nil, "", fmt.Errorf("%w: position view requires a position strategy", domain.ErrInvalidInput)
		}
		return nil, "", nil
	}

	positions, err := req.Strategy.Generate(req.Instance, req.Instrument)
	if err != nil {
		return nil, "", err
	}

	return positions, req.Strategy.System().ID, nil
}

func resolveActiveFocus(req ProjectionRequest, positions []ScalePosition) (int, map[FretLocation]bool, FretRange, error) {
	fullRange := FretRange{Min: 0, Max: req.Instrument.FretCount}
	if len(positions) == 0 {
		return 0, nil, fullRange, nil
	}

	activePos := req.ActivePosition
	if activePos == 0 && req.ViewMode == ViewModePosition {
		activePos = 1
	}
	if activePos < 0 || activePos > len(positions) {
		return 0, nil, FretRange{}, fmt.Errorf("%w: active position %d out of range [1, %d]", domain.ErrInvalidInput, activePos, len(positions))
	}

	var activeSet map[FretLocation]bool
	focusRange := fullRange
	if activePos > 0 {
		pos := positions[activePos-1]
		activeSet = make(map[FretLocation]bool, len(pos.Locations))
		for _, loc := range pos.Locations {
			activeSet[loc] = true
		}
		if req.ViewMode == ViewModePosition {
			focusRange = FretRange{
				Min: max(0, pos.FretRange.Min-1),
				Max: min(req.Instrument.FretCount, pos.FretRange.Max+1),
			}
		}
	}

	return activePos, activeSet, focusRange, nil
}

func buildProjectedNotes(req ProjectionRequest, refA4 float64, activePos int, activeSet map[FretLocation]bool) ([]ProjectedNote, error) {
	strings := req.Instrument.Tuning.orderedStringsHighToLow()
	notes := make([]ProjectedNote, 0, len(strings)*(req.Instrument.FretCount+1))

	for _, spec := range strings {
		for fret := 0; fret <= req.Instrument.FretCount; fret++ {
			loc := FretLocation{StringNumber: spec.Number, Fret: fret}
			midi, err := PitchAt(req.Instrument.Tuning, loc)
			if err != nil {
				return nil, err
			}
			freq, err := MIDIToFreq(midi, refA4)
			if err != nil {
				return nil, err
			}

			pc := midi.PitchClass()
			note, ok := req.Instance.NoteOf(pc)
			if !ok {
				continue
			}

			deg := note.Degree
			state := NoteStateScale
			if deg.IsRoot {
				state = NoteStateRoot
			}
			posID := 0
			if activeSet[loc] {
				posID = activePos
			} else if req.ViewMode == ViewModePosition {
				state = NoteStateMuted
			}

			notes = append(notes, ProjectedNote{
				Location:   loc,
				Pitch:      midi,
				Spelled:    note.Spelled,
				Octave:     note.Spelled.SpelledOctave(midi),
				Frequency:  freq,
				Degree:     &deg,
				State:      state,
				PositionID: posID,
			})
		}
	}

	return notes, nil
}
