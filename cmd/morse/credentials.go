package main

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"

	"github.com/morse-im/morse/internal/store"
)

type credentials struct {
	APIID   int
	APIHash string
	Key     []byte
}

func readCredentials() (credentials, error) {
	apiID, err := strconv.Atoi(os.Getenv("MORSE_API_ID"))
	if err != nil || apiID <= 0 {
		return credentials{}, errors.New("MORSE_API_ID is missing or invalid; create an app at https://my.telegram.org/apps")
	}
	apiHash := strings.TrimSpace(os.Getenv("MORSE_API_HASH"))
	if apiHash == "" {
		return credentials{}, errors.New("MORSE_API_HASH is missing; create an app at https://my.telegram.org/apps")
	}
	key, err := readKey()
	if err != nil {
		return credentials{}, err
	}
	return credentials{APIID: apiID, APIHash: apiHash, Key: key}, nil
}

func readKey() ([]byte, error) {
	keyHex := strings.TrimSpace(os.Getenv("MORSE_DB_KEY"))
	if keyHex == "" {
		keyFile := strings.TrimSpace(os.Getenv("MORSE_DB_KEY_FILE"))
		if keyFile == "" {
			return nil, errors.New("MORSE_DB_KEY or MORSE_DB_KEY_FILE is required")
		}
		info, statErr := os.Stat(keyFile) //nolint:gosec // path is explicitly supplied by the user.
		if statErr != nil {
			return nil, fmt.Errorf("read MORSE_DB_KEY_FILE: %w", statErr)
		}
		if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
			return nil, fmt.Errorf("MORSE_DB_KEY_FILE must not be readable by group or others; run chmod 600 %s", keyFile)
		}
		data, readErr := os.ReadFile(keyFile) //nolint:gosec // path is explicitly supplied by the user.
		if readErr != nil {
			return nil, fmt.Errorf("read MORSE_DB_KEY_FILE: %w", readErr)
		}
		keyHex = strings.TrimSpace(string(data))
	}
	key, err := hex.DecodeString(keyHex)
	if err != nil || len(key) != 32 {
		return nil, errors.New("the archive key must be exactly 64 hexadecimal characters (32 bytes)")
	}
	return key, nil
}

func openArchive(path string, key []byte) (*store.Store, error) {
	return openArchiveContext(context.Background(), path, key)
}

func openArchiveContext(ctx context.Context, path string, key []byte) (*store.Store, error) {
	return store.Open(ctx, store.Config{Path: path, Key: key})
}
