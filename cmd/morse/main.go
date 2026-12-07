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
	err := flags.Parse(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	err = serve(*addr, *openWindow)
	if err != nil {
		fmt.Fprintln(os.Stderr, "morse:", err)
		os.Exit(1)
	}
}

func serve(addr string, openWindow bool) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var listenConfig net.ListenConfig
	listener, err := listenConfig.Listen(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	defer func() { _ = listener.Close() }()

	server := &http.Server{
		Handler:           ui.New(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.Serve(listener)
	}()

	url := "http://" + listener.Addr().String()
	fmt.Fprintf(os.Stderr, "MORSE %s listening on %s\n", version, url)

	if openWindow {
		err = openAppWindow(url)
		if err != nil {
			fmt.Fprintf(os.Stderr, "morse: open window: %v\n", err)
			fmt.Fprintf(os.Stderr, "morse: open %s manually\n", url)
		}
	}

	select {
	case err := <-serverErrors:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve: %w", err)
		}
		return nil
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err = server.Shutdown(shutdownCtx)
	if err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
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
