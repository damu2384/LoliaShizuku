package main

import (
	"context"
	"embed"
	"log"
	"runtime"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/Mxmilu666/LoliaShizuku/backend"
	"github.com/Mxmilu666/LoliaShizuku/backend/config"
	"github.com/Mxmilu666/LoliaShizuku/backend/services"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

const (
	minWindowWidth  = 800
	minWindowHeight = 600
)

func setupWindowsTray(app *application.App, window *application.WebviewWindow, manager *config.Manager) {
	restore := func() {
		window.Show()
		if window.IsMinimised() {
			window.UnMinimise()
		}
		window.Focus()
	}
	tray := app.SystemTray.New()
	tray.SetTooltip("LoliaShizuku")
	tray.OnClick(restore)
	menu := app.NewMenu()
	menu.Add("显示主窗口").OnClick(func(*application.Context) { restore() })
	menu.Add("退出").OnClick(func(*application.Context) { app.Quit() })
	tray.SetMenu(menu)

	window.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		if app.Context().Err() == nil && manager.GetConfig().App.CloseToTray {
			event.Cancel()
			window.Hide()
		}
	})
}

func main() {
	prepareEnvironment()

	// Initialize configuration early to restore window size
	configManager := config.NewManager()
	if err := configManager.Initialize(); err != nil {
		println("Failed to initialize config:", err.Error())
	}

	prefSvc := services.NewPreferencesService(configManager)

	width, height, maximised := prefSvc.GetWindowSize()
	windowStartState := application.WindowStateNormal
	if maximised {
		windowStartState = application.WindowStateMaximised
	}

	// Create an instance of the app structure
	centerService := services.NewCenterService()
	app := backend.NewApp(configManager, centerService)
	tokenService := services.NewTokenService()
	frpcService := services.NewFrpcService()
	systemColorService := services.NewSystemColorService()
	browserService := services.NewBrowserService()
	portScanService := services.NewPortScanService()

	startupCtx, cancelStartup := context.WithCancel(context.Background())
	defer cancelStartup()
	var startup sync.WaitGroup

	// Create application with options
	wailsApp := application.New(application.Options{
		Name:        "LoliaShizuku",
		Description: "LoliaShizuku desktop client for Lolia FRP",
		Services: []application.Service{
			application.NewService(app),
			application.NewService(prefSvc),
			application.NewService(tokenService),
			application.NewService(centerService),
			application.NewService(frpcService),
			application.NewService(systemColorService),
			application.NewService(browserService),
			application.NewService(portScanService),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		OnShutdown: func() {
			cancelStartup()
			startup.Wait()
			_, _ = centerService.StopRunner()
		},
	})

	window := wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:      "LoliaShizuku",
		Width:      width,
		Height:     height,
		MinWidth:   minWindowWidth,
		MinHeight:  minWindowHeight,
		StartState: windowStartState,
		Frameless:  true,
		URL:        "/",
	})

	if runtime.GOOS == "windows" {
		setupWindowsTray(wailsApp, window, configManager)
		if cfg := configManager.GetConfig(); cfg.App.StartupTunnelsEnabled {
			startup.Go(func() { services.RunStartupTunnels(startupCtx, centerService, cfg) })
		}
	}
	startWindowStateSync(window, configManager)

	if err := wailsApp.Run(); err != nil {
		log.Fatal(err)
	}
}
