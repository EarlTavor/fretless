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
