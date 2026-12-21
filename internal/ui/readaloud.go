package ui

import (
	"net/http"
	"strings"
	"unicode/utf8"
)

// ReadAloud controls explicit requests to speak a chat message locally.
type ReadAloud interface {
	Read(text string) error
	Stop() error
}

func registerReadAloud(mux *http.ServeMux, reader ReadAloud) {
	mux.HandleFunc("POST /chats/read-aloud", func(w http.ResponseWriter, r *http.Request) {
		if reader == nil {
			http.Error(w, "Speech unavailable", http.StatusServiceUnavailable)
			return
		}
		var err error
		switch r.PostFormValue("action") {
		case "read":
			text := strings.TrimSpace(r.PostFormValue("text"))
			if text == "" || len(text) > 64*1024 || strings.ContainsRune(text, 0) || !utf8.ValidString(text) {
				http.Error(w, "Invalid speech text", http.StatusBadRequest)
				return
			}
			err = reader.Read(text)
		case "stop":
			err = reader.Stop()
		default:
			http.Error(w, "Unknown speech command", http.StatusBadRequest)
			return
		}
		if err != nil {
			http.Error(w, "Speech unavailable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}
