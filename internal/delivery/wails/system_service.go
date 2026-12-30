package wails

import "runtime"

// SystemService exposes lightweight application metadata over Wails v3 IPC.
type SystemService struct {
	name    string
	version string
}

// NewSystemService constructs a SystemService with explicit app metadata.
func NewSystemService(name, version string) *SystemService {
	return &SystemService{
		name:    name,
		version: version,
	}
}

// GetAppInfo returns runtime metadata confirming active Go backend connectivity.
func (s *SystemService) GetAppInfo() AppInfoDTO {
	return AppInfoDTO{
		Name:      s.name,
		Version:   s.version,
		GoVersion: runtime.Version(),
		OS:        runtime.GOOS,
		Arch:      runtime.GOARCH,
		Status:    "ok",
	}
}
