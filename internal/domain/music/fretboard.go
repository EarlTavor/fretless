package music

import (
	"fmt"
	"fretless/internal/domain"
	"slices"
)

// StringSpec describes one physical string using explicit 1-based numbering (1 = thinnest/highest).
type StringSpec struct {
	Number    int
	OpenPitch MIDINote
	Label     string
}

// Tuning defines a named instrument tuning across one or more strings.
type Tuning struct {
	ID      string
	Name    string
	Strings []StringSpec
}

// InstrumentConfig binds a Tuning to a physical fret count.
type InstrumentConfig struct {
	Tuning    Tuning
	FretCount int
}

// FretLocation identifies a physical string/fret coordinate (Fret 0 = open string).
type FretLocation struct {
	StringNumber int
	Fret         int
}

// FretRange represents an inclusive fret span [Min, Max].
type FretRange struct {
	Min int
	Max int
}

// StringRange represents an inclusive 1-based string span [Min, Max].
type StringRange struct {
	Min int
	Max int
}

// Validate checks that the fret range satisfies 0 <= Min <= Max <= fretCount.
func (r FretRange) Validate(fretCount int) error {
	if fretCount < 0 {
		return fmt.Errorf("%w: fret count %d must be >= 0", domain.ErrInvalidInput, fretCount)
	}
	if r.Min < 0 || r.Max > fretCount || r.Min > r.Max {
		return fmt.Errorf("%w: fret range [%d, %d] invalid for %d frets", domain.ErrInvalidInput, r.Min, r.Max, fretCount)
	}

	return nil
}

// Validate checks that the string range satisfies 1 <= Min <= Max <= stringCount.
func (r StringRange) Validate(stringCount int) error {
	if stringCount < 1 {
		return fmt.Errorf("%w: string count %d must be >= 1", domain.ErrInvalidInput, stringCount)
	}
	if r.Min < 1 || r.Max > stringCount || r.Min > r.Max {
		return fmt.Errorf("%w: string range [%d, %d] invalid for %d strings", domain.ErrInvalidInput, r.Min, r.Max, stringCount)
	}

	return nil
}

func cloneTuning(t Tuning) Tuning {
	t.Strings = slices.Clone(t.Strings)
	return t
}

func defaultTunings() []Tuning {
	return []Tuning{
		{
			ID:   "standard_6",
			Name: "Standard (E)",
			Strings: []StringSpec{
				{Number: 6, OpenPitch: 40, Label: "E"},
				{Number: 5, OpenPitch: 45, Label: "A"},
				{Number: 4, OpenPitch: 50, Label: "D"},
				{Number: 3, OpenPitch: 55, Label: "G"},
				{Number: 2, OpenPitch: 59, Label: "B"},
				{Number: 1, OpenPitch: 64, Label: "e"},
			},
		},
		{
			ID:   "drop_d",
			Name: "Drop D",
			Strings: []StringSpec{
				{Number: 6, OpenPitch: 38, Label: "D"},
				{Number: 5, OpenPitch: 45, Label: "A"},
				{Number: 4, OpenPitch: 50, Label: "D"},
				{Number: 3, OpenPitch: 55, Label: "G"},
				{Number: 2, OpenPitch: 59, Label: "B"},
				{Number: 1, OpenPitch: 64, Label: "e"},
			},
		},
		{
			ID:   "eb_standard",
			Name: "Eb Standard",
			Strings: []StringSpec{
				{Number: 6, OpenPitch: 39, Label: "Eb"},
				{Number: 5, OpenPitch: 44, Label: "Ab"},
				{Number: 4, OpenPitch: 49, Label: "Db"},
				{Number: 3, OpenPitch: 54, Label: "Gb"},
				{Number: 2, OpenPitch: 58, Label: "Bb"},
				{Number: 1, OpenPitch: 63, Label: "eb"},
			},
		},
		{
			ID:   "dadgad",
			Name: "DADGAD",
			Strings: []StringSpec{
				{Number: 6, OpenPitch: 38, Label: "D"},
				{Number: 5, OpenPitch: 45, Label: "A"},
				{Number: 4, OpenPitch: 50, Label: "D"},
				{Number: 3, OpenPitch: 55, Label: "G"},
				{Number: 2, OpenPitch: 57, Label: "A"},
				{Number: 1, OpenPitch: 62, Label: "d"},
			},
		},
	}
}

