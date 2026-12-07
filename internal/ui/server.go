// Package ui serves the MORSE HTML interface.
package ui

import (
	"bytes"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/morse-im/morse/web/static"
	"github.com/morse-im/morse/web/templates"
)

var liveStreams = make(chan struct{}, 32)

// New returns the application HTTP handler. It is shared by the browser shell
// and the Wails shell.
func New() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", home)
	mux.HandleFunc("GET /healthz", health)
	mux.HandleFunc("GET /demo/live", livePage)
	mux.HandleFunc("GET /demo/events", liveEvents)
	mux.HandleFunc("GET /{path...}", notFound)

	assets, err := fs.Sub(static.FS, ".")
	if err != nil {
		panic(err)
	}
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(assets))))

	return securityHeaders(mux)
}

func home(w http.ResponseWriter, r *http.Request) {
	var body bytes.Buffer
	err := templates.Home().Render(r.Context(), &body)
	if err != nil {
		http.Error(w, "render error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = body.WriteTo(w)
}

func livePage(w http.ResponseWriter, r *http.Request) {
	var body bytes.Buffer
	err := templates.Live().Render(r.Context(), &body)
	if err != nil {
		http.Error(w, "render error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = body.WriteTo(w)
}

const liveMessageCount = 3

func notFound(w http.ResponseWriter, r *http.Request) {
	var body bytes.Buffer
	err := templates.NotFound().Render(r.Context(), &body)
	if err != nil {
		http.Error(w, "page not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNotFound)
	_, _ = body.WriteTo(w)
}

func liveEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming is not supported", http.StatusInternalServerError)
		return
	}

	select {
	case liveStreams <- struct{}{}:
		defer func() { <-liveStreams }()
	default:
		http.Error(w, "too many live streams", http.StatusServiceUnavailable)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	_, err := fmt.Fprint(w, "retry: 3600000\n\n")
	if err != nil {
		return
	}
	flusher.Flush()

	lastID := parseLastEventID(r.Header.Get("Last-Event-ID"))
	for number := lastID + 1; number <= liveMessageCount; number++ {
		if r.Context().Err() != nil {
			return
		}
		if !sendLiveMessage(w, flusher, number) {
			return
		}
	}
}

func parseLastEventID(value string) int {
	if value == "" {
		return 0
	}
	parsed, err := strconv.ParseInt(value, 10, 32)
	if err != nil {
		return 0
	}
	lastID := int(parsed)
	if lastID < 0 {
		return 0
	}
	if lastID > liveMessageCount {
		return liveMessageCount
	}
	return lastID
}

func sendLiveMessage(w http.ResponseWriter, flusher http.Flusher, number int) bool {
	now := time.Now()
	_, err := fmt.Fprintf( //nolint:gosec // all interpolated values are generated, not user input.
		w,
		"id: %d\ndata: <li><p class=\"meta\"><span class=\"author\">MORSE</span> <time datetime=\"%s\">%s</time></p><p>Live message %d. This update arrived through Server-Sent Events.</p></li>\n\n",
		number, now.UTC().Format(time.RFC3339), now.Format("15:04"), number,
	)
	if err != nil {
		return false
	}
	flusher.Flush()
	return true
}

func isLoopbackHost(hostport string) bool {
	host := hostport
	parsed, _, err := net.SplitHostPort(hostport)
	if err == nil {
		host = parsed
	}
	host = strings.Trim(host, "[]")
	host = strings.TrimSuffix(host, ".")
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok\n"))
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isLoopbackHost(r.Host) {
			http.Error(w, "invalid host", http.StatusMisdirectedRequest)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self'; script-src 'self'; img-src 'self' data:; connect-src 'self'; font-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}
