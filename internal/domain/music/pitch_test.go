package music_test

import (
	"errors"
	"fretless/internal/domain"
	"fretless/internal/domain/music"
	"math"
	"testing"
)

func TestSpelledNote_PitchClassAndString(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		note   music.SpelledNote
		wantPC music.PitchClass
		wantS  string
	}{
		{name: "C natural", note: music.SpelledNote{Letter: music.LetterC, Accidental: 0}, wantPC: 0, wantS: "C"},
		{name: "C sharp", note: music.SpelledNote{Letter: music.LetterC, Accidental: 1}, wantPC: 1, wantS: "C#"},
		{name: "D flat", note: music.SpelledNote{Letter: music.LetterD, Accidental: -1}, wantPC: 1, wantS: "Db"},
		{name: "B sharp wraps to C", note: music.SpelledNote{Letter: music.LetterB, Accidental: 1}, wantPC: 0, wantS: "B#"},
		{name: "C flat wraps to B", note: music.SpelledNote{Letter: music.LetterC, Accidental: -1}, wantPC: 11, wantS: "Cb"},
		{name: "F double sharp", note: music.SpelledNote{Letter: music.LetterF, Accidental: 2}, wantPC: 7, wantS: "F##"},
		{name: "B double flat", note: music.SpelledNote{Letter: music.LetterB, Accidental: -2}, wantPC: 9, wantS: testNoteBbb},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.note.PitchClass(); got != tt.wantPC {
				t.Errorf("PitchClass() = %d, want %d", got, tt.wantPC)
			}

			if got := tt.note.String(); got != tt.wantS {
				t.Errorf("String() = %q, want %q", got, tt.wantS)
			}
		})
	}
}

func TestSpelledNote_Validate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		note    music.SpelledNote
		wantErr bool
	}{
		{name: "valid natural", note: music.SpelledNote{Letter: music.LetterA, Accidental: 0}, wantErr: false},
		{name: "valid double flat", note: music.SpelledNote{Letter: music.LetterE, Accidental: -2}, wantErr: false},
		{name: "valid double sharp", note: music.SpelledNote{Letter: music.LetterF, Accidental: 2}, wantErr: false},
		{name: "invalid letter", note: music.SpelledNote{Letter: 7, Accidental: 0}, wantErr: true},
		{name: "accidental too flat", note: music.SpelledNote{Letter: music.LetterC, Accidental: -3}, wantErr: true},
		{name: "accidental too sharp", note: music.SpelledNote{Letter: music.LetterC, Accidental: 3}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.note.Validate()
			if tt.wantErr && !errors.Is(err, domain.ErrInvalidInput) {
				t.Errorf("Validate() error = %v, want ErrInvalidInput", err)
			}
			if !tt.wantErr && err != nil {
				t.Errorf("Validate() unexpected error = %v", err)
			}
		})
	}
}

func TestSpelledNote_MIDIAndSpelledOctave(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		note        music.SpelledNote
		octave      int
		wantMIDI    music.MIDINote
		wantSpelled int
	}{
		{name: "low E2 guitar", note: music.SpelledNote{Letter: music.LetterE}, octave: 2, wantMIDI: 40, wantSpelled: 2},
		{name: "middle C4", note: music.SpelledNote{Letter: music.LetterC}, octave: 4, wantMIDI: 60, wantSpelled: 4},
		{name: "concert A4", note: music.SpelledNote{Letter: music.LetterA}, octave: 4, wantMIDI: 69, wantSpelled: 4},
		{name: "B sharp 3 enharmonic C4", note: music.SpelledNote{Letter: music.LetterB, Accidental: 1}, octave: 3, wantMIDI: 60, wantSpelled: 3},
		{name: "C flat 4 enharmonic B3", note: music.SpelledNote{Letter: music.LetterC, Accidental: -1}, octave: 4, wantMIDI: 59, wantSpelled: 4},
		{name: "B sharp -2 at MIDI 0 uses floor division", note: music.SpelledNote{Letter: music.LetterB, Accidental: 1}, octave: -2, wantMIDI: 0, wantSpelled: -2},
		{name: "B double sharp -2 at MIDI 1 uses floor division", note: music.SpelledNote{Letter: music.LetterB, Accidental: 2}, octave: -2, wantMIDI: 1, wantSpelled: -2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			gotMIDI, err := tt.note.MIDI(tt.octave)
			if err != nil {
				t.Fatalf("MIDI(%d) unexpected error: %v", tt.octave, err)
			}
			if gotMIDI != tt.wantMIDI {
				t.Errorf("MIDI(%d) = %d, want %d", tt.octave, gotMIDI, tt.wantMIDI)
			}

			if gotOct := tt.note.SpelledOctave(gotMIDI); gotOct != tt.wantSpelled {
				t.Errorf("SpelledOctave(%d) = %d, want %d", gotMIDI, gotOct, tt.wantSpelled)
			}
		})
	}

	t.Run("MIDI rejects out of range octave", func(t *testing.T) {
		t.Parallel()

		if _, err := (music.SpelledNote{Letter: music.LetterC}).MIDI(12); !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("MIDI(12) error = %v, want ErrInvalidInput", err)
		}
		if _, err := (music.SpelledNote{Letter: music.LetterC}).MIDI(-2); !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("MIDI(-2) error = %v, want ErrInvalidInput", err)
		}
	})
}

