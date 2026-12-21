package ui

import (
	"io"
	"net/http"
	"net/url"
	"strconv"
)

func audioURL(m Message, account, peer string) string {
	if !m.Voice {
		return ""
	}
	return "/chats/audio?" + url.Values{"peer": {peer}, "account": {account}, "id": {strconv.Itoa(m.ID)}}.Encode()
}

func (reg *accountRegistry) audio(w http.ResponseWriter, r *http.Request) {
	cfg := reg.snapshot()
	account, peer, ok := chatStreamTarget(w, r, cfg)
	if !ok {
		return
	}
	id, err := strconv.ParseInt(r.URL.Query().Get("id"), 10, 32)
	if err != nil || id < 1 || account != r.URL.Query().Get("account") {
		http.Error(w, "Invalid voice message", http.StatusBadRequest)
		return
	}
	service, ok := cfg.Chats.(messageDownloader)
	if !ok {
		http.Error(w, "Playback unavailable", http.StatusServiceUnavailable)
		return
	}
	started := false
	err = service.Download(r.Context(), account, peer, int(id), func(_ string, size int64) io.Writer {
		started = true
		w.Header().Set("Content-Type", "audio/ogg")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
		return w
	})
	if err != nil && !started {
		http.Error(w, "Voice unavailable", http.StatusBadGateway)
	}
}
