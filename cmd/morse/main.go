// Command morse starts the MORSE local server and desktop shell.
package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/morse-im/morse/internal/logging"
	"github.com/morse-im/morse/internal/ui"
)

var version = "0.1.0-dev"

//nolint:cyclop // top-level command dispatch is intentionally linear.
func main() {
	if handleMeta(os.Args) {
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
	shortcut := flags.String("shortcut", "Ctrl+Alt+M", "global Wails shortcut; empty disables it")
	err := flags.Parse(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	if flags.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "morse: unknown command or argument %q\n", flags.Arg(0))
		printUsage(os.Stderr)
		os.Exit(2)
	}
	if !wailsMode && (*demo || *miniAppURL != "" || *shortcut != "Ctrl+Alt+M") {
		fmt.Fprintln(os.Stderr, "morse: -demo, -miniapp-url and -shortcut require the wails command")
		os.Exit(2)
	}
	if wailsMode && !*openWindow {
		fmt.Fprintln(os.Stderr, "morse: -open=false is not supported with the wails command; use the tray to hide it")
		os.Exit(2)
	}

	err = runApp(wailsMode, *addr, *openWindow, *logDir, *logLevel, *demo, *miniAppURL, *shortcut)
	if err != nil {
		fmt.Fprintln(os.Stderr, "morse:", err)
		os.Exit(1)
	}
}

func handleMeta(args []string) bool {
	if len(args) < 2 {
		return false
	}
	switch args[1] {
	case "version":
		fmt.Println("morse", version)
		return true
	case "help", "-h", "--help":
		printUsage(os.Stdout)
		return true
	default:
		return false
	}
}

func runApp(wailsMode bool, addr string, openWindow bool, logDir, logLevel string, demo bool, miniAppURL, shortcut string) error {
	if wailsMode {
		return runWails(addr, logDir, logLevel, demo, miniAppURL, shortcut)
	}
	return serve(addr, openWindow, logDir, logLevel)
}

func printUsage(out io.Writer) {
	_, _ = fmt.Fprintln(out, "MORSE - screen-reader-first Telegram client")
	_, _ = fmt.Fprintln(out)
	_, _ = fmt.Fprintln(out, "Usage:")
	_, _ = fmt.Fprintln(out, "  morse [flags]                 start the local browser shell")
	_, _ = fmt.Fprintln(out, "  morse serve [flags]           start the browser shell")
	_, _ = fmt.Fprintln(out, "  morse wails [flags]           start the native Windows shell")
	_, _ = fmt.Fprintln(out, "  morse login [flags]           sign in an account")
	_, _ = fmt.Fprintln(out, "  morse chats [flags]           list dialogs for an account")
	_, _ = fmt.Fprintln(out, "  morse send [flags]            send one text message")
	_, _ = fmt.Fprintln(out, "  morse history [flags]         print recent messages")
	_, _ = fmt.Fprintln(out, "  morse accounts [flags]        list local accounts")
	_, _ = fmt.Fprintln(out, "  morse speech [flags] [text]   read text aloud through Prism")
	_, _ = fmt.Fprintln(out, "  morse version                 print the version")
	_, _ = fmt.Fprintln(out, "  morse help                    show this help")
	_, _ = fmt.Fprintln(out)
	_, _ = fmt.Fprintln(out, `Run "morse <command> -h" for command flags.`)
}

type localServer struct {
	server  *http.Server
	BaseURL string
	URL     string
	errors  <-chan error
	closeFn func() error
}