func assertPitchConversion(t *testing.T, midi music.MIDINote, refA4, wantFreq float64) {
	t.Helper()

	gotFreq, err := music.MIDIToFreq(midi, refA4)
	if err != nil {
		t.Fatalf("MIDIToFreq unexpected error: %v", err)
	}
	if math.Abs(float64(gotFreq)-wantFreq) > 0.01 {
		t.Errorf("MIDIToFreq(%d, %.1f) = %.4f, want %.2f (±0.01)", midi, refA4, gotFreq, wantFreq)
	}

	exact, nearest, cents, err := music.FreqToMIDI(gotFreq, refA4)
	if err != nil {
		t.Fatalf("FreqToMIDI unexpected error: %v", err)
	}
	if nearest != midi {
		t.Errorf("nearest = %d, want %d", nearest, midi)
	}
	if math.Abs(exact-float64(midi)) > 1e-6 {
		t.Errorf("exact = %f, want %d", exact, midi)
	}
	if math.Abs(cents) > 1e-4 {
		t.Errorf("cents = %f, want 0", cents)
	}
}

func TestMIDIToFreqAndFreqToMIDI(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		midi     music.MIDINote
		refA4    float64
		wantFreq float64
	}{
		{name: "A4 at 440Hz", midi: 69, refA4: 440.0, wantFreq: 440.0},
		{name: "E2 at 440Hz", midi: 40, refA4: 440.0, wantFreq: 82.41},
		{name: "E4 at 440Hz", midi: 64, refA4: 440.0, wantFreq: 329.63},
		{name: "A4 at 432Hz", midi: 69, refA4: 432.0, wantFreq: 432.0},
		{name: "E2 at 432Hz", midi: 40, refA4: 432.0, wantFreq: 80.91},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assertPitchConversion(t, tt.midi, tt.refA4, tt.wantFreq)
		})
	}
}

func TestCentsOffsetAndInvalidInputs(t *testing.T) {
	t.Parallel()

	t.Run("cents offset stays in [-50, 50] for nearest note", func(t *testing.T) {
		t.Parallel()

		slightlySharp := music.FrequencyHz(440.0 * math.Pow(2, 15.0/1200.0))
		_, nearest, cents, err := music.FreqToMIDI(slightlySharp, music.DefaultReferenceA4Hz)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if nearest != 69 {
			t.Errorf("nearest = %d, want 69", nearest)
		}
		if math.Abs(cents-15.0) > 1e-4 {
			t.Errorf("cents = %f, want 15.0", cents)
		}

		offset, err := music.CentsOffset(slightlySharp, 69, music.DefaultReferenceA4Hz)
		if err != nil {
			t.Fatalf("CentsOffset unexpected error: %v", err)
		}
		if math.Abs(offset-15.0) > 1e-4 {
			t.Errorf("CentsOffset = %f, want 15.0", offset)
		}
	})

	t.Run("rejects invalid inputs", func(t *testing.T) {
		t.Parallel()

		if _, err := music.MIDIToFreq(128, 440.0); !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("expected ErrInvalidInput for midi=128, got %v", err)
		}
		if _, err := music.MIDIToFreq(69, 0); !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("expected ErrInvalidInput for ref=0, got %v", err)
		}
		if _, err := music.MIDIToFreq(69, math.NaN()); !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("expected ErrInvalidInput for ref=NaN, got %v", err)
		}
		if _, _, _, err := music.FreqToMIDI(0, 440.0); !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("expected ErrInvalidInput for freq=0, got %v", err)
		}
		if _, _, _, err := music.FreqToMIDI(1, 440.0); !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("expected ErrInvalidInput for below-MIDI-0 freq, got %v", err)
		}
		if _, _, _, err := music.FreqToMIDI(20000, 440.0); !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("expected ErrInvalidInput for above-MIDI-127 freq, got %v", err)
		}
	})
}

