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

	args := os.Args[1:]
	if len(args) > 0 && args[0] == "serve" {
		args = args[1:]
	}

	flags := flag.NewFlagSet("morse", flag.ExitOnError)
	addr := flags.String("addr", "127.0.0.1:0", "address to listen on")
	openWindow := flags.Bool("open", true, "open an application window")
	logDir := flags.String("log-dir", "logs", "directory for rotating logs")
	logLevel := flags.String("log-level", "info", "log level: trace, debug, info, warn, error")
	err := flags.Parse(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	err = serve(*addr, *openWindow, *logDir, *logLevel)
	if err != nil {
		fmt.Fprintln(os.Stderr, "morse:", err)
		os.Exit(1)
	}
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

	var listenConfig net.ListenConfig
	listener, err := listenConfig.Listen(ctx, "tcp", addr)
	if err != nil {
		logger.Error().Err(err).Msg("listen failed")
		return fmt.Errorf("listen: %w", err)
	}
	defer func() { _ = listener.Close() }()

	server, serverErrors := startServer(listener)

	url := "http://" + listener.Addr().String()
	fmt.Fprintf(os.Stderr, "MORSE %s listening on %s\n", version, url)
	logger.Info().Str("version", version).Str("url", url).Msg("MORSE listening")

	if openWindow {
		err = openAppWindow(url)
		if err != nil {
			logger.Warn().Err(err).Msg("could not open application window")
			fmt.Fprintf(os.Stderr, "morse: open window: %v\n", err)
			fmt.Fprintf(os.Stderr, "morse: open %s manually\n", url)
		}
	}

	select {
	case err = <-serverErrors:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error().Err(err).Msg("server stopped")
			return fmt.Errorf("serve: %w", err)
		}
		return nil
	case <-ctx.Done():
		logger.Info().Msg("shutdown requested")
	}

	return stopServer(server, logger)
}

func startServer(listener net.Listener) (*http.Server, <-chan error) {
	server := &http.Server{
		Handler:           ui.New(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.Serve(listener)
	}()
	return server, serverErrors
}

func stopServer(server *http.Server, logger *logging.Logger) error {
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := server.Shutdown(shutdownCtx)
	if err != nil {
		logger.Error().Err(err).Msg("shutdown failed")
		return fmt.Errorf("shutdown: %w", err)
	}
	logger.Info().Msg("shutdown complete")
	return nil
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
