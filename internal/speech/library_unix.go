//go:build darwin || linux || freebsd || netbsd

package speech

import "github.com/ebitengine/purego"

func loadLibrary(path string) (uintptr, error) {
	return purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_GLOBAL)
}

func closeLibrary(handle uintptr) {
	_ = purego.Dlclose(handle)
}
