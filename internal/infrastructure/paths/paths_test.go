package paths_test

import (
	"errors"
	"fretless/internal/domain"
	"fretless/internal/infrastructure/paths"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

//nolint:paralleltest // t.Setenv cannot be combined with t.Parallel.
func TestDatabaseFile_ResolvesAndCreatesDir(t *testing.T) {
	tempConfig := t.TempDir()
	switch runtime.GOOS {
	case "windows":
		t.Setenv("APPDATA", tempConfig)
	case "darwin":
		t.Setenv("HOME", tempConfig)
	default:
		t.Setenv("XDG_CONFIG_HOME", tempConfig)
	}

	got, err := paths.DatabaseFile("fretless")
	if err != nil {
		t.Fatalf("DatabaseFile(fretless) error: %v", err)
	}

	cfgDir, err := os.UserConfigDir()
	if err != nil {
		t.Fatalf("os.UserConfigDir: %v", err)
	}
	want := filepath.Join(cfgDir, "fretless", "fretless.db")
	if got != want {
		t.Errorf("DatabaseFile() = %q, want %q", got, want)
	}

	info, err := os.Stat(filepath.Dir(got))
	if err != nil {
		t.Fatalf("parent dir not created: %v", err)
	}
	if !info.IsDir() {
		t.Errorf("%q is not a directory", filepath.Dir(got))
	}
}

func TestDatabaseFile_RejectsEmptyName(t *testing.T) {
	t.Parallel()

	if _, err := paths.DatabaseFile("   "); !errors.Is(err, domain.ErrInvalidInput) {
		t.Errorf("error = %v, want ErrInvalidInput", err)
	}
}
