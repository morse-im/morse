package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const uploadURL = "/chats/upload/abc"

type uploadService struct {
	fakeChatService

	send func(context.Context, string, string, string, int64, io.Reader, func(int64)) error
}

func (s *uploadService) SendDocument(ctx context.Context, account, peer, name string, size int64, body io.Reader, progress func(int64)) error {
	return s.send(ctx, account, peer, name, size, body, progress)
}

func uploadRequest(method string) *http.Request {
	r := httptest.NewRequest(method, uploadURL, strings.NewReader(testGreeting))
	r.Host = "127.0.0.1"
	r.Header.Set("Content-Type", "application/octet-stream")
	r.Header.Set("X-Morse-Account", testAccountID)
	r.Header.Set("X-Morse-Peer", "%40team")
	r.Header.Set("X-Morse-Name", "a%20b.txt")
	r.Header.Set("X-Morse-Csrf", testToken)
	return r
}

func TestUploadStream(t *testing.T) {
	service := new(uploadService)
	mux := http.NewServeMux()
	registerUploads(mux, &accountRegistry{cfg: Config{Accounts: []Account{{ID: testAccountID}}, Chats: service}, streams: make(map[*accountStream]struct{})})
	call := func(method string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, uploadRequest(method))
		return w
	}
	service.send = func(ctx context.Context, account, peer, name string, size int64, body io.Reader, progress func(int64)) error {
		data, err := io.ReadAll(body)
		if err != nil || account != testAccountID || peer != testPeer || name != "a b.txt" || size != 5 || string(data) != testGreeting {
			t.Fatalf("upload %s %s %s %d %s %v", account, peer, name, size, data, err)
		}
		progress(3)
		if got := call(http.MethodGet); got.Code != http.StatusOK || strings.TrimSpace(got.Body.String()) != "3" {
			t.Fatalf("progress %v", got)
		}
		if got := call(http.MethodDelete); got.Code != http.StatusNoContent || ctx.Err() == nil {
			t.Fatal("cancel did not stop upload")
		}
		return ctx.Err()
	}
	if got := call(http.MethodPost); got.Code == http.StatusNoContent {
		t.Fatal("cancelled upload reported success")
	}
	if got := call(http.MethodGet); got.Code != http.StatusNotFound {
		t.Fatal("progress retained after return")
	}
	service.send = func(context.Context, string, string, string, int64, io.Reader, func(int64)) error { return nil }
	if got := call(http.MethodPost); got.Code != http.StatusNoContent {
		t.Fatalf("retry %v", got)
	}
}

func TestUploadValidation(t *testing.T) {
	mux := http.NewServeMux()
	registerUploads(mux, &accountRegistry{cfg: Config{Accounts: []Account{{ID: testAccountID}}, Chats: new(uploadService)}, streams: make(map[*accountStream]struct{})})
	for _, change := range []func(*http.Request){func(r *http.Request) { r.ContentLength = -1 }, func(r *http.Request) { r.ContentLength = 0 }, func(r *http.Request) { r.ContentLength = 1 << 32 }, func(r *http.Request) { r.Header.Set("X-Morse-Name", "..%2Ffile") }, func(r *http.Request) { r.Header.Set("X-Morse-Account", "other") }, func(r *http.Request) { r.Header.Del("X-Morse-Peer") }} {
		r := uploadRequest(http.MethodPost)
		change(r)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code < 400 || w.Code >= 500 {
			t.Fatalf("invalid upload %v", w)
		}
	}
}

func TestUploadCSRF(t *testing.T) {
	handler := NewWithConfig(Config{Token: testToken, Accounts: []Account{{ID: testAccountID}}})
	for header, want := range map[string]int{"": http.StatusForbidden, testToken: http.StatusServiceUnavailable} {
		r := uploadRequest(http.MethodPost)
		r.AddCookie(&http.Cookie{Name: sessionCookie, Value: testToken})
		r.Header.Set("X-Morse-Csrf", header)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("upload status %d, want %d", w.Code, want)
		}
	}
}

func TestUploadCancelDuringRead(t *testing.T) {
	started := make(chan struct{})
	finished := make(chan error, 1)
	service := new(uploadService)
	service.send = func(ctx context.Context, _, _, _ string, _ int64, body io.Reader, progress func(int64)) error {
		var first [1]byte
		_, err := io.ReadFull(body, first[:])
		if err != nil {
			return err
		}
		progress(1)
		close(started)
		_, err = io.Copy(io.Discard, body)
		finished <- ctx.Err()
		return err
	}
	server := httptest.NewServer(NewWithConfig(Config{Accounts: []Account{{ID: testAccountID}}, Chats: service}))
	defer server.Close()
	reader, writer := io.Pipe()
	defer writer.Close()
	client := server.Client()
	client.Timeout = 5 * time.Second
	request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, server.URL+uploadURL, reader)
	if err != nil {
		t.Fatal(err)
	}
	request.Header = uploadRequest(http.MethodPost).Header
	request.ContentLength = 5
	go func() {
		defer reader.Close()
		response, err := client.Do(request)
		if err == nil {
			_ = response.Body.Close()
		}
	}()
	_, err = writer.Write([]byte("a"))
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("sender did not receive first byte before EOF")
	}
	requestUploadCancellation(t, client, server.URL+uploadURL)
	select {
	case err := <-finished:
		if err == nil {
			t.Fatal("request context still active")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("cancel left the sender blocked on the body")
	}
}

func requestUploadCancellation(t *testing.T, client *http.Client, url string) {
	t.Helper()
	stop, err := http.NewRequestWithContext(t.Context(), http.MethodDelete, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err := client.Do(stop)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusNoContent {
		t.Fatal(response.Status)
	}
}
