// Package music provides instrument-agnostic music theory, fretboard geometry,
// configurable position strategies, and fretboard projection rules.
package music

import (
	"fmt"
	"fretless/internal/domain"
	"math"
	"slices"
	"strings"
)

const (
	// DefaultReferenceA4Hz is the ISO 16 concert tuning reference frequency.
	DefaultReferenceA4Hz = 440.0
	// MinFretCount is the minimum supported fretboard fret count.
	MinFretCount = 12
	// MaxFretCount is the maximum supported fretboard fret count.
	MaxFretCount = 24
	// DefaultFretCount is the default fretboard fret count.
	DefaultFretCount = 22

	minMIDI          = 0
	maxMIDI          = 127
	semitonesPerOct  = 12
	diatonicLetters  = 7
	minAccidental    = -2
	maxAccidental    = 2
	midiA4           = 69
	centsPerSemitone = 100.0

	accidentalPrefAuto  = "auto"
	accidentalPrefSharp = "sharp"
	accidentalPrefFlat  = "flat"
)

// PitchClass represents a chromatic tone modulo octave (0=C .. 11=B).
type PitchClass uint8

// Letter represents a diatonic note letter (0=C .. 6=B).
type Letter uint8

// Diatonic note letters ordered C through B.
const (
	LetterC Letter = iota
	LetterD
	LetterE
	LetterF
	LetterG
	LetterA
	LetterB
)

// Accidental represents a semitone alteration offset (-2=bb .. +2=##).
type Accidental int8

// MIDINote represents an absolute sounding pitch in 12-TET (0..127).
type MIDINote uint8

// PitchClass returns the pitch class (0..11) for the MIDI note.
func (m MIDINote) PitchClass() PitchClass {
	return PitchClass(m % semitonesPerOct)
}

func pitchClassFromInt(v int) PitchClass {
	mod := ((v % semitonesPerOct) + semitonesPerOct) % semitonesPerOct
	return PitchClass(mod)
}

// FrequencyHz represents a pitch frequency in Hertz.
type FrequencyHz float64

// SpelledNote pairs a diatonic Letter with an Accidental offset.
type SpelledNote struct {
	Letter     Letter
	Accidental Accidental
}

func naturalPitchClasses() [diatonicLetters]int {
	return [diatonicLetters]int{0, 2, 4, 5, 7, 9, 11}
}

func letterNames() [diatonicLetters]string {
	return [diatonicLetters]string{"C", "D", "E", "F", "G", "A", "B"}
}

func canonicalRootKeysList() []SpelledNote {
	return []SpelledNote{
		{Letter: LetterC, Accidental: 0},
		{Letter: LetterD, Accidental: -1},
		{Letter: LetterD, Accidental: 0},
		{Letter: LetterE, Accidental: -1},
		{Letter: LetterE, Accidental: 0},
		{Letter: LetterF, Accidental: 0},
		{Letter: LetterF, Accidental: 1},
		{Letter: LetterG, Accidental: 0},
		{Letter: LetterA, Accidental: -1},
		{Letter: LetterA, Accidental: 0},
		{Letter: LetterB, Accidental: -1},
		{Letter: LetterB, Accidental: 0},
	}
}

// CanonicalRootKeys returns a copy of the 12 canonical chromatic root keys.
func CanonicalRootKeys() []SpelledNote {
	return slices.Clone(canonicalRootKeysList())
}

// ParseSpelledNote parses an ASCII note name (e.g., "A", "Db", "F#", "C##", "Bbb") into a SpelledNote.
func ParseSpelledNote(raw string) (SpelledNote, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return SpelledNote{}, fmt.Errorf("%w: invalid note name %q", domain.ErrInvalidInput, raw)
	}

	letter, ok := parseLetter(trimmed[0])
	if !ok {
		return SpelledNote{}, fmt.Errorf("%w: invalid note name %q", domain.ErrInvalidInput, raw)
	}

	acc, ok := parseAccidentalSuffix(trimmed[1:])
	if !ok {
		return SpelledNote{}, fmt.Errorf("%w: invalid note name %q", domain.ErrInvalidInput, raw)
	}

	return SpelledNote{Letter: letter, Accidental: acc}, nil
}

func parseLetter(b byte) (Letter, bool) {
	switch b {
	case 'C':
		return LetterC, true
	case 'D':
		return LetterD, true
	case 'E':
		return LetterE, true
	case 'F':
		return LetterF, true
	case 'G':
		return LetterG, true
	case 'A':
		return LetterA, true
	case 'B':
		return LetterB, true
	default:
		return 0, false
	}
}

func parseAccidentalSuffix(suffix string) (Accidental, bool) {
	switch suffix {
	case "":
		return 0, true
	case "#":
		return 1, true
	case "##":
		return 2, true
	case "b":
		return -1, true
	case "bb":
		return -2, true
	default:
		return 0, false
	}
}

// Validate checks whether the note's letter and accidental are within supported bounds.
func (n SpelledNote) Validate() error {
	if int(n.Letter) >= diatonicLetters {
		return fmt.Errorf("%w: letter %d out of range", domain.ErrInvalidInput, n.Letter)
	}
	if n.Accidental < minAccidental || n.Accidental > maxAccidental {
		return fmt.Errorf("%w: accidental %d out of range", domain.ErrInvalidInput, n.Accidental)
	}

	return nil
}

