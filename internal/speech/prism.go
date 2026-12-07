// Package speech is the Prism speech bridge.
//
// Prism is loaded dynamically at runtime through purego, so desktop builds do
// not need cgo and do not link a C toolchain. The Prism shared library and its
// backend DLLs must be shipped next to the executable (or pointed to by
// MORSE_PRISM_LIB).
package speech

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/ebitengine/purego"
)

// ErrUnavailable means no Prism library could be loaded.
var ErrUnavailable = errors.New("speech: Prism is unavailable")

// Engine owns a Prism context and the best available backend.
type Engine struct {
	api     *api
	library uintptr
	context uintptr
	backend uintptr
	name    string

	mu     sync.Mutex
	closed bool
}

type api struct {
	versionString func() string

	init        func(uintptr) uintptr
	shutdown    func(uintptr)
	createBest  func(uintptr) uintptr
	backendFree func(uintptr)

	backendName       func(uintptr) string
	backendSpeak      func(uintptr, string, uint8) int32
	backendStop       func(uintptr) int32
	backendPause      func(uintptr) int32
	backendResume     func(uintptr) int32
	backendIsSpeaking func(uintptr, *uint8) int32
	backendSetRate    func(uintptr, float32) int32
	backendGetRate    func(uintptr, *float32) int32
	backendSetVolume  func(uintptr, float32) int32
	backendGetVolume  func(uintptr, *float32) int32
	backendSetVoice   func(uintptr, uintptr) int32
	backendGetVoice   func(uintptr, *uintptr) int32
	errorString       func(int32) string
}

// Open loads Prism from path and selects the best available backend.
func Open(path string) (*Engine, error) {
	if path == "" {
		return nil, ErrUnavailable
	}

	library, err := loadLibrary(path)
	if err != nil {
		return nil, fmt.Errorf("speech: load %s: %w", path, err)
	}

	binding, err := bind(library)
	if err != nil {
		closeLibrary(library)
		return nil, err
	}

	context := binding.init(0)
	if context == 0 {
		closeLibrary(library)
		return nil, errors.New("speech: prism_init returned NULL")
	}

	backend := binding.createBest(context)
	if backend == 0 {
		binding.shutdown(context)
		closeLibrary(library)
		return nil, errors.New("speech: no Prism speech backend is available")
	}

	return &Engine{
		api:     binding,
		library: library,
		context: context,
		backend: backend,
		name:    binding.backendName(backend),
	}, nil
}

// OpenDefault looks for Prism next to the executable or at MORSE_PRISM_LIB.
func OpenDefault() (*Engine, error) {
	if path := os.Getenv("MORSE_PRISM_LIB"); path != "" {
		return Open(path)
	}

	executable, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("speech: locate executable: %w", err)
	}
	dir := filepath.Dir(executable)

	var names []string
	switch runtime.GOOS {
	case "windows":
		names = []string{"prism.dll"}
	case "darwin":
		names = []string{"libprism.dylib", "prism.dylib"}
	default:
		names = []string{"libprism.so", "prism.so"}
	}
	for _, name := range names {
		path := filepath.Join(dir, name)
		_, statErr := os.Stat(path)
		if statErr == nil {
			return Open(path)
		}
	}
	return nil, ErrUnavailable
}

// BackendName reports the backend Prism selected.
func (e *Engine) BackendName() string {
	return e.name
}

// Version reports the Prism library version.
func (e *Engine) Version() string {
	return e.api.versionString()
}

// Speak sends text to the active backend. When interrupt is true, current
// speech is stopped first.
func (e *Engine) Speak(text string, interrupt bool) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return ErrUnavailable
	}
	return e.api.err(e.api.backendSpeak(e.backend, text, boolByte(interrupt)))
}

// Stop stops current speech.
func (e *Engine) Stop() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return ErrUnavailable
	}
	return e.api.err(e.api.backendStop(e.backend))
}

// Pause pauses current speech.
func (e *Engine) Pause() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return ErrUnavailable
	}
	return e.api.err(e.api.backendPause(e.backend))
}

// Resume resumes paused speech.
func (e *Engine) Resume() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return ErrUnavailable
	}
	return e.api.err(e.api.backendResume(e.backend))
}

// Speaking reports whether the backend is currently speaking.
func (e *Engine) Speaking() (bool, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return false, ErrUnavailable
	}
	var speaking uint8
	err := e.api.err(e.api.backendIsSpeaking(e.backend, &speaking))
	if err != nil {
		return false, err
	}
	return speaking != 0, nil
}

