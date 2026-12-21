package ui

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type documentSender interface {
	SendDocument(ctx context.Context, account, peer, name string, size int64, body io.Reader, progress func(int64)) error
}

type activeUpload struct {
	accountStream

	bytes int64
}

type uploads struct {
	*accountRegistry

	active map[string]*activeUpload // guarded by the registry lock alongside account streams
}

func registerUploads(mux *http.ServeMux, reg *accountRegistry) {
	u := &uploads{accountRegistry: reg, active: make(map[string]*activeUpload)}
	mux.HandleFunc("POST /chats/upload/{id}", u.send)
	mux.HandleFunc("GET /chats/upload/{id}", u.control)
	mux.HandleFunc("DELETE /chats/upload/{id}", u.control)
}

func (u *uploads) control(w http.ResponseWriter, r *http.Request) {
	u.mu.Lock()
	file := u.active[r.PathValue("id")]
	if file == nil || file.account != activeAccount(r, u.cfg.Accounts) {
		u.mu.Unlock()
		http.NotFound(w, r)
		return
	}
	n := file.bytes
	u.mu.Unlock()
	if r.Method == http.MethodDelete {
		file.cancel()
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	_, _ = fmt.Fprintln(w, n)
}

func uploadHeader(r *http.Request, key string) string {
	value, err := url.PathUnescape(r.Header.Get("X-Morse-" + key))
	if err != nil || !utf8.ValidString(value) || strings.IndexFunc(value, unicode.IsControl) >= 0 {
		return ""
	}
	return strings.TrimSpace(value)
}

func (u *uploads) begin(r *http.Request, file *activeUpload) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	id := r.PathValue("id")
	if file.account == "" || file.account != activeAccount(r, u.cfg.Accounts) || u.active[id] != nil {
		return false
	}
	u.active[id] = file
	u.streams[&file.accountStream] = struct{}{}
	return true
}

func invalidDocumentName(name string) bool {
	return name == "" || name == "." || name == ".." || strings.ContainsAny(name, "/\\") || len(name) > 255
}

func (u *uploads) send(w http.ResponseWriter, r *http.Request) {
	name, peer := uploadHeader(r, "Name"), uploadHeader(r, "Peer")
	if peer == "" || invalidDocumentName(name) {
		http.Error(w, "Invalid document or chat.", http.StatusBadRequest)
		return
	}
	if r.ContentLength <= 0 || r.ContentLength > 2000<<20 || r.Header.Get("Content-Type") != "application/octet-stream" {
		http.Error(w, "Send a document between 1 byte and 2000 MiB.", http.StatusBadRequest)
		return
	}
	sender, ok := u.snapshot().Chats.(documentSender)
	if !ok {
		http.Error(w, "Document sending unavailable.", http.StatusServiceUnavailable)
		return
	}
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	file := &activeUpload{account: uploadHeader(r, "Account"), cancel: cancel}
	if !u.begin(r, file) {
		http.Error(w, "Account changed or upload already active.", http.StatusConflict)
		return
	}
	defer func() {
		u.mu.Lock()
		delete(u.active, r.PathValue("id"))
		delete(u.streams, &file.accountStream)
		u.mu.Unlock()
	}()
	// Override the server's short form deadline and interrupt a blocked body read on cancellation.
	controller := http.NewResponseController(w)
	_ = controller.SetReadDeadline(time.Now().Add(2 * time.Hour))
	done := make(chan struct{})
	stop := context.AfterFunc(ctx, func() { _ = controller.SetReadDeadline(time.Now()); close(done) })
	err := sender.SendDocument(ctx, file.account, peer, name, r.ContentLength, r.Body, func(n int64) {
		u.mu.Lock()
		file.bytes = max(file.bytes, n)
		u.mu.Unlock()
	})
	if !stop() {
		<-done
	}
	if err != nil {
		http.Error(w, "Document delivery not confirmed.", http.StatusBadGateway)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
