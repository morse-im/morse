// Package ui serves the MORSE HTML interface.
package ui

import (
	"fmt"
	"io/fs"
	"net/http"
	"time"

	"github.com/morse-im/morse/web/static"
	"github.com/morse-im/morse/web/templates"
)

// New returns the application HTTP handler. It is shared by the browser shell
// and the Wails shell.
func New() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", home)
	mux.HandleFunc("GET /healthz", health)
	mux.HandleFunc("GET /demo/live", livePage)
	mux.HandleFunc("GET /demo/events", liveEvents)

	assets, err := fs.Sub(static.FS, ".")
	if err != nil {
		panic(err)
	}
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(assets))))

	return securityHeaders(mux)
}

func home(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	err := templates.Home().Render(r.Context(), w)
	if err != nil {
		http.Error(w, "render error", http.StatusInternalServerError)
	}
}

func livePage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	err := templates.Live().Render(r.Context(), w)
	if err != nil {
		http.Error(w, "render error", http.StatusInternalServerError)
	}
}

func liveEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming is not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	_, err := fmt.Fprint(w, "retry: 3000\n\n")
	if err != nil {
		return
	}
	flusher.Flush()

	if !sendLiveMessage(w, flusher, 1) {
		return
	}
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for number := 2; ; number++ {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			if !sendLiveMessage(w, flusher, number) {
				return
			}
		}
	}
}

func sendLiveMessage(w http.ResponseWriter, flusher http.Flusher, number int) bool {
	_, err := fmt.Fprintf(
		w,
		"data: <article class=\"message\"><p><strong>Live message %d.</strong> This update arrived through Server-Sent Events.</p></article>\n\n",
		number,
	)
	if err != nil {
		return false
	}
	flusher.Flush()
	return true
}

func health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok\n"))
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self'; script-src 'self'; img-src 'self' data:; connect-src 'self'; font-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}