// SetRate sets the speech rate. Prism validates the accepted range.
func (e *Engine) SetRate(rate float32) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return ErrUnavailable
	}
	return e.api.err(e.api.backendSetRate(e.backend, rate))
}

// Rate reports the current speech rate.
func (e *Engine) Rate() (float32, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return 0, ErrUnavailable
	}
	var rate float32
	err := e.api.err(e.api.backendGetRate(e.backend, &rate))
	if err != nil {
		return 0, err
	}
	return rate, nil
}

// SetVolume sets the speech volume. Prism validates the accepted range.
func (e *Engine) SetVolume(volume float32) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return ErrUnavailable
	}
	return e.api.err(e.api.backendSetVolume(e.backend, volume))
}

// Volume reports the current speech volume.
func (e *Engine) Volume() (float32, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return 0, ErrUnavailable
	}
	var volume float32
	err := e.api.err(e.api.backendGetVolume(e.backend, &volume))
	if err != nil {
		return 0, err
	}
	return volume, nil
}

// SetVoice selects a voice by its Prism index.
func (e *Engine) SetVoice(id int) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return ErrUnavailable
	}
	return e.api.err(e.api.backendSetVoice(e.backend, uintptr(id)))
}

// Voice reports the selected voice index.
func (e *Engine) Voice() (int, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return 0, ErrUnavailable
	}
	var id uintptr
	err := e.api.err(e.api.backendGetVoice(e.backend, &id))
	if err != nil {
		return 0, err
	}
	return int(id), nil
}

// Close stops speech and releases the Prism backend and library.
func (e *Engine) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return nil
	}
	e.closed = true
	e.api.backendFree(e.backend)
	e.api.shutdown(e.context)
	closeLibrary(e.library)
	e.backend = 0
	e.context = 0
	e.library = 0
	return nil
}

func (a *api) err(code int32) error {
	if code == 0 {
		return nil
	}
	message := ""
	if a.errorString != nil {
		message = a.errorString(code)
	}
	if message == "" {
		message = fmt.Sprintf("Prism error %d", code)
	}
	return fmt.Errorf("speech: %s", message)
}

// bind registers every function pointer. A named return is required so the
// deferred recover can turn a missing symbol into an error.
//
//nolint:nonamedreturns // recover assigns the returned error.
func bind(library uintptr) (binding *api, err error) {
	binding = &api{}
	defer func() {
		if recovered := recover(); recovered != nil {
			binding = nil
			err = fmt.Errorf("speech: bind Prism: %v", recovered)
		}
	}()

	purego.RegisterLibFunc(&binding.versionString, library, "prism_version_string")
	purego.RegisterLibFunc(&binding.init, library, "prism_init")
	purego.RegisterLibFunc(&binding.shutdown, library, "prism_shutdown")
	purego.RegisterLibFunc(&binding.createBest, library, "prism_registry_create_best")
	purego.RegisterLibFunc(&binding.backendFree, library, "prism_backend_free")
	purego.RegisterLibFunc(&binding.backendName, library, "prism_backend_name")
	purego.RegisterLibFunc(&binding.backendSpeak, library, "prism_backend_speak")
	purego.RegisterLibFunc(&binding.backendStop, library, "prism_backend_stop")
	purego.RegisterLibFunc(&binding.backendPause, library, "prism_backend_pause")
	purego.RegisterLibFunc(&binding.backendResume, library, "prism_backend_resume")
	purego.RegisterLibFunc(&binding.backendIsSpeaking, library, "prism_backend_is_speaking")
	purego.RegisterLibFunc(&binding.backendSetRate, library, "prism_backend_set_rate")
	purego.RegisterLibFunc(&binding.backendGetRate, library, "prism_backend_get_rate")
	purego.RegisterLibFunc(&binding.backendSetVolume, library, "prism_backend_set_volume")
	purego.RegisterLibFunc(&binding.backendGetVolume, library, "prism_backend_get_volume")
	purego.RegisterLibFunc(&binding.backendSetVoice, library, "prism_backend_set_voice")
	purego.RegisterLibFunc(&binding.backendGetVoice, library, "prism_backend_get_voice")
	purego.RegisterLibFunc(&binding.errorString, library, "prism_error_string")
	return binding, nil
}

func boolByte(value bool) uint8 {
	if value {
		return 1
	}
	return 0
}
