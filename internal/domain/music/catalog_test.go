package music_test

import (
	"errors"
	"fretless/internal/domain"
	"fretless/internal/domain/music"
	"testing"
)

func assertTeachingSystemAvailability(t *testing.T, got []music.TeachingSystemAvailability, wantCompat map[string]bool) {
	t.Helper()

	if len(got) != len(wantCompat) {
		t.Fatalf("len(got) = %d, want %d (%+v)", len(got), len(wantCompat), got)
	}
	for _, item := range got {
		want, ok := wantCompat[item.System.ID]
		if !ok {
			t.Errorf("unexpected teaching system %q", item.System.ID)
			continue
		}
		if item.Compatible != want {
			t.Errorf("%s Compatible = %v, want %v", item.System.ID, item.Compatible, want)
		}
		if !item.Compatible && item.Reason == "" {
			t.Errorf("%s expected non-empty incompatibility Reason", item.System.ID)
		}
		if item.Compatible && item.Reason != "" {
			t.Errorf("%s expected empty Reason when compatible, got %q", item.System.ID, item.Reason)
		}
	}
}

func TestCatalog_ListTeachingSystemsForTuning(t *testing.T) {
	t.Parallel()

	catalog := music.NewDefaultCatalog()

	tests := []struct {
		name       string
		scaleID    string
		tuningID   string
		wantCompat map[string]bool
	}{
		{
			name:     "minor pentatonic on standard_6",
			scaleID:  testScaleMinorPentatonic,
			tuningID: testTuningStandard6,
			wantCompat: map[string]bool{
				testStrategyPentatonic5: true,
				testStrategyCAGED:       true,
			},
		},
		{
			name:     "minor pentatonic on eb_standard",
			scaleID:  testScaleMinorPentatonic,
			tuningID: "eb_standard",
			wantCompat: map[string]bool{
				testStrategyPentatonic5: true,
				testStrategyCAGED:       true,
			},
		},
		{
			name:     "minor pentatonic on drop_d",
			scaleID:  testScaleMinorPentatonic,
			tuningID: testTuningDropD,
			wantCompat: map[string]bool{
				testStrategyPentatonic5: false,
				testStrategyCAGED:       false,
			},
		},
		{
			name:     "minor pentatonic on dadgad",
			scaleID:  testScaleMinorPentatonic,
			tuningID: testTuningDADGAD,
			wantCompat: map[string]bool{
				testStrategyPentatonic5: false,
				testStrategyCAGED:       false,
			},
		},
		{
			name:     "major scale on dadgad",
			scaleID:  testScaleMajorScale,
			tuningID: testTuningDADGAD,
			wantCompat: map[string]bool{
				testStrategyCAGED: false,
				testStrategy3NPS:  true,
			},
		},
		{
			name:     "all strategies on dadgad when scaleID empty",
			scaleID:  "",
			tuningID: testTuningDADGAD,
			wantCompat: map[string]bool{
				testStrategyPentatonic5: false,
				testStrategyCAGED:       false,
				testStrategy3NPS:        true,
			},
		},
		{
			name:     "all strategies on standard_6 when scaleID empty",
			scaleID:  "",
			tuningID: testTuningStandard6,
			wantCompat: map[string]bool{
				testStrategyPentatonic5: true,
				testStrategyCAGED:       true,
				testStrategy3NPS:        true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tuning, err := catalog.GetTuning(tt.tuningID)
			if err != nil {
				t.Fatalf("GetTuning(%q): %v", tt.tuningID, err)
			}
			got, err := catalog.ListTeachingSystemsForTuning(tt.scaleID, tuning)
			if err != nil {
				t.Fatalf("ListTeachingSystemsForTuning(%q, %q): %v", tt.scaleID, tt.tuningID, err)
			}
			assertTeachingSystemAvailability(t, got, tt.wantCompat)
		})
	}
}

func TestCatalog_ListTeachingSystemsForTuning_Errors(t *testing.T) {
	t.Parallel()

	catalog := music.NewDefaultCatalog()

	t.Run("unknown scaleID returns ErrNotFound", func(t *testing.T) {
		t.Parallel()

		tuning, _ := catalog.GetTuning(testTuningStandard6)
		_, err := catalog.ListTeachingSystemsForTuning("nonexistent", tuning)
		if !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("error = %v, want ErrNotFound", err)
		}
	})

	t.Run("invalid tuning returns ErrInvalidInput", func(t *testing.T) {
		t.Parallel()

		_, err := catalog.ListTeachingSystemsForTuning(testScaleMinorPentatonic, music.Tuning{})
		if !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("error = %v, want ErrInvalidInput", err)
		}
	})
}