// PitchClass returns the pitch class (0..11) for the spelled note.
func (n SpelledNote) PitchClass() PitchClass {
	if int(n.Letter) >= diatonicLetters {
		return 0
	}
	nat := naturalPitchClasses()[n.Letter]
	pc := ((nat+int(n.Accidental))%semitonesPerOct + semitonesPerOct) % semitonesPerOct

	return PitchClass(pc)
}

// String formats the spelled note using ASCII accidental notation.
func (n SpelledNote) String() string {
	if int(n.Letter) >= diatonicLetters {
		return ""
	}
	base := letterNames()[n.Letter]
	switch n.Accidental {
	case -2:
		return base + "bb"
	case -1:
		return base + "b"
	case 0:
		return base
	case 1:
		return base + "#"
	case 2:
		return base + "##"
	default:
		return base
	}
}

// MIDI converts the spelled note at the given Scientific Pitch Notation octave into a sounding MIDI note.
func (n SpelledNote) MIDI(octave int) (MIDINote, error) {
	if err := n.Validate(); err != nil {
		return 0, err
	}
	nat := naturalPitchClasses()[n.Letter]
	midi := (octave+1)*semitonesPerOct + nat + int(n.Accidental)
	if midi < minMIDI || midi > maxMIDI {
		return 0, fmt.Errorf("%w: MIDI note %d out of range [0, 127]", domain.ErrInvalidInput, midi)
	}

	return MIDINote(midi), nil
}

// SpelledOctave returns the displayed SPN octave for a sounding MIDI note paired with this spelling.
func (n SpelledNote) SpelledOctave(midi MIDINote) int {
	diff := int(midi) - int(n.Accidental)
	if diff < 0 {
		return (diff-(semitonesPerOct-1))/semitonesPerOct - 1
	}

	return diff/semitonesPerOct - 1
}

// FormatPitchClass formats a pitch class according to the accidental preference ("auto", "sharp", or "flat").
func FormatPitchClass(pc PitchClass, preferredAccidental string) string {
	norm := int(pc) % semitonesPerOct
	switch preferredAccidental {
	case accidentalPrefSharp:
		return [semitonesPerOct]string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}[norm]
	case accidentalPrefFlat:
		return [semitonesPerOct]string{"C", "Db", "D", "Eb", "E", "F", "Gb", "G", "Ab", "A", "Bb", "B"}[norm]
	case accidentalPrefAuto:
		fallthrough
	default:
		return canonicalRootKeysList()[norm].String()
	}
}

func validateReferenceA4(referenceA4Hz float64) error {
	if math.IsNaN(referenceA4Hz) || math.IsInf(referenceA4Hz, 0) || referenceA4Hz <= 0 {
		return fmt.Errorf("%w: reference A4 frequency must be finite and > 0", domain.ErrInvalidInput)
	}

	return nil
}

// MIDIToFreq converts a MIDI note number to frequency in Hz using 12-TET and referenceA4Hz.
func MIDIToFreq(midi MIDINote, referenceA4Hz float64) (FrequencyHz, error) {
	if midi > maxMIDI {
		return 0, fmt.Errorf("%w: MIDI note %d out of range [0, 127]", domain.ErrInvalidInput, midi)
	}
	if err := validateReferenceA4(referenceA4Hz); err != nil {
		return 0, err
	}

	freq := referenceA4Hz * math.Pow(2.0, float64(int(midi)-midiA4)/semitonesPerOct)

	return FrequencyHz(freq), nil
}

// FreqToMIDI converts a frequency in Hz to exact fractional MIDI, nearest MIDI note, and cents offset.
func FreqToMIDI(freq FrequencyHz, referenceA4Hz float64) (exactMIDI float64, nearest MIDINote, cents float64, err error) {
	f := float64(freq)
	if math.IsNaN(f) || math.IsInf(f, 0) || f <= 0 {
		return 0, 0, 0, fmt.Errorf("%w: frequency must be finite and > 0", domain.ErrInvalidInput)
	}
	if err = validateReferenceA4(referenceA4Hz); err != nil {
		return 0, 0, 0, err
	}

	exactMIDI = float64(midiA4) + semitonesPerOct*math.Log2(f/referenceA4Hz)
	rounded := math.Round(exactMIDI)
	if rounded < minMIDI || rounded > maxMIDI {
		return 0, 0, 0, fmt.Errorf("%w: frequency %.2f Hz maps outside MIDI range [0, 127]", domain.ErrInvalidInput, f)
	}

	nearest = MIDINote(rounded)
	cents = (exactMIDI - rounded) * centsPerSemitone

	return exactMIDI, nearest, cents, nil
}

// CentsOffset computes the signed deviation in cents of freq relative to target MIDI pitch.
func CentsOffset(freq FrequencyHz, target MIDINote, referenceA4Hz float64) (float64, error) {
	targetFreq, err := MIDIToFreq(target, referenceA4Hz)
	if err != nil {
		return 0, err
	}
	f := float64(freq)
	if math.IsNaN(f) || math.IsInf(f, 0) || f <= 0 {
		return 0, fmt.Errorf("%w: frequency must be finite and > 0", domain.ErrInvalidInput)
	}

	return semitonesPerOct * centsPerSemitone * math.Log2(f/float64(targetFreq)), nil
}
