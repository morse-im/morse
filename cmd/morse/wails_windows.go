//go:build windows

package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"

	"github.com/morse-im/morse/internal/logging"
	"github.com/wailsapp/wails/v3/pkg/application"
)

func runWails(addr, logDir, logLevel string, demo bool, miniAppURL, shortcut string) error {
	accounts, accountErr := loadUIAccounts()
	stripMorseEnvironment()
	logger, closeLogger, err := newWailsLogger(logDir, logLevel)
	if err != nil {
		return err
	}
	defer closeLogger()

	if accountErr != nil {
		logger.Warn().Err(accountErr).Msg("account switcher unavailable")
	}
	local, err := newLocalServer(addr, accounts)
	if err != nil {
		logger.Error().Err(err).Msg("listen failed")
		return err
	}
	defer func() { _ = local.Close() }()

	windowURL := local.URL
	if demo {
		windowURL = local.URLFor("/demo/live")
	}
	logger.Info().Str("version", version).Str("url", local.BaseURL).Msg("MORSE Wails shell listening")

	var window *application.WebviewWindow
	var windowMu sync.Mutex
	app := newWailsApp(logger, &window, &windowMu)

	serverFailures := make(chan error, 1)
	go watchLocalServer(app, local, logger, serverFailures)

	createdWindow := newWailsWindow(app, windowURL)
	windowMu.Lock()
	window = createdWindow
	windowMu.Unlock()
	if demo {
		createdWindow.SetTitle("MORSE — Live updates")
	}
	configureWailsShell(app, createdWindow, local, miniAppURL, shortcut, logger)

	err = app.Run()
	if err != nil {
		logger.Error().Err(err).Msg("Wails shell stopped")
		return fmt.Errorf("wails: %w", err)
	}
	serveErr := wailsServerError(serverFailures)
	if serveErr != nil {
		return fmt.Errorf("wails: local server: %w", serveErr)
	}
	logger.Info().Msg("Wails shell stopped")
	return nil
}

func newWailsApp(logger *logging.Logger, window **application.WebviewWindow, mu *sync.Mutex) *application.App {
	return application.New(application.Options{
		Name:        "MORSE",
		Description: "Screen-reader-first Telegram client",
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "com.morse-im.morse",
			OnSecondInstanceLaunch: func(data application.SecondInstanceData) {
				logger.Info().Int("args_count", len(data.Args)).Msg("second instance requested focus")
				mu.Lock()
				current := *window
				mu.Unlock()
				if current != nil {
					current.Show()
					current.Focus()
				}
			},
		},
	})
}

func wailsServerError(failures <-chan error) error {
	select {
	case serveErr := <-failures:
		return serveErr
	default:
		return nil
	}
}

func stripMorseEnvironment() {
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if strings.HasPrefix(strings.ToUpper(key), "MORSE_") {
			_ = os.Unsetenv(key)
		}
	}
}

func newWailsLogger(logDir, logLevel string) (*logging.Logger, func(), error) {
	logger, err := logging.New(logging.Config{Dir: logDir, Level: logLevel})
	if err != nil {
		return nil, nil, err
	}
	return logger, func() {
		closeErr := logger.Close()
		if closeErr != nil {
			fmt.Fprintf(os.Stderr, "morse: close log: %v\n", closeErr)
		}
	}, nil
}

func watchLocalServer(app *application.App, local *localServer, logger *logging.Logger, failed chan<- error) {
	serveErr := <-local.errors
	if serveErr == nil || errors.Is(serveErr, http.ErrServerClosed) {
		return
	}
	logger.Error().Err(serveErr).Msg("local server stopped unexpectedly")
	failed <- serveErr
	app.Quit()
}

func configureWailsShell(app *application.App, window *application.WebviewWindow, local *localServer, miniAppURL, shortcut string, logger *logging.Logger) {
	openMiniAppWindow(app, local, miniAppURL, logger)
	registeredShortcut := registerWailsShortcut(app, window, logger, shortcut)
	configureWailsTray(app, window, registeredShortcut)
}

func openMiniAppWindow(app *application.App, local *localServer, miniAppURL string, logger *logging.Logger) {
	if miniAppURL == "" {
		return
	}
	if strings.HasPrefix(miniAppURL, "/") {
		miniAppURL = local.URLFor(miniAppURL)
	} else {
		parsed, err := url.Parse(miniAppURL)
		if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") {
			logger.Warn().Str("url", redactedURL(miniAppURL)).Msg("refusing non-HTTP Mini App URL")
			return
		}
	}
	logger.Info().Str("url", redactedURL(miniAppURL)).Msg("opening Mini App window")
	newWailsMiniAppWindow(app, miniAppURL)
}

func redactedURL(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme == "" {
		return "<invalid URL>"
	}
	parsed.User = nil
	parsed.RawQuery = ""
	parsed.Fragment = ""
	parsed.Path = ""
	parsed.RawPath = ""
	parsed.Opaque = ""
	return parsed.String()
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

func registerWailsShortcut(app *application.App, window *application.WebviewWindow, logger *logging.Logger, shortcut string) string {
	if shortcut == "" {
		return ""
	}
	shortcutErr := app.GlobalShortcut.Register(shortcut, func() {
		window.Show()
		window.Focus()
	})
	if shortcutErr != nil {
		logger.Warn().Err(shortcutErr).Str("shortcut", shortcut).Msg("global shortcut unavailable")
		return ""
	}
	return shortcut
}

func configureWailsTray(app *application.App, window *application.WebviewWindow, shortcut string) {
	tray := app.SystemTray.New()
	tray.SetTooltip("MORSE")
	menu := application.NewMenu()
	item := menu.Add("Show MORSE").OnClick(func(_ *application.Context) {
		window.Show()
		window.Focus()
	})
	if shortcut != "" {
		item.SetAccelerator(shortcut)
	}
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
