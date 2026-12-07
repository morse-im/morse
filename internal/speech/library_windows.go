//go:build windows

package speech

import (
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

func loadLibrary(path string) (uintptr, error) {
	dir := filepath.Dir(path)
	flags := uintptr(windows.LOAD_LIBRARY_SEARCH_DLL_LOAD_DIR | windows.LOAD_LIBRARY_SEARCH_SYSTEM32)
	for _, name := range []string{"SpeechCore.dll", "SRAL.dll", "tolk.dll", "UniversalSpeech.dll"} {
		dependency := filepath.Join(dir, name)
		_, statErr := os.Stat(dependency) // #nosec G703 -- dependency path is derived from the operator-supplied Prism directory.
		if statErr != nil {
			continue
		}
		_, loadErr := windows.LoadLibraryEx(dependency, 0, flags)
		if loadErr != nil {
			return 0, fmt.Errorf("speech: load dependency %s: %w", name, loadErr)
		}
	}
	handle, err := windows.LoadLibraryEx(path, 0, flags)
	if err != nil {
		return 0, err
	}
	return uintptr(handle), nil
}

func closeLibrary(handle uintptr) {
	_ = windows.FreeLibrary(windows.Handle(handle))
}
