package ui

import (
	"context"
	"io"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
	"unicode"
)

type messageDownloader interface {
	Download(ctx context.Context, account, peer string, id int, start func(string, int64) io.Writer) error
}

func (reg *accountRegistry) downloadMessage(w http.ResponseWriter, r *http.Request) {
	cfg := reg.snapshot()
	service, ok := cfg.Chats.(messageDownloader)
	if !ok {
		http.Error(w, "Downloads unavailable", http.StatusServiceUnavailable)
		return
	}
	account := activeAccount(r, cfg.Accounts)
	if account == "" || account != r.PostFormValue("account") {
		http.Error(w, "Account changed. Reopen chats.", http.StatusConflict)
		return
	}
	peer := strings.TrimSpace(r.PostFormValue("peer"))
	id, err := strconv.ParseInt(r.PostFormValue("id"), 10, 32)
	if peer == "" || err != nil || id < 1 {
		http.Error(w, "Invalid message", http.StatusBadRequest)
		return
	}
	file := &attachment{ResponseWriter: w}
	err = service.Download(r.Context(), account, peer, int(id), file.start)
	if err != nil && !file.started {
		w.Header().Del("Content-Disposition")
		w.Header().Del("Content-Length")
		http.Error(w, "Could not download this document.", http.StatusBadGateway)
	}
}

type attachment struct {
	http.ResponseWriter

	started bool
}

func (a *attachment) Write(data []byte) (int, error) {
	a.started = true
	return a.ResponseWriter.Write(data)
}

func (a *attachment) start(name string, size int64) io.Writer {
	h := a.Header()
	h.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": attachmentName(name)}))
	h.Set("Content-Type", "application/octet-stream")
	h.Set("Content-Length", strconv.FormatInt(size, 10))
	h.Set("Cache-Control", "no-store")
	return a
}

func attachmentName(name string) string {
	name = path.Base(strings.ReplaceAll(name, "\\", "/"))
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, name)
	name = strings.Trim(name, " .")
	if name == "" || name == "/" {
		return "document"
	}
	return name
}
