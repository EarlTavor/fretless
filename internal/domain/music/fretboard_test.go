package music_test

import (
	"errors"
	"fretless/internal/domain"
	"fretless/internal/domain/music"
	"slices"
	"testing"
)

func TestTuningCatalog_FourSixStringTunings(t *testing.T) {
	t.Parallel()

	catalog := music.NewDefaultCatalog()
	tunings := catalog.ListTunings()

	want := map[string][]music.MIDINote{
		testTuningStandard6: {40, 45, 50, 55, 59, 64},
		testTuningDropD:     {38, 45, 50, 55, 59, 64},
		"eb_standard":       {39, 44, 49, 54, 58, 63},
		testTuningDADGAD:    {38, 45, 50, 55, 57, 62},
	}

	if len(tunings) != len(want) {
		t.Fatalf("len(ListTunings()) = %d, want %d", len(tunings), len(want))
	}

	for id, wantMIDIs := range want {
		t.Run(id, func(t *testing.T) {
			t.Parallel()

			if !catalog.HasTuning(id) {
				t.Fatalf("HasTuning(%q) = false, want true", id)
			}
			tuning, err := catalog.GetTuning(id)
			if err != nil {
				t.Fatalf("GetTuning(%q) error: %v", id, err)
			}
			if len(tuning.Strings) != 6 {
				t.Fatalf("len(Strings) = %d, want 6", len(tuning.Strings))
			}

			byNum := make(map[int]music.MIDINote, 6)
			for _, s := range tuning.Strings {
				byNum[s.Number] = s.OpenPitch
			}
			for i, wantMIDI := range wantMIDIs {
				strNum := 6 - i
				if got := byNum[strNum]; got != wantMIDI {
					t.Errorf("string %d open pitch = %d, want %d", strNum, got, wantMIDI)
				}
			}
		})
	}

	t.Run("unknown tuning", func(t *testing.T) {
		t.Parallel()

		if catalog.HasTuning("banjo_5") {
			t.Errorf("HasTuning(banjo_5) = true, want false")
		}
		if _, err := catalog.GetTuning("banjo_5"); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("GetTuning(banjo_5) error = %v, want ErrNotFound", err)
		}
	})
}

func TestPitchAt(t *testing.T) {
	t.Parallel()

	catalog := music.NewDefaultCatalog()
	std, err := catalog.GetTuning("standard_6")
	if err != nil {
		t.Fatalf("GetTuning(standard_6): %v", err)
	}
	dropD, err := catalog.GetTuning("drop_d")
	if err != nil {
		t.Fatalf("GetTuning(drop_d): %v", err)
	}

	p, err := music.PitchAt(std, music.FretLocation{StringNumber: 6, Fret: 0})
	if err != nil || p != 40 {
		t.Errorf("PitchAt(std, 6, 0) = (%d, %v), want (40, nil)", p, err)
	}

	pDrop, err := music.PitchAt(dropD, music.FretLocation{StringNumber: 6, Fret: 7})
	if err != nil || pDrop != 45 {
		t.Errorf("PitchAt(dropD, 6, 7) = (%d, %v), want (45, nil)", pDrop, err)
	}

	if _, err := music.PitchAt(std, music.FretLocation{StringNumber: 7, Fret: 0}); !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput for string 7, got %v", err)
	}
	if _, err := music.PitchAt(std, music.FretLocation{StringNumber: 6, Fret: -1}); !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput for fret -1, got %v", err)
	}
}

func TestLocationsForPitchAndPitchClass(t *testing.T) {
	t.Parallel()

	catalog := music.NewDefaultCatalog()
	std, err := catalog.GetTuning("standard_6")
	if err != nil {
		t.Fatalf("GetTuning(standard_6): %v", err)
	}
	dropD, err := catalog.GetTuning("drop_d")
	if err != nil {
		t.Fatalf("GetTuning(drop_d): %v", err)
	}

	t.Run("LocationsForPitch E4 on 22-fret standard_6", func(t *testing.T) {
		t.Parallel()

		got := music.LocationsForPitch(music.InstrumentConfig{Tuning: std, FretCount: music.DefaultFretCount}, 64)
		want := []music.FretLocation{
			{StringNumber: 1, Fret: 0},
			{StringNumber: 2, Fret: 5},
			{StringNumber: 3, Fret: 9},
			{StringNumber: 4, Fret: 14},
			{StringNumber: 5, Fret: 19},
		}
		if !slices.Equal(got, want) {
			t.Errorf("LocationsForPitch(std, 64) = %v, want %v", got, want)
		}
	})

	t.Run("LocationsForPitch E4 on 24-fret standard_6 includes string 6 fret 24", func(t *testing.T) {
		t.Parallel()

		got := music.LocationsForPitch(music.InstrumentConfig{Tuning: std, FretCount: 24}, 64)
		wantLast := music.FretLocation{StringNumber: 6, Fret: 24}
		if len(got) != 6 || got[5] != wantLast {
			t.Errorf("LocationsForPitch(std24, 64) = %v, want 6 locations ending in %v", got, wantLast)
		}
	})

	t.Run("LocationsForPitch E4 on drop_d excludes string 6", func(t *testing.T) {
		t.Parallel()

		got := music.LocationsForPitch(music.InstrumentConfig{Tuning: dropD, FretCount: music.DefaultFretCount}, 64)
		if len(got) != 5 {
			t.Errorf("len(LocationsForPitch(dropD, 64)) = %d, want 5 (%v)", len(got), got)
		}
	})

	t.Run("LocationsForPitchClass G on frets 0..12", func(t *testing.T) {
		t.Parallel()

		got := music.LocationsForPitchClass(music.InstrumentConfig{Tuning: std, FretCount: 12}, 7)
		want := []music.FretLocation{
			{StringNumber: 1, Fret: 3},
			{StringNumber: 2, Fret: 8},
			{StringNumber: 3, Fret: 0},
			{StringNumber: 3, Fret: 12},
			{StringNumber: 4, Fret: 5},
			{StringNumber: 5, Fret: 10},
			{StringNumber: 6, Fret: 3},
		}
		if !slices.Equal(got, want) {
			t.Errorf("LocationsForPitchClass(G, 12) = %v, want %v", got, want)
		}
	})
}

