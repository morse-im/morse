//go:build windows

package speech

import (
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
		target := filepath.Join(dir, entry.Name())
		info, statErr := os.Stat(target)
		if statErr == nil && info.Size() == int64(len(data)) {
			continue
		}
		temp := target + ".tmp"
		if writeErr := os.WriteFile(temp, data, 0o600); writeErr != nil {
			return "", fmt.Errorf("speech: write %s: %w", entry.Name(), writeErr)
		}
		if renameErr := os.Rename(temp, target); renameErr != nil {
			return "", fmt.Errorf("speech: install %s: %w", entry.Name(), renameErr)
		}
	}
	return filepath.Join(dir, "prism.dll"), nil
}
