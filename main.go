// Command fretless starts the Fretless Wails v3 desktop application.
package main

import (
	"context"
	"embed"
	"fretless/internal/domain/music"
	"fretless/internal/infrastructure/paths"
	"fretless/internal/infrastructure/sqlite"
	"log"

	audioapp "fretless/internal/application/audio"
	dashboardapp "fretless/internal/application/dashboard"
	practiceapp "fretless/internal/application/practice"
	scaleapp "fretless/internal/application/scale"
	settingsapp "fretless/internal/application/settings"
	wailsdelivery "fretless/internal/delivery/wails"
	domainsettings "fretless/internal/domain/settings"
	audioinfra "fretless/internal/infrastructure/audio"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

const (
	appName    = "Fretless"
	appDirName = "fretless"
	appVersion = "0.1.0"
)

func main() {
	ctx := context.Background()

	dbPath, err := paths.DatabaseFile(appDirName)
	if err != nil {
		log.Fatalf("resolve database path: %v", err)
	}

	db, err := sqlite.Open(ctx, dbPath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	if err := db.Migrate(ctx); err != nil {
		_ = db.Close()
		log.Fatalf("migrate database: %v", err)
	}

	catalog := music.NewDefaultCatalog()
	settingsRepo := sqlite.NewSettingsRepo(db)
	historyRepo := sqlite.NewHistoryRepo(db)
	practiceRepo := sqlite.NewPracticeRepo(db)

	wailsdelivery.RegisterEvents()
	emitter := wailsdelivery.NewEventEmitter()
	settingsUC := settingsapp.NewUseCases(settingsRepo, catalog, emitter)
	scaleUC := scaleapp.NewUseCases(catalog, settingsUC, historyRepo)
	practiceUC := practiceapp.NewUseCases(catalog, settingsUC, practiceRepo)
	dashboardUC := dashboardapp.NewUseCases(historyRepo, practiceRepo, catalog)
	audioEngine := audioinfra.NewMalgoEngine()
	audioUC := audioapp.NewUseCases(audioEngine, emitter, settingsUC, catalog)
	emitter.SetSettingsObserver(func(next domainsettings.AppSettings) {
		audioUC.OnSettingsUpdated(ctx, next)
	})

	// Register SettingsService first so reverse shutdown stops AudioService before SQLite closes.
	settingsService := wailsdelivery.NewSettingsService(settingsUC, db)
	scaleService := wailsdelivery.NewScaleService(scaleUC)
	practiceService := wailsdelivery.NewPracticeService(practiceUC)
	dashboardService := wailsdelivery.NewDashboardService(dashboardUC)
	audioService := wailsdelivery.NewAudioService(audioUC)
	systemService := wailsdelivery.NewSystemService(appName, appVersion)

	app := application.New(application.Options{
		Name:        appName,
		Description: "Guitar scale and fretboard learning desktop application",
		Services: []application.Service{
			application.NewService(settingsService),
			application.NewService(scaleService),
			application.NewService(practiceService),
			application.NewService(dashboardService),
			application.NewService(audioService),
			application.NewService(systemService),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})
	emitter.AttachApp(app)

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
