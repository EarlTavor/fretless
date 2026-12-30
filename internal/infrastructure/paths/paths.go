// Package paths resolves OS-agnostic application storage locations.
package paths

import (
	"fmt"
	"fretless/internal/domain"
	"os"
	"path/filepath"
	"strings"
)

const (
	dbFileName = "fretless.db"
	dirPerm    = 0o750
)

// DatabaseFile resolves the SQLite database path under os.UserConfigDir and creates its parent directory.
func DatabaseFile(appDirName string) (string, error) {
	trimmed := strings.TrimSpace(appDirName)
	if trimmed == "" {
		return "", fmt.Errorf("%w: app directory name is required", domain.ErrInvalidInput)
	}

	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve user config dir: %w", err)
	}

	appDir := filepath.Join(configDir, trimmed)
	if err := os.MkdirAll(appDir, dirPerm); err != nil {
		return "", fmt.Errorf("create app config dir: %w", err)
	}

	return filepath.Join(appDir, dbFileName), nil
}