func newSessionToken() (string, error) {
	var raw [32]byte
	_, err := rand.Read(raw[:])
	if err != nil {
		return "", fmt.Errorf("generate session token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(raw[:]), nil
}

func newLocalServer(addr string, accounts []ui.Account, chats ui.ChatService) (*localServer, error) {
	validateErr := validateLoopbackAddr(addr)
	if validateErr != nil {
		return nil, validateErr
	}
	var listenConfig net.ListenConfig
	listener, err := listenConfig.Listen(context.Background(), "tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("listen: %w", err)
	}
	tcpAddr, ok := listener.Addr().(*net.TCPAddr)
	if !ok || !tcpAddr.IP.IsLoopback() {
		_ = listener.Close()
		return nil, fmt.Errorf("listen: refusing non-loopback address %q", listener.Addr())
	}

	token, tokenErr := newSessionToken()
	if tokenErr != nil {
		_ = listener.Close()
		return nil, tokenErr
	}
	reader := newReadAloud()
	remover, _ := chats.(ui.AccountRemover)
	signOut, _ := chats.(ui.AccountSignOut)
	privacy, _ := chats.(ui.PrivacySettingsStore)
	speech, _ := chats.(ui.SpeechSettingsStore)
	server := &http.Server{
		Handler:           ui.NewWithConfig(ui.Config{Token: token, Accounts: accounts, Chats: chats, Remover: remover, SignOut: signOut, Privacy: privacy, Speech: speech, Reader: reader}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.Serve(listener)
	}()

	baseURL := "http://" + listener.Addr().String()
	return &localServer{
		server:  server,
		BaseURL: baseURL,
		URL:     baseURL + "/chats?token=" + token,
		errors:  serverErrors,
		closeFn: func() error {
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			var closeErr error
			if closer, ok := chats.(io.Closer); ok {
				closeErr = closer.Close()
			}
			return errors.Join(closeErr, server.Shutdown(shutdownCtx), reader.Close())
		},
	}, nil
}

func (s *localServer) URLFor(path string) string {
	parsed, err := url.Parse(s.URL)
	if err != nil {
		return s.URL
	}
	parsed.Path = path
	parsed.RawPath = ""
	return parsed.String()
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

	accounts, chats, accountErr, chatErr := loadUIServices()
	logUIServiceErrors(logger, accountErr, chatErr)
	local, err := newLocalServer(addr, accounts, chats)
	if err != nil {
		logger.Error().Err(err).Msg("listen failed")
		return err
	}
	defer func() { _ = local.Close() }()

	fmt.Fprintf(os.Stderr, "MORSE %s listening on %s\n", version, local.URL)
	logger.Info().Str("version", version).Str("url", local.BaseURL).Msg("MORSE listening")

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

func sanitizedEnv() []string {
	environment := os.Environ()
	filtered := make([]string, 0, len(environment))
	for _, entry := range environment {
		key, _, _ := strings.Cut(entry, "=")
		if strings.HasPrefix(strings.ToUpper(key), "MORSE_") {
			continue
		}
		filtered = append(filtered, entry)
	}
	return filtered
}

func startBrowser(path string, args ...string) error {
	cmd := exec.CommandContext(context.Background(), path, args...) //nolint:gosec // fixed candidate path.
	cmd.Env = sanitizedEnv()
	startErr := cmd.Start()
	if startErr != nil {
		return startErr
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

const (
	darwinOpen = "/usr/bin/open"
	linuxOpen  = "/usr/bin/xdg-open"
)

func appExists(name string) bool {
	probe := exec.CommandContext(context.Background(), darwinOpen, "-Ra", name) // #nosec G204 -- fixed app names.
	probe.Env = sanitizedEnv()
	return probe.Run() == nil
}

func openAppWindow(url string) error {
	switch runtime.GOOS {
	case "windows":
		return openWindowsWindow(url)
	case "darwin":
		for _, app := range []string{"Microsoft Edge", "Google Chrome", "Chromium"} {
			if !appExists(app) {
				continue
			}
			return startBrowser(darwinOpen, "-na", app, "--args", "--app="+url)
		}
		return startBrowser(darwinOpen, url)
	default:
		for _, path := range []string{"/usr/bin/google-chrome", "/usr/bin/chromium", "/usr/bin/chromium-browser", "/usr/bin/microsoft-edge"} {
			if findExecutable([]string{path}) != "" {
				return startBrowser(path, "--app="+url, "--new-window")
			}
		}
		return startBrowser(linuxOpen, url)
	}
}

func openWindowsWindow(url string) error {
	candidates := make([]string, 0, 4)
	for _, base := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles")} {
		if base == "" {
			continue
		}
		candidates = append(candidates,
			filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe"),
			filepath.Join(base, "Google", "Chrome", "Application", "chrome.exe"),
		)
	}
	if path := findExecutable(candidates); path != "" {
		return startBrowser(path, "--app="+url, "--new-window")
	}
	systemRoot := os.Getenv("SystemRoot")
	if systemRoot == "" {
		return errors.New("windows: SystemRoot is not set")
	}
	return startBrowser(filepath.Join(systemRoot, "System32", "rundll32.exe"), "url.dll,FileProtocolHandler", url)
}

func findExecutable(candidates []string) string {
	for _, candidate := range candidates {
		if candidate == "" || !filepath.IsAbs(candidate) {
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
