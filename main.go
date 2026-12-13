package main

import (
	"embed"
	"log/slog"
	"os"

	u "dex/backend/utils"
	"dex/backend/wails"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Wails uses Go's `embed` package to embed the frontend files into the binary.
// Any files in the frontend/dist folder will be embedded into the binary and
// made available to the frontend.
// See https://pkg.go.dev/embed for more information.

//go:embed all:frontend/dist
var assets embed.FS

// main function serves as the application's entry point. It initializes the application, creates a window,
// and starts the application.
func main() {

	// Create a new Wails application by providing the necessary options.
	// Variables 'Name' and 'Description' are for application metadata.
	// 'Assets' configures the asset server with the 'FS' variable pointing to the frontend files.
	// 'Bind' is a list of Go struct instances. The frontend has access to the methods of these instances.
	// 'Mac' options tailor the application when running an macOS.
	app := application.New(application.Options{
		Name:        "DeEarthX",
		Description: "DeEarthX",
		Services: []application.Service{
			application.NewService(wails.NewSponsorService()),
			application.NewService(wails.NewGalaxy()),
			application.NewService(wails.NewModCheckService()),
			application.NewService(wails.NewConfigService()),
			application.NewService(wails.NewDownloadService()),
			application.NewService(wails.NewModpackService()),
			application.NewService(wails.NewTemplateService()),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	// Create a new window with the necessary options.
	// 'Title' is the title of the window.
	// 'Mac' options tailor the window when running on macOS.
	// 'BackgroundColour' is the background colour of the window.
	// 'URL' is the URL that will be loaded into the webview.
	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "DeEarthX",
		// Window sized to the golden ratio (1000 / 618 ≈ 1.618).
		Width:          1000,
		Height:         618,
		EnableFileDrop: true,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		Frameless:        true,
		BackgroundColour: application.NewRGB(6, 7, 15),
		URL:              "/",
	})

	// Listen for file drop events and forward to frontend
	wails.RegisterFileDropHandler(app, win)
	wails.SetApp(app)

	// Initialize slog dual-output logger (console + file)
	u.InitLogger()

	// Load config from disk (persists to <appDir>/config.json)
	if err := wails.LoadConfigFromDisk(u.GetAppDir()); err != nil {
		slog.Warn("failed to load config from disk", "error", err)
	}

	// Run the application. This blocks until the application has been exited.
	err := app.Run()

	// If an error occurred while running the application, log it and exit.
	if err != nil {
		slog.Error("application run failed", "error", err)
		os.Exit(1)
	}
}