func TestInlayFretsAndValidation(t *testing.T) {
	t.Parallel()

	if got := music.InlayFrets(12); !slices.Equal(got, []int{3, 5, 7, 9, 12}) {
		t.Errorf("InlayFrets(12) = %v", got)
	}
	if got := music.InlayFrets(22); !slices.Equal(got, []int{3, 5, 7, 9, 12, 15, 17, 19, 21}) {
		t.Errorf("InlayFrets(22) = %v", got)
	}
	if got := music.InlayFrets(24); !slices.Equal(got, []int{3, 5, 7, 9, 12, 15, 17, 19, 21, 24}) {
		t.Errorf("InlayFrets(24) = %v", got)
	}

	catalog := music.NewDefaultCatalog()
	std, _ := catalog.GetTuning("standard_6")
	if err := (music.InstrumentConfig{Tuning: std, FretCount: 11}).Validate(); !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput for fretCount=11, got %v", err)
	}
	if err := (music.InstrumentConfig{Tuning: std, FretCount: 25}).Validate(); !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput for fretCount=25, got %v", err)
	}
	if err := (music.InstrumentConfig{Tuning: std, FretCount: 22}).Validate(); err != nil {
		t.Errorf("unexpected error for valid config: %v", err)
	}
}

func TestRangeValidation(t *testing.T) {
	t.Parallel()

	fretCases := []struct {
		name      string
		rng       music.FretRange
		fretCount int
		wantErr   bool
	}{
		{name: "valid full neck", rng: music.FretRange{Min: 0, Max: 22}, fretCount: 22, wantErr: false},
		{name: "valid single fret", rng: music.FretRange{Min: 5, Max: 5}, fretCount: 22, wantErr: false},
		{name: "negative min", rng: music.FretRange{Min: -1, Max: 5}, fretCount: 22, wantErr: true},
		{name: "min greater than max", rng: music.FretRange{Min: 8, Max: 5}, fretCount: 22, wantErr: true},
		{name: "max exceeds fretCount", rng: music.FretRange{Min: 0, Max: 25}, fretCount: 22, wantErr: true},
		{name: "negative fretCount", rng: music.FretRange{Min: 0, Max: 0}, fretCount: -1, wantErr: true},
	}
	for _, tc := range fretCases {
		t.Run("fret/"+tc.name, func(t *testing.T) {
			t.Parallel()
			err := tc.rng.Validate(tc.fretCount)
			if tc.wantErr && !errors.Is(err, domain.ErrInvalidInput) {
				t.Errorf("FretRange(%+v).Validate(%d) = %v, want ErrInvalidInput", tc.rng, tc.fretCount, err)
			}
			if !tc.wantErr && err != nil {
				t.Errorf("FretRange(%+v).Validate(%d) = %v, want nil", tc.rng, tc.fretCount, err)
			}
		})
	}

	stringCases := []struct {
		name        string
		rng         music.StringRange
		stringCount int
		wantErr     bool
	}{
		{name: "valid all strings", rng: music.StringRange{Min: 1, Max: 6}, stringCount: 6, wantErr: false},
		{name: "valid single string", rng: music.StringRange{Min: 3, Max: 3}, stringCount: 6, wantErr: false},
		{name: "min below 1", rng: music.StringRange{Min: 0, Max: 4}, stringCount: 6, wantErr: true},
		{name: "min greater than max", rng: music.StringRange{Min: 5, Max: 3}, stringCount: 6, wantErr: true},
		{name: "max exceeds stringCount", rng: music.StringRange{Min: 1, Max: 7}, stringCount: 6, wantErr: true},
		{name: "zero stringCount", rng: music.StringRange{Min: 1, Max: 1}, stringCount: 0, wantErr: true},
	}
	for _, tc := range stringCases {
		t.Run("string/"+tc.name, func(t *testing.T) {
			t.Parallel()
			err := tc.rng.Validate(tc.stringCount)
			if tc.wantErr && !errors.Is(err, domain.ErrInvalidInput) {
				t.Errorf("StringRange(%+v).Validate(%d) = %v, want ErrInvalidInput", tc.rng, tc.stringCount, err)
			}
			if !tc.wantErr && err != nil {
				t.Errorf("StringRange(%+v).Validate(%d) = %v, want nil", tc.rng, tc.stringCount, err)
			}
		})
	}
}

