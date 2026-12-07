//go:build windows

package speech

import (
	"crypto/sha256"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// BundledPrismVersion is the Prism release embedded in this build.
const BundledPrismVersion = "0.18.4"

//go:embed binaries/*.dll
var prismBinaries embed.FS

func bundledPrismPath() (string, error) {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("speech: locate cache directory: %w", err)
	}
	dir := filepath.Join(cacheDir, "morse", "prism", BundledPrismVersion)
	err = os.MkdirAll(dir, 0o700)
	if err != nil {
		return "", fmt.Errorf("speech: create Prism cache: %w", err)
	}

	entries, err := prismBinaries.ReadDir("binaries")
	if err != nil {
		return "", fmt.Errorf("speech: read embedded Prism: %w", err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".dll") {
			continue
		}
		data, readErr := prismBinaries.ReadFile("binaries/" + entry.Name())
		if readErr != nil {
			return "", fmt.Errorf("speech: read embedded %s: %w", entry.Name(), readErr)
		}
		installErr := installBundledFile(dir, entry.Name(), data)
		if installErr != nil {
			return "", installErr
		}
	}
	return filepath.Join(dir, "prism.dll"), nil
}

func installBundledFile(dir, name string, data []byte) error {
	target := filepath.Join(dir, name)
	want := sha256.Sum256(data)
	existing, readErr := os.ReadFile(target) // #nosec G304 -- target is a fixed cache path plus an embedded filename.
	if readErr == nil && sha256.Sum256(existing) == want {
		return nil
	}
	temp, createErr := os.CreateTemp(dir, name+".tmp-*")
	if createErr != nil {
		return fmt.Errorf("speech: create temporary %s: %w", name, createErr)
	}
	tempName := temp.Name()
	defer func() { _ = os.Remove(tempName) }()
	_, writeErr := temp.Write(data)
	if writeErr == nil {
		writeErr = temp.Sync()
	}
	if closeErr := temp.Close(); writeErr == nil {
		writeErr = closeErr
	}
	if writeErr != nil {
		return fmt.Errorf("speech: write %s: %w", name, writeErr)
	}
	renameErr := os.Rename(tempName, target)
	if renameErr != nil {
		return fmt.Errorf("speech: install %s: %w", name, renameErr)
	}
	return nil
}
