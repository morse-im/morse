package ui

import (
	"encoding/json"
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

type fakeController struct {
	*fakeReader

	paused, resumed int
	rate            float64
	volume          float64
	voice           int
}

func (f *fakeController) Pause() error {
	f.paused++
	return nil
}

func (f *fakeController) Resume() error {
	f.resumed++
	return nil
}

func (f *fakeController) Controls() (SpeechControls, error) {
	return SpeechControls{
		CanPause: true, CanResume: true, CanRate: true, CanVolume: true, CanVoice: true,
		Rate: 1.25, Volume: 0.5, Voice: 7, Voices: []SpeechVoice{{ID: 7, Name: "Voice", Language: "en"}},
	}, nil
}

func (f *fakeController) SetRate(rate float64) error {
	f.rate = rate
	return nil
}

func (f *fakeController) SetVolume(volume float64) error {
	f.volume = volume
	return nil
}

func (f *fakeController) SetVoice(id int) error {
	f.voice = id
	return nil
}

func speechPOST(mux *http.ServeMux, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/chats/read-aloud", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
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
		{"GET", "", 503},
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

func TestReadAloudControls(t *testing.T) {
	reader := &fakeController{fakeReader: new(fakeReader)}
	mux := http.NewServeMux()
	registerReadAloud(mux, reader)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/chats/read-aloud", nil))
	if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != testNoStore {
		t.Fatalf("controls: %d %s", rec.Code, rec.Body.String())
	}
	var controls SpeechControls
	err := json.Unmarshal(rec.Body.Bytes(), &controls)
	if err != nil || !controls.CanRate || controls.Voice != 7 || len(controls.Voices) != 1 || controls.Voices[0].Name != "Voice" {
		t.Fatalf("controls = %+v err = %v", controls, err)
	}
}

func TestReadAloudSettings(t *testing.T) {
	reader := &fakeController{fakeReader: new(fakeReader)}
	mux := http.NewServeMux()
	registerReadAloud(mux, reader)
	for _, tc := range []struct {
		body string
		want int
	}{
		{"action=pause", 204},
		{"action=resume", 204},
		{"action=rate&value=1.4", 204},
		{"action=volume&value=0.6", 204},
		{"action=voice&value=3", 204},
		{"action=rate&value=abc", 400},
		{"action=rate", 400},
		{"action=volume&value=1.5", 400},
		{"action=volume&value=-0.1", 400},
		{"action=voice&value=-1", 400},
		{"action=voice&value=x", 400},
		{"action=bad", 400},
	} {
		if rec := speechPOST(mux, tc.body); rec.Code != tc.want {
			t.Fatalf("%s: got %d, want %d", tc.body, rec.Code, tc.want)
		}
	}
	if reader.paused != 1 || reader.resumed != 1 || reader.rate != 1.4 || reader.volume != 0.6 || reader.voice != 3 {
		t.Fatalf("settings not applied: %+v", reader)
	}
}

func TestReadAloudControlsUnavailable(t *testing.T) {
	mux := http.NewServeMux()
	registerReadAloud(mux, new(fakeReader))
	for _, tc := range []struct {
		method, body string
		want         int
	}{
		{http.MethodGet, "", http.StatusServiceUnavailable},
		{http.MethodPost, "action=pause", http.StatusServiceUnavailable},
		{http.MethodPost, "action=rate&value=1", http.StatusServiceUnavailable},
	} {
		req := httptest.NewRequest(tc.method, "/chats/read-aloud", strings.NewReader(tc.body))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Fatalf("%s %s: got %d, want %d", tc.method, tc.body, rec.Code, tc.want)
		}
	}
}

func TestReadAloudFromHereText(t *testing.T) {
	reader := new(fakeReader)
	mux := http.NewServeMux()
	registerReadAloud(mux, reader)
	rec := speechPOST(mux, "action=read&text=first+message%0Asecond+message")
	if rec.Code != http.StatusNoContent || !slices.Equal(reader.calls, []string{"first message\nsecond message"}) {
		t.Fatalf("status = %d, calls = %v", rec.Code, reader.calls)
	}
}
