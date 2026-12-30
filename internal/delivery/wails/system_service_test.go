package wails_test

import (
	"runtime"
	"testing"

	wailsdelivery "fretless/internal/delivery/wails"
)

func TestSystemService_GetAppInfo(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		appName     string
		appVersion  string
		wantName    string
		wantVersion string
	}{
		{
			name:        "default app metadata",
			appName:     "Fretless",
			appVersion:  "0.1.0",
			wantName:    "Fretless",
			wantVersion: "0.1.0",
		},
		{
			name:        "custom app metadata",
			appName:     "Fretless-Dev",
			appVersion:  "0.2.0-dev",
			wantName:    "Fretless-Dev",
			wantVersion: "0.2.0-dev",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			svc := wailsdelivery.NewSystemService(tt.appName, tt.appVersion)
			got := svc.GetAppInfo()

			if got.Name != tt.wantName {
				t.Errorf("Name = %q, want %q", got.Name, tt.wantName)
			}

			if got.Version != tt.wantVersion {
				t.Errorf("Version = %q, want %q", got.Version, tt.wantVersion)
			}

			if got.Status != "ok" {
				t.Errorf("Status = %q, want %q", got.Status, "ok")
			}

			if got.GoVersion == "" || got.GoVersion != runtime.Version() {
				t.Errorf("GoVersion = %q, want %q", got.GoVersion, runtime.Version())
			}

			if got.OS == "" || got.OS != runtime.GOOS {
				t.Errorf("OS = %q, want %q", got.OS, runtime.GOOS)
			}

			if got.Arch == "" || got.Arch != runtime.GOARCH {
				t.Errorf("Arch = %q, want %q", got.Arch, runtime.GOARCH)
			}
		})
	}
}