// Validate checks that the tuning contains valid unique 1-based string specs and open pitches.
func (t Tuning) Validate() error {
	if len(t.Strings) == 0 {
		return fmt.Errorf("%w: tuning must define at least one string", domain.ErrInvalidInput)
	}
	seen := make(map[int]bool, len(t.Strings))
	for _, s := range t.Strings {
		if s.Number < 1 || s.Number > len(t.Strings) {
			return fmt.Errorf("%w: string number %d out of range [1, %d]", domain.ErrInvalidInput, s.Number, len(t.Strings))
		}
		if seen[s.Number] {
			return fmt.Errorf("%w: duplicate string number %d", domain.ErrInvalidInput, s.Number)
		}
		if s.OpenPitch > maxMIDI {
			return fmt.Errorf("%w: open pitch %d out of MIDI range [0, 127]", domain.ErrInvalidInput, s.OpenPitch)
		}
		seen[s.Number] = true
	}

	return nil
}

// Validate checks that the instrument configuration has a valid tuning and fret count.
func (c InstrumentConfig) Validate() error {
	if err := c.Tuning.Validate(); err != nil {
		return err
	}
	if c.FretCount < MinFretCount || c.FretCount > MaxFretCount {
		return fmt.Errorf("%w: fret count %d out of range [%d, %d]", domain.ErrInvalidInput, c.FretCount, MinFretCount, MaxFretCount)
	}

	return nil
}

func (t Tuning) stringByNumber(num int) (StringSpec, bool) {
	for _, s := range t.Strings {
		if s.Number == num {
			return s, true
		}
	}

	return StringSpec{}, false
}

// orderedStringsLowToHigh returns a copy of strings ordered from highest StringNumber (thickest) to 1 (thinnest).
func (t Tuning) orderedStringsLowToHigh() []StringSpec {
	out := slices.Clone(t.Strings)
	slices.SortFunc(out, func(a, b StringSpec) int {
		return b.Number - a.Number
	})

	return out
}

// orderedStringsHighToLow returns a copy of strings ordered from 1 (thinnest) to highest StringNumber (thickest).
func (t Tuning) orderedStringsHighToLow() []StringSpec {
	out := slices.Clone(t.Strings)
	slices.SortFunc(out, func(a, b StringSpec) int {
		return a.Number - b.Number
	})

	return out
}

// PitchAt computes the sounding MIDI note at the given fretboard location.
func PitchAt(tuning Tuning, loc FretLocation) (MIDINote, error) {
	if loc.Fret < 0 {
		return 0, fmt.Errorf("%w: fret %d must be >= 0", domain.ErrInvalidInput, loc.Fret)
	}
	spec, ok := tuning.stringByNumber(loc.StringNumber)
	if !ok {
		return 0, fmt.Errorf("%w: string %d not present in tuning %q", domain.ErrInvalidInput, loc.StringNumber, tuning.ID)
	}
	midi := int(spec.OpenPitch) + loc.Fret
	if midi < minMIDI || midi > maxMIDI {
		return 0, fmt.Errorf("%w: resulting MIDI note %d out of range [0, 127]", domain.ErrInvalidInput, midi)
	}

	return MIDINote(midi), nil
}

// LocationsForPitch returns all valid (string, fret) locations sounding midi, ordered string 1..N.
func LocationsForPitch(instrument InstrumentConfig, midi MIDINote) []FretLocation {
	strings := instrument.Tuning.orderedStringsHighToLow()
	var out []FretLocation
	for _, s := range strings {
		fret := int(midi) - int(s.OpenPitch)
		if fret >= 0 && fret <= instrument.FretCount {
			out = append(out, FretLocation{
				StringNumber: s.Number,
				Fret:         fret,
			})
		}
	}

	return out
}

// LocationsForPitchClass returns all valid (string, fret) locations matching pc, ordered string 1..N then fret 0..FretCount.
func LocationsForPitchClass(instrument InstrumentConfig, pc PitchClass) []FretLocation {
	target := int(pc) % semitonesPerOct
	strings := instrument.Tuning.orderedStringsHighToLow()
	var out []FretLocation
	for _, s := range strings {
		openPC := int(s.OpenPitch) % semitonesPerOct
		for fret := 0; fret <= instrument.FretCount; fret++ {
			if (openPC+fret)%semitonesPerOct == target {
				out = append(out, FretLocation{
					StringNumber: s.Number,
					Fret:         fret,
				})
			}
		}
	}

	return out
}

// InlayFrets returns standard fretboard inlay marker frets up to fretCount.
func InlayFrets(fretCount int) []int {
	all := []int{3, 5, 7, 9, 12, 15, 17, 19, 21, 24}
	out := make([]int, 0, len(all))
	for _, f := range all {
		if f <= fretCount {
			out = append(out, f)
		}
	}

	return out
}

func hasStandardSixStringIntervals(tuning Tuning) bool {
	if len(tuning.Strings) != 6 {
		return false
	}
	ordered := tuning.orderedStringsLowToHigh()
	wantIntervals := [5]int{5, 5, 5, 4, 5}
	for i := range 5 {
		diff := int(ordered[i+1].OpenPitch) - int(ordered[i].OpenPitch)
		if diff != wantIntervals[i] {
			return false
		}
	}

	return true
}
