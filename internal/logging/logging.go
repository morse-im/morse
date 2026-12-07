// Package logging configures MORSE's structured logs and rotation.
//
// Logs are JSON lines written to a rotating file. Message text, session
// material and encryption keys must never be logged; use Redact for values
// that might contain them.
package logging

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/rs/zerolog"
	"gopkg.in/natefinch/lumberjack.v2"
)

// Config controls the log file and its rotation.
type Config struct {
	// Dir is the directory for morse.log. It is created with mode 0700.
	Dir string
	// Level is a zerolog level name: trace, debug, info, warn, error, fatal,
	// panic or disabled. Empty means info.
	Level string
	// Console mirrors logs to stderr with human-readable formatting.
	Console bool
	// MaxSizeMB is the rotation threshold. Zero means 10 MB.
	MaxSizeMB int
	// MaxBackups is the number of rotated files to keep. Zero means 5.
	MaxBackups int
	// MaxAgeDays removes rotated files older than this. Zero means 30 days.
	MaxAgeDays int
	// Compress gzips rotated files.
	Compress bool
}

// Logger owns the zerolog logger and the rotating file writer.
type Logger struct {
	zerolog.Logger

	file *lumberjack.Logger
}

func probeLogFile(path string) error {
	probe, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600) // #nosec G304 -- path is built from the configured log directory.
	if err != nil {
		return fmt.Errorf("logging: open log file: %w", err)
	}
	closeErr := probe.Close()
	if closeErr != nil {
		return fmt.Errorf("logging: close log file: %w", closeErr)
	}
	return nil
}

func defaultInt(value, fallback int) int {
	if value == 0 {
		return fallback
	}
	return value
}

func tightenPermissions(dir, logPath string, created bool) error {
	if created {
		err := os.Chmod(dir, 0o700) // #nosec G302 -- 0700 is not group/world accessible.
		if err != nil {
			return fmt.Errorf("logging: tighten directory permissions: %w", err)
		}
	}
	err := os.Chmod(logPath, 0o600) // #nosec G302 -- 0600 is the restrictive mode.
	if err != nil {
		return fmt.Errorf("logging: tighten log permissions: %w", err)
	}
	return nil
}

// New creates the log directory, opens the rotating writer and returns a
// structured logger.
func New(cfg Config) (*Logger, error) {
	if cfg.Dir == "" {
		return nil, errors.New("logging: directory is required")
	}
	_, statErr := os.Stat(cfg.Dir)
	created := errors.Is(statErr, os.ErrNotExist)
	err := os.MkdirAll(cfg.Dir, 0o700)
	if err != nil {
		return nil, fmt.Errorf("logging: create directory: %w", err)
	}

	level := zerolog.InfoLevel
	if cfg.Level != "" {
		parsed, err := zerolog.ParseLevel(cfg.Level)
		if err != nil {
			return nil, fmt.Errorf("logging: parse level %q: %w", cfg.Level, err)
		}
		level = parsed
	}

	maxSize := defaultInt(cfg.MaxSizeMB, 10)
	maxBackups := defaultInt(cfg.MaxBackups, 5)
	maxAgeDays := defaultInt(cfg.MaxAgeDays, 30)
	logPath := filepath.Join(cfg.Dir, "morse.log")
	probeErr := probeLogFile(logPath)
	if probeErr != nil {
		return nil, probeErr
	}
	chmodErr := tightenPermissions(cfg.Dir, logPath, created)
	if chmodErr != nil {
		return nil, chmodErr
	}
	file := &lumberjack.Logger{
		Filename:   logPath,
		MaxSize:    maxSize,
		MaxBackups: maxBackups,
		MaxAge:     maxAgeDays,
		Compress:   cfg.Compress,
		LocalTime:  true,
	}

	var writer io.Writer = file
	if cfg.Console {
		console := zerolog.ConsoleWriter{
			Out:        os.Stderr,
			TimeFormat: time.RFC3339,
			NoColor:    true,
		}
		writer = io.MultiWriter(file, console)
	}

	return &Logger{
		Logger: zerolog.New(writer).Level(level).With().
			Timestamp().
			Str("app", "morse").
			Logger(),
		file: file,
	}, nil
}

// Close flushes and closes the rotating log file.
func (l *Logger) Close() error {
	if l.file == nil {
		return nil
	}
	return l.file.Close()
}

// Redact returns a placeholder for values that must never reach logs.
func Redact(value string) string {
	if value == "" {
		return ""
	}
	return "[redacted]"
}