func TestCanonicalRootKeysAndFormatPitchClass(t *testing.T) {
	t.Parallel()

	keys := music.CanonicalRootKeys()
	want := []string{"C", "Db", "D", "Eb", "E", "F", "F#", "G", "Ab", "A", "Bb", "B"}
	if len(keys) != len(want) {
		t.Fatalf("len(CanonicalRootKeys()) = %d, want %d", len(keys), len(want))
	}

	for i, w := range want {
		if keys[i].String() != w {
			t.Errorf("keys[%d] = %q, want %q", i, keys[i].String(), w)
		}
	}

	// Ensure defensive copy.
	keys[0] = music.SpelledNote{Letter: music.LetterB}
	if music.CanonicalRootKeys()[0].String() != "C" {
		t.Errorf("CanonicalRootKeys() must return a defensive copy")
	}

	tests := []struct {
		name string
		pc   music.PitchClass
		pref string
		want string
	}{
		{name: "pc1 sharp", pc: 1, pref: "sharp", want: "C#"},
		{name: "pc1 flat", pc: 1, pref: "flat", want: "Db"},
		{name: "pc1 auto", pc: 1, pref: "auto", want: "Db"},
		{name: "pc6 sharp", pc: 6, pref: "sharp", want: "F#"},
		{name: "pc6 flat", pc: 6, pref: "flat", want: "Gb"},
		{name: "pc6 auto", pc: 6, pref: "auto", want: "F#"},
		{name: "pc0 natural", pc: 0, pref: "flat", want: "C"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := music.FormatPitchClass(tt.pc, tt.pref); got != tt.want {
				t.Errorf("FormatPitchClass(%d, %q) = %q, want %q", tt.pc, tt.pref, got, tt.want)
			}
		})
	}
}

func TestParseSpelledNote(t *testing.T) {
	t.Parallel()

	valid := []struct {
		name string
		raw  string
		want music.SpelledNote
	}{
		{name: "natural A", raw: "A", want: music.SpelledNote{Letter: music.LetterA, Accidental: 0}},
		{name: "trimmed flat", raw: "  Db ", want: music.SpelledNote{Letter: music.LetterD, Accidental: -1}},
		{name: "sharp", raw: "F#", want: music.SpelledNote{Letter: music.LetterF, Accidental: 1}},
		{name: "double sharp", raw: "C##", want: music.SpelledNote{Letter: music.LetterC, Accidental: 2}},
		{name: "double flat", raw: testNoteBbb, want: music.SpelledNote{Letter: music.LetterB, Accidental: -2}},
	}

	for _, tt := range valid {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := music.ParseSpelledNote(tt.raw)
			if err != nil {
				t.Fatalf("ParseSpelledNote(%q) unexpected error: %v", tt.raw, err)
			}
			if got != tt.want {
				t.Errorf("ParseSpelledNote(%q) = %+v, want %+v", tt.raw, got, tt.want)
			}
		})
	}

	t.Run("round trips all canonical root keys", func(t *testing.T) {
		t.Parallel()

		for _, key := range music.CanonicalRootKeys() {
			got, err := music.ParseSpelledNote(key.String())
			if err != nil {
				t.Fatalf("ParseSpelledNote(%q) unexpected error: %v", key.String(), err)
			}
			if got != key {
				t.Errorf("round trip %q: got %+v, want %+v", key.String(), got, key)
			}
		}
	})

	invalid := []string{"", "   ", "a", "db", "H", "C###", "Bbbb", "Cb#", "A4", "Fb#"}
	for _, raw := range invalid {
		t.Run("invalid_"+raw, func(t *testing.T) {
			t.Parallel()

			_, err := music.ParseSpelledNote(raw)
			if !errors.Is(err, domain.ErrInvalidInput) {
				t.Errorf("ParseSpelledNote(%q) error = %v, want ErrInvalidInput", raw, err)
			}
		})
	}
}
