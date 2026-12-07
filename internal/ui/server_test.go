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
		`<main id="main" tabindex="-1" aria-label="Main content">`,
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
		"hx-config='{\"sse\":{\"reconnect\":false}}'",
		"hx-sse:connect=\"/demo/events\"",
		"hx-target=\"#message-list\"",
		"<ol id=\"message-list\" aria-label=\"Live messages\">",
		"role=\"log\"",
		"aria-live=\"polite\"",
		"<noscript>",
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
			if !strings.Contains(line, "Live message 1") || !strings.Contains(line, "<li>") {
				t.Fatalf("first event = %q", line)
			}
			return
		}
	}
	t.Fatal("no SSE data event received")
}

func TestLiveEventsResumeFromLastEventID(t *testing.T) {
	server := httptest.NewServer(New())
	t.Cleanup(server.Close)

	request, err := http.NewRequest(http.MethodGet, server.URL+"/demo/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Last-Event-ID", "2")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()

	reader := bufio.NewReader(response.Body)
	for range 10 {
		line, readErr := reader.ReadString('\n')
		if readErr != nil {
			t.Fatal(readErr)
		}
		if strings.HasPrefix(line, "data: ") {
			if !strings.Contains(line, "Live message 3") || strings.Contains(line, "Live message 2") {
				t.Fatalf("resumed event = %q", line)
			}
			return
		}
	}
	t.Fatal("no resumed SSE data event received")
}

func TestNotFound(t *testing.T) {
	server := httptest.NewServer(New())
	t.Cleanup(server.Close)

	response, err := http.Get(server.URL + "/missing")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.StatusCode, http.StatusNotFound)
	}
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "Page not found") || !strings.Contains(string(body), "href=\"/\"") {
		t.Fatalf("unexpected 404 page: %s", body)
	}
}

func TestRejectsNonLoopbackHost(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "http://evil.example/", nil)
	request.Host = "evil.example"
	response := httptest.NewRecorder()
	New().ServeHTTP(response, request)
	if response.Code != http.StatusMisdirectedRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusMisdirectedRequest)
	}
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
