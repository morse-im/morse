//go:build windows

package speech

import (
	"os"
	"path/filepath"
	"syscall"
)

func loadLibrary(path string) (uintptr, error) {
	dir := filepath.Dir(path)
	for _, name := range []string{"SpeechCore.dll", "SRAL.dll", "tolk.dll", "UniversalSpeech.dll"} {
		dependency := filepath.Join(dir, name)
		_, statErr := os.Stat(dependency) // #nosec G703 -- dependency path is derived from the operator-supplied Prism directory.
		if statErr == nil {
			_, _ = syscall.LoadLibrary(dependency)
		}
	}
	handle, err := syscall.LoadLibrary(path)
	if err != nil {
		return 0, err
	}
	return uintptr(handle), nil
}

func closeLibrary(handle uintptr) {
	_ = syscall.FreeLibrary(syscall.Handle(handle))
}
