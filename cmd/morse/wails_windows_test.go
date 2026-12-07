//go:build windows

package main

import "testing"

func TestRedactedURLRemovesQueryAndFragment(t *testing.T) {
	got := redactedURL("https://example.test/mini?start=secret#tgWebAppData=secret")
	want := "https://example.test"
	if got != want {
		t.Fatalf("redactedURL = %q, want %q", got, want)
	}
}

func TestRedactedURLRemovesUserInfoAndPath(t *testing.T) {
	got := redactedURL("https://user:pass@example.test/private/token?start=secret#fragment")
	want := "https://example.test"
	if got != want {
		t.Fatalf("redactedURL = %q, want %q", got, want)
	}
}

func TestRedactedURLRejectsRelativeInput(t *testing.T) {
	if got := redactedURL("/demo/live?token=secret"); got != "<invalid URL>" {
		t.Fatalf("redactedURL = %q, want invalid marker", got)
	}
}
