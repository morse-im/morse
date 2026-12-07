package main

import (
	"context"
	"encoding/hex"
	"errors"
	"os"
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
	key, err := hex.DecodeString(strings.TrimSpace(os.Getenv("MORSE_DB_KEY")))
	if err != nil || len(key) != 32 {
		return credentials{}, errors.New("MORSE_DB_KEY must be exactly 64 hexadecimal characters (32 bytes)")
	}
	return credentials{APIID: apiID, APIHash: apiHash, Key: key}, nil
}

func openArchive(path string, key []byte) (*store.Store, error) {
	return store.Open(context.Background(), store.Config{Path: path, Key: key})
}
