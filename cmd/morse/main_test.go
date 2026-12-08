package main

import (
	"io"
	"net/http"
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
}
