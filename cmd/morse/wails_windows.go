//go:build windows

package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/morse-im/morse/internal/logging"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func runWails(addr, logDir, logLevel string, demo bool, miniAppURL string) error {
	logger, err := logging.New(logging.Config{Dir: logDir, Level: logLevel})
	if err != nil {
		return err
	}
	defer func() {
		closeErr := logger.Close()
		if closeErr != nil {
			fmt.Fprintf(os.Stderr, "morse: close log: %v\n", closeErr)
		}
	}()

	local, err := newLocalServer(addr)
	if err != nil {
		logger.Error().Err(err).Msg("listen failed")
		return err
	}
	defer func() { _ = local.Close() }()

	windowURL := local.URL
	if demo {
		windowURL += "/demo/live"
	}
	logger.Info().Str("version", version).Str("url", windowURL).Msg("MORSE Wails shell listening")

	var window *application.WebviewWindow
	app := application.New(application.Options{
		Name:        "MORSE",
		Description: "Screen-reader-first Telegram client",
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "com.morse-im.morse",
			OnSecondInstanceLaunch: func(data application.SecondInstanceData) {
				logger.Info().Strs("args", data.Args).Msg("second instance requested focus")
				if window != nil {
					window.Show()
					window.Focus()
				}
			},
		},
	})

	window = newWailsWindow(app, windowURL)
	if miniAppURL != "" {
		if strings.HasPrefix(miniAppURL, "/") {
			miniAppURL = local.URL + miniAppURL
		}
		logger.Info().Str("url", miniAppURL).Msg("opening Mini App window")
		newWailsMiniAppWindow(app, miniAppURL)
	}
	shortcut := registerWailsShortcut(app, window, logger)
	configureWailsTray(app, window, shortcut)

	err = app.Run()
	if err != nil {
		logger.Error().Err(err).Msg("Wails shell stopped")
		return fmt.Errorf("wails: %w", err)
	}
	logger.Info().Msg("Wails shell stopped")
	return nil
}

func newWailsMiniAppWindow(app *application.App, url string) *application.WebviewWindow {
	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:    "miniapp",
		Title:   "MORSE Mini App",
		URL:     url,
		Width:   900,
		Height:  700,
		Windows: application.WindowsWindow{WebView2CompositionHosting: false},
	})
	window.Center()
	window.Show()
	return window
}

func newWailsWindow(app *application.App, url string) *application.WebviewWindow {
	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:   "main",
		Title:  "MORSE",
		URL:    url,
		Width:  1200,
		Height: 800,
		Windows: application.WindowsWindow{
			WebView2CompositionHosting: false,
		},
	})
	window.Center()
	window.Show()
	return window
}

func registerWailsShortcut(app *application.App, window *application.WebviewWindow, logger *logging.Logger) string {
	const shortcut = "Ctrl+Shift+M"
	shortcutErr := app.GlobalShortcut.Register(shortcut, func() {
		window.Show()
		window.Focus()
	})
	if shortcutErr != nil {
		logger.Warn().Err(shortcutErr).Str("shortcut", shortcut).Msg("global shortcut unavailable")
	}
	return shortcut
}

func configureWailsTray(app *application.App, window *application.WebviewWindow, shortcut string) {
	tray := app.SystemTray.New()
	tray.SetTooltip("MORSE")
	menu := application.NewMenu()
	menu.Add("Show MORSE").OnClick(func(_ *application.Context) {
		window.Show()
		window.Focus()
	}).SetAccelerator(shortcut)
	menu.AddSeparator()
	menu.Add("Quit").OnClick(func(_ *application.Context) {
		app.Quit()
	})
	tray.SetMenu(menu)
	tray.OnClick(func() {
		window.Show()
		window.Focus()
	})
}
