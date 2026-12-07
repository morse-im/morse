package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadMessagePreservesWhitespace(t *testing.T) {
	message, err := readMessage("  hello\n", "")
	if err != nil {
		t.Fatal(err)
	}
	if message != "  hello\n" {
		t.Fatalf("message = %q, want original whitespace", message)
	}
}

func TestReadMessageRejectsBothSources(t *testing.T) {
	_, err := readMessage("hello", "message.txt")
	if err == nil {
		t.Fatal("readMessage accepted both -text and -text-file")
	}
}

func TestReadMessageRejectsLongText(t *testing.T) {
	_, err := readMessage(strings.Repeat("a", 4097), "")
	if err == nil {
		t.Fatal("readMessage accepted text over 4096 characters")
	}
}

func TestReadMessageReadsFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "message.txt")
	err := os.WriteFile(path, []byte("file text"), 0o600)
	if err != nil {
		t.Fatal(err)
	}
	message, err := readMessage("", path)
	if err != nil {
		t.Fatal(err)
	}
	if message != "file text" {
		t.Fatalf("message = %q, want %q", message, "file text")
	}
}
