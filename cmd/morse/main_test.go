package main

import (
	"io"
	"net/http"
	"testing"
)

func TestLocalServerServesHealth(t *testing.T) {
	server, err := newLocalServer("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		closeErr := server.Close()
		if closeErr != nil {
			t.Errorf("close local server: %v", closeErr)
		}
	})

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
		t.Fatalf("health body = %q", body)
	}
}
