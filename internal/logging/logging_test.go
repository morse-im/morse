package logging

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testLogLevel = "info"

func TestNewRejectsUnopenableLogPath(t *testing.T) {
	dir := t.TempDir()
	err := os.Mkdir(filepath.Join(dir, "morse.log"), 0o700)
	if err != nil {
		t.Fatal(err)
	}
	_, err = New(Config{Dir: dir, Level: testLogLevel})
	if err == nil {
		t.Fatal("New() succeeded with a directory at the log path")
	}
}

func TestLoggerWritesJSONAndFiltersLevels(t *testing.T) {
	dir := t.TempDir()
	logger, err := New(Config{Dir: dir, Level: testLogLevel})
	if err != nil {
		t.Fatal(err)
	}
	logger.Debug().Msg("hidden")
	logger.Info().Str("component", "test").Msg("hello")
	err = logger.Close()
	if err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filepath.Join(dir, "morse.log"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, []byte("hidden")) {
		t.Fatal("debug message appeared in an info-level log")
	}
	for _, want := range []string{`"message":"hello"`, `"component":"test"`, `"app":"morse"`} {
		if !bytes.Contains(data, []byte(want)) {
			t.Fatalf("log does not contain %q: %s", want, data)
		}
	}
}

func TestLoggerRotates(t *testing.T) {
	dir := t.TempDir()
	logger, err := New(Config{Dir: dir, Level: "info", MaxSizeMB: 1, MaxBackups: 1})
	if err != nil {
		t.Fatal(err)
	}
	payload := strings.Repeat("x", 1024)
	for range 2048 {
		logger.Info().Str("payload", payload).Msg("rotate")
	}
	err = logger.Close()
	if err != nil {
		t.Fatal(err)
	}

	files, err := filepath.Glob(filepath.Join(dir, "morse-*.log"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("expected at least one rotated log file")
	}
}

func TestRedact(t *testing.T) {
	if Redact("") != "" {
		t.Fatal("empty value should stay empty")
	}
	if Redact("secret") != "[redacted]" {
		t.Fatal("non-empty value should be redacted")
	}
}