func assertStandardTuningOctaveSweep(t *testing.T, std music.Tuning, pcNames [12]string) {
	t.Helper()

	openMIDIs := map[int]music.MIDINote{
		6: 40, // E2
		5: 45, // A2
		4: 50, // D3
		3: 55, // G3
		2: 59, // B3
		1: 64, // E4
	}
	for s := 1; s <= 6; s++ {
		open := openMIDIs[s]
		for fret := range 25 {
			got, pitchErr := music.PitchAt(std, music.FretLocation{StringNumber: s, Fret: fret})
			if pitchErr != nil {
				t.Fatalf("PitchAt(string=%d, fret=%d): %v", s, fret, pitchErr)
			}
			want := open + music.MIDINote(fret)
			if got != want {
				t.Errorf("string %d fret %d: MIDI = %d, want %d", s, fret, got, want)
			}
			if fret == 0 {
				continue
			}
			prev, _ := music.PitchAt(std, music.FretLocation{StringNumber: s, Fret: fret - 1})
			prevOct := int(prev)/12 - 1
			curOct := int(got)/12 - 1
			if curOct != prevOct && (pcNames[prev%12] != "B" || pcNames[got%12] != "C" || curOct != prevOct+1) {
				t.Errorf("unexpected octave transition on string %d fret %d->%d: %s%d -> %s%d",
					s, fret-1, fret, pcNames[prev%12], prevOct, pcNames[got%12], curOct)
			}
		}
	}
}

func TestStandardTuning_AllStringsAll24FretsOctaveTransitions(t *testing.T) {
	t.Parallel()

	catalog := music.NewDefaultCatalog()
	std, err := catalog.GetTuning(testTuningStandard6)
	if err != nil {
		t.Fatalf("GetTuning(%q): %v", testTuningStandard6, err)
	}
	pcNames := [12]string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}
	assertStandardTuningOctaveSweep(t, std, pcNames)

	boundaries := []struct {
		loc  music.FretLocation
		midi music.MIDINote
		name string
		oct  int
	}{
		{music.FretLocation{StringNumber: 6, Fret: 7}, 47, "B", 2},
		{music.FretLocation{StringNumber: 6, Fret: 8}, 48, "C", 3},
		{music.FretLocation{StringNumber: 5, Fret: 2}, 47, "B", 2},
		{music.FretLocation{StringNumber: 5, Fret: 3}, 48, "C", 3},
		{music.FretLocation{StringNumber: 4, Fret: 9}, 59, "B", 3},
		{music.FretLocation{StringNumber: 4, Fret: 10}, 60, "C", 4},
		{music.FretLocation{StringNumber: 3, Fret: 4}, 59, "B", 3},
		{music.FretLocation{StringNumber: 3, Fret: 5}, 60, "C", 4},
		{music.FretLocation{StringNumber: 2, Fret: 0}, 59, "B", 3},
		{music.FretLocation{StringNumber: 2, Fret: 1}, 60, "C", 4},
		{music.FretLocation{StringNumber: 1, Fret: 7}, 71, "B", 4},
		{music.FretLocation{StringNumber: 1, Fret: 8}, 72, "C", 5},
		{music.FretLocation{StringNumber: 1, Fret: 19}, 83, "B", 5},
		{music.FretLocation{StringNumber: 1, Fret: 20}, 84, "C", 6},
		{music.FretLocation{StringNumber: 1, Fret: 24}, 88, "E", 6},
	}
	for _, b := range boundaries {
		got, pitchErr := music.PitchAt(std, b.loc)
		if pitchErr != nil {
			t.Fatalf("PitchAt(%+v): %v", b.loc, pitchErr)
		}
		gotName := pcNames[got%12]
		gotOct := int(got)/12 - 1
		if got != b.midi || gotName != b.name || gotOct != b.oct {
			t.Errorf("boundary %+v = (%d %s%d), want (%d %s%d)", b.loc, got, gotName, gotOct, b.midi, b.name, b.oct)
		}
	}
}
