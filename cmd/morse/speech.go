package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/morse-im/morse/internal/speech"
)

const featureIsSpeaking uint64 = 1 << 6

func handleSpeech(args []string) bool {
	if len(args) == 0 || args[0] != "speech" {
		return false
	}
	err := runSpeech(args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "morse:", err)
		os.Exit(1)
	}
	return true
}

func runSpeech(args []string) error {
	flags := flag.NewFlagSet("morse speech", flag.ExitOnError)
	rate := flags.Float64("rate", 0, "speech rate (0 keeps the backend default)")
	volume := flags.Float64("volume", 0, "volume from 0 to 1 (0 keeps the backend default)")
	textFile := flags.String("text-file", "", "read the text from a protected file")
	err := flags.Parse(args)
	if err != nil {
		return err
	}
	message, messageErr := speechMessage(*textFile, flags.Args())
	if messageErr != nil {
		return messageErr
	}

	engine, err := speech.OpenDefault()
	if err != nil {
		return err
	}
	defer func() { _ = engine.Close() }()

	err = configureSpeech(engine, *rate, *volume)
	if err != nil {
		return err
	}
	err = engine.Speak(message, true)
	if err != nil {
		return fmt.Errorf("speak: %w", err)
	}
	fmt.Printf("Speaking with %s %s\n", engine.BackendName(), engine.Version())
	waitForSpeech(engine, message)
	return nil
}

func speechMessage(textFile string, args []string) (string, error) {
	message := strings.TrimSpace(strings.Join(args, " "))
	if textFile == "" {
		if message == "" {
			return "", errors.New("text or -text-file is required")
		}
		return message, nil
	}
	if message != "" {
		return "", errors.New("use either positional text or -text-file, not both")
	}
	info, statErr := os.Stat(textFile)
	if statErr != nil {
		return "", fmt.Errorf("read -text-file: %w", statErr)
	}
	if info.Size() > 64*1024 {
		return "", errors.New("-text-file is too large")
	}
	data, err := os.ReadFile(textFile) // #nosec G304 -- path is the user's explicit -text-file.
	if err != nil {
		return "", fmt.Errorf("read -text-file: %w", err)
	}
	message = strings.TrimSpace(string(data))
	if message == "" {
		return "", errors.New("text or -text-file is required")
	}
	return message, nil
}

func configureSpeech(engine *speech.Engine, rate, volume float64) error {
	if rate != 0 {
		err := engine.SetRate(float32(rate))
		if errors.Is(err, speech.ErrNotImplemented) {
			fmt.Fprintln(os.Stderr, "morse: this backend controls speech rate itself")
		} else if err != nil {
			return fmt.Errorf("set rate: %w", err)
		}
	}
	if volume != 0 {
		err := engine.SetVolume(float32(volume))
		if errors.Is(err, speech.ErrNotImplemented) {
			fmt.Fprintln(os.Stderr, "morse: this backend controls volume itself")
		} else if err != nil {
			return fmt.Errorf("set volume: %w", err)
		}
	}
	return nil
}

func waitForSpeech(engine *speech.Engine, message string) {
	if engine.Features()&featureIsSpeaking != 0 {
		time.Sleep(250 * time.Millisecond)
		deadline := time.Now().Add(10 * time.Minute)
		for time.Now().Before(deadline) {
			speaking, err := engine.Speaking()
			if err != nil {
				break
			}
			if !speaking {
				return
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	// Screen-reader output and backends without IsSpeaking return immediately
	// from Speak. Keep the engine alive long enough for the queued speech.
	time.Sleep(speechDuration(engine, message))
}

func speechDuration(engine *speech.Engine, message string) time.Duration {
	words := len(strings.Fields(message))
	if words == 0 {
		words = 1
	}
	rate := 1.0
	value, rateErr := engine.Rate()
	if rateErr == nil && value > 0 {
		rate = float64(value)
	}
	seconds := float64(words)*60/(200*rate) + 1
	if seconds < 1 {
		seconds = 1
	}
	if seconds > 600 {
		seconds = 600
	}
	return time.Duration(seconds * float64(time.Second))
}
