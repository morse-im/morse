package ui

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

type fakeReader struct{ calls []string }

func (f *fakeReader) Read(text string) error {
	f.calls = append(f.calls, text)
	if text == "private" {
		return errors.New("private")
	}
	return nil
}

func (f *fakeReader) Stop() error {
	f.calls = append(f.calls, "stop")
	return nil
}

func TestReadAloudUnavailable(t *testing.T) {
	mux := http.NewServeMux()
	registerReadAloud(mux, nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/chats/read-aloud", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("missing reader returned %d", rec.Code)
	}
}

func TestReadAloudCommands(t *testing.T) {
	reader := new(fakeReader)
	mux := http.NewServeMux()
	registerReadAloud(mux, reader)
	for _, tc := range []struct {
		method, body string
		want         int
	}{
		{"GET", "", 405},
		{http.MethodPost, "action=read&text=+hello+world+", 204},
		{http.MethodPost, "action=stop", 204},
		{http.MethodPost, "action=read&text=+", 400},
		{http.MethodPost, "action=read&text=%00", 400},
		{http.MethodPost, "action=read&text=%ff", 400},
		{http.MethodPost, "action=read&text=" + strings.Repeat("x", 65537), 400},
		{http.MethodPost, "action=other", 400},
		{http.MethodPost, "action=read&text=private", 503},
	} {
		req := httptest.NewRequest(tc.method, "/chats/read-aloud", strings.NewReader(tc.body))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != tc.want || strings.Contains(rec.Body.String(), "private") {
			t.Fatalf("want %d, got %d %s", tc.want, rec.Code, rec.Body.String())
		}
	}
	if !slices.Equal(reader.calls, []string{"hello world", "stop", "private"}) {
		t.Fatalf("calls: %v", reader.calls)
	}
}
