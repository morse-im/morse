package ui

import (
	"bufio"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHome(t *testing.T) {
	server := httptest.NewServer(New())
	t.Cleanup(server.Close)

	response, err := http.Get(server.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.StatusCode, http.StatusOK)
	}
	if got := response.Header.Get("Content-Security-Policy"); !strings.Contains(got, "default-src 'self'") {
		t.Fatalf("CSP header = %q", got)
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	page := string(body)
	for _, want := range []string{
		`<main id="main" tabindex="-1">`,
		"<h1>MORSE</h1>",
		"Skip to main content",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page does not contain %q", want)
		}
	}
}

func TestLivePage(t *testing.T) {
	server := httptest.NewServer(New())
	t.Cleanup(server.Close)

	response, err := http.Get(server.URL + "/demo/live")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	page := string(body)
	for _, want := range []string{
		"hx-ext=\"sse\"",
		"hx-sse:connect=\"/demo/events\"",
		"role=\"log\"",
		"aria-live=\"polite\"",
		"/static/htmx.min.js",
		"/static/hx-sse.min.js",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("live page does not contain %q", want)
		}
	}
}

func TestLiveEvents(t *testing.T) {
	server := httptest.NewServer(New())
	t.Cleanup(server.Close)

	response, err := http.Get(server.URL + "/demo/events")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()

	if got := response.Header.Get("Content-Type"); !strings.HasPrefix(got, "text/event-stream") {
		t.Fatalf("content type = %q, want text/event-stream", got)
	}

	reader := bufio.NewReader(response.Body)
	for range 10 {
		line, readErr := reader.ReadString('\n')
		if readErr != nil {
			t.Fatal(readErr)
		}
		if strings.HasPrefix(line, "data: ") {
			if !strings.Contains(line, "Live message 1") {
				t.Fatalf("first event = %q", line)
			}
			return
		}
	}
	t.Fatal("no SSE data event received")
}

func TestHealth(t *testing.T) {
	server := httptest.NewServer(New())
	t.Cleanup(server.Close)

	response, err := http.Get(server.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "ok\n" {
		t.Fatalf("body = %q, want %q", string(body), "ok\n")
	}
}

func TestStaticStyles(t *testing.T) {
	server := httptest.NewServer(New())
	t.Cleanup(server.Close)

	response, err := http.Get(server.URL + "/static/styles.css")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.StatusCode, http.StatusOK)
	}
	if got := response.Header.Get("Content-Type"); !strings.Contains(got, "text/css") {
		t.Fatalf("content type = %q", got)
	}
}
