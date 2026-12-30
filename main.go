// Command fretless starts the Fretless Wails v3 desktop application.
package main

import (
	"embed"
	"log"

	wailsdelivery "fretless/internal/delivery/wails"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

const (
	appName    = "Fretless"
	appVersion = "0.1.0"
)

func main() {
	systemService := wailsdelivery.NewSystemService(appName, appVersion)

	app := application.New(application.Options{
		Name:        appName,
		Description: "Guitar scale and fretboard learning desktop application",
		Services: []application.Service{
			application.NewService(systemService),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            appName,
		Width:            1600,
		Height:           900,
		MinWidth:         1024,
		MinHeight:        680,
		BackgroundColour: application.NewRGB(17, 20, 24),
		URL:              "/",
	})

	if err := app.Run(); err != nil {
		log.Fatalf("run app: %v", err)
	}
}
