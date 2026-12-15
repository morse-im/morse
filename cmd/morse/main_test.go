package main

import (
	"io"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"testing"
)

func TestSanitizedEnvDropsLowercaseMorseSecrets(t *testing.T) {
	t.Setenv("morse_db_key", "secret")
	for _, entry := range sanitizedEnv() {
		key, _, _ := strings.Cut(entry, "=")
		if strings.EqualFold(key, "morse_db_key") {
			t.Fatal("sanitizedEnv leaked a lowercase MORSE secret")
		}
	}
}

func TestLocalServerServesHealth(t *testing.T) {
	server, err := newLocalServer("127.0.0.1:0", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		closeErr := server.Close()
		if closeErr != nil {
			t.Errorf("close local server: %v", closeErr)
		}
	})

	response, err := http.Get(server.BaseURL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "ok\n" {
		t.Fatalf("health body = %q", body)
	}

	response, err = http.Get(server.BaseURL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("tokenless status = %d, want %d", response.StatusCode, http.StatusUnauthorized)
	}

	jar, jarErr := cookiejar.New(nil)
	if jarErr != nil {
		t.Fatal(jarErr)
	}
	client := &http.Client{Jar: jar}
	response, err = client.Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("token status = %d, want %d", response.StatusCode, http.StatusOK)
	}
}

func TestOpenChatsByDefault(t *testing.T) {
	t.Setenv("MORSE_API_ID", "")
	_, chats, _, err := loadUIServices()
	if err == nil || chats != nil {
		t.Error("unconfigured service must be unavailable")
	}
	server, err := newLocalServer("127.0.0.1:0", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = server.Close() }()
	if server.URL != server.URLFor("/chats") {
		t.Error("launch did not open chats")
	}
}
