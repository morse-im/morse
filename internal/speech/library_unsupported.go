//go:build !windows && !darwin && !linux && !freebsd && !netbsd

package speech

import "errors"

func loadLibrary(string) (uintptr, error) {
	return 0, errors.New("speech: Prism loading is not supported on this platform")
}

func closeLibrary(uintptr) {}
