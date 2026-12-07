// Command morse starts the MORSE local server and desktop shell.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"github.com/morse-im/morse/internal/logging"
	"github.com/morse-im/morse/internal/ui"
)

var version = "0.1.0-dev"

func main() {
	if len(os.Args) > 1 && os.Args[1] == "version" {
		fmt.Println("morse", version)
		return
	}
	if handleCommands(os.Args[1:]) {
		return
	}

	args := os.Args[1:]
	wailsMode := false
	if len(args) > 0 {
		switch args[0] {
		case "serve":
			args = args[1:]
		case "wails":
			wailsMode = true
			args = args[1:]
		}
	}

	flags := flag.NewFlagSet("morse", flag.ExitOnError)
	addr := flags.String("addr", "127.0.0.1:0", "address to listen on")
	openWindow := flags.Bool("open", true, "open an application window")
	logDir := flags.String("log-dir", "logs", "directory for rotating logs")
	logLevel := flags.String("log-level", "info", "log level: trace, debug, info, warn, error")
	demo := flags.Bool("demo", false, "open the SSE live demo in the Wails shell")
	miniAppURL := flags.String("miniapp-url", "", "open a separate Wails window for a Mini App URL")
	err := flags.Parse(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	if wailsMode {
		err = runWails(*addr, *logDir, *logLevel, *demo, *miniAppURL)
	} else {
		err = serve(*addr, *openWindow, *logDir, *logLevel)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "morse:", err)
		os.Exit(1)
	}
}

type localServer struct {
	server  *http.Server
	URL     string
	errors  <-chan error
	closeFn func() error
}

func newLocalServer(addr string) (*localServer, error) {
	validateErr := validateLoopbackAddr(addr)
	if validateErr != nil {
		return nil, validateErr
	}
	var listenConfig net.ListenConfig
	listener, err := listenConfig.Listen(context.Background(), "tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("listen: %w", err)
	}

	server := &http.Server{
		Handler:           ui.New(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.Serve(listener)
	}()

	return &localServer{
		server: server,
		URL:    "http://" + listener.Addr().String(),
		errors: serverErrors,
		closeFn: func() error {
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			return server.Shutdown(shutdownCtx)
		},
	}, nil
}

func (s *localServer) Close() error {
	if s.closeFn == nil {
		return nil
	}
	return s.closeFn()
}

func handleLogin(args []string) bool {
	if len(args) == 0 || args[0] != "login" {
		return false
	}
	err := runLogin(args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "morse:", err)
		os.Exit(1)
	}
	return true
}

func serve(addr string, openWindow bool, logDir, logLevel string) error {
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

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	local, err := newLocalServer(addr)
	if err != nil {
		logger.Error().Err(err).Msg("listen failed")
		return err
	}
	defer func() { _ = local.Close() }()

	fmt.Fprintf(os.Stderr, "MORSE %s listening on %s\n", version, local.URL)
	logger.Info().Str("version", version).Str("url", local.URL).Msg("MORSE listening")

	openBrowserIfRequested(openWindow, local.URL, logger)

	select {
	case err = <-local.errors:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error().Err(err).Msg("server stopped")
			return fmt.Errorf("serve: %w", err)
		}
		return nil
	case <-ctx.Done():
		logger.Info().Msg("shutdown requested")
	}

	err = local.Close()
	if err != nil {
		logger.Error().Err(err).Msg("shutdown failed")
		return fmt.Errorf("shutdown: %w", err)
	}
	logger.Info().Msg("shutdown complete")
	return nil
}

func openBrowserIfRequested(enabled bool, url string, logger *logging.Logger) {
	if !enabled {
		return
	}
	err := openAppWindow(url)
	if err != nil {
		logger.Warn().Err(err).Msg("could not open application window")
		fmt.Fprintf(os.Stderr, "morse: open window: %v\n", err)
		fmt.Fprintf(os.Stderr, "morse: open %s manually\n", url)
	}
}

func openAppWindow(url string) error {
	switch runtime.GOOS {
	case "windows":
		candidates := make([]string, 0, 6)
		candidates = append(candidates,
			"msedge.exe",
			"chrome.exe",
			filepath.Join(os.Getenv("ProgramFiles(x86)"), "Microsoft", "Edge", "Application", "msedge.exe"),
			filepath.Join(os.Getenv("ProgramFiles"), "Microsoft", "Edge", "Application", "msedge.exe"),
			filepath.Join(os.Getenv("ProgramFiles"), "Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join(os.Getenv("ProgramFiles(x86)"), "Google", "Chrome", "Application", "chrome.exe"),
		)
		if path := findExecutable(candidates); path != "" {
			return exec.CommandContext(context.Background(), path, "--app="+url, "--new-window").Start() // #nosec G204,G702 -- path comes from a fixed browser candidate list.
		}
		return exec.CommandContext(context.Background(), "rundll32", "url.dll,FileProtocolHandler", url).Start() // #nosec G204,G702 -- fixed Windows URL handler.
	case "darwin":
		for _, app := range []string{"Microsoft Edge", "Google Chrome", "Chromium"} {
			startErr := exec.CommandContext(context.Background(), "open", "-na", app, "--args", "--app="+url).Start() // #nosec G204,G702 -- fixed macOS application names.
			if startErr == nil {
				return nil
			}
		}
		return exec.CommandContext(context.Background(), "open", url).Start() // #nosec G204,G702 -- fixed macOS URL handler.
	default:
		for _, name := range []string{"google-chrome", "chromium", "chromium-browser"} {
			path, lookErr := exec.LookPath(name)
			if lookErr == nil {
				return exec.CommandContext(context.Background(), path, "--app="+url, "--new-window").Start() // #nosec G204,G702 -- path comes from a fixed browser name list.
			}
		}
		return exec.CommandContext(context.Background(), "xdg-open", url).Start() // #nosec G204,G702 -- fixed Linux URL handler.
	}
}

func findExecutable(candidates []string) string {
	for _, candidate := range candidates {
		if candidate == "" {
			continue
		}
		path, lookErr := exec.LookPath(candidate)
		if lookErr == nil {
			return path
		}
		info, statErr := os.Stat(candidate) // #nosec G703 -- candidate comes from a fixed browser path list.
		if statErr == nil && !info.IsDir() {
			return candidate
		}
	}
	return ""
}
