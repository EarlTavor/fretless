// Package wails provides Wails v3 service adapters and DTOs for Fretless.
package wails

// AppInfoDTO carries static runtime metadata returned by SystemService.GetAppInfo.
type AppInfoDTO struct {
	Name      string `json:"name"`
	Version   string `json:"version"`
	GoVersion string `json:"goVersion"`
	OS        string `json:"os"`
	Arch      string `json:"arch"`
	Status    string `json:"status"`
}
