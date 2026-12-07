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
	defer func() { _ = engine.CloseWithoutStop() }()

	err = configureSpeech(engine, *rate, *volume)
	if err != nil {
		return err
	}
	err = engine.Speak(message, true)
	if err != nil {
		return fmt.Errorf("speak: %w", err)
	}
	fmt.Printf("Speaking with %s %s\n", engine.BackendName(), engine.Version())
	waitForSpeech(engine)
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

func waitForSpeech(engine *speech.Engine) {
	if engine.Features()&featureIsSpeaking == 0 {
		// Screen-reader backends queue output inside the screen reader. Give
		// the queue a short grace period, then release Prism without calling
		// backendStop; the screen reader continues with its own queue.
		time.Sleep(500 * time.Millisecond)
		return
	}
	for {
		speaking, err := engine.Speaking()
		if err != nil || !speaking {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
}
