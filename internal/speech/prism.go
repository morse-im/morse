// Package speech is the Prism speech bridge.
//
// Prism is loaded dynamically at runtime through purego, so desktop builds do
// not need cgo and do not link a C toolchain. Windows builds embed the Prism
// shared library and backend DLLs and extract them to a versioned cache; a
// library next to the executable or MORSE_PRISM_LIB can override that copy.
package speech

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// ErrUnavailable means no Prism library could be loaded.
var ErrUnavailable = errors.New("speech: Prism is unavailable")

// ErrNotImplemented means the active backend does not expose the requested
// capability. Screen readers commonly omit rate, volume and voice controls.
var ErrNotImplemented = errors.New("speech: not implemented by the active backend")

const (
	featureSpeak          uint64 = 1 << 2
	featureOutput         uint64 = 1 << 5
	featureIsSpeaking     uint64 = 1 << 6
	featureStop           uint64 = 1 << 7
	featurePause          uint64 = 1 << 8
	featureResume         uint64 = 1 << 9
	featureSetVolume      uint64 = 1 << 10
	featureGetVolume      uint64 = 1 << 11
	featureSetRate        uint64 = 1 << 12
	featureGetRate        uint64 = 1 << 13
	featureCountVoices    uint64 = 1 << 17
	featureGetVoiceName   uint64 = 1 << 18
	featureGetVoiceLang   uint64 = 1 << 19
	featureGetVoice       uint64 = 1 << 20
	featureSetVoice       uint64 = 1 << 21
	featureIsScreenReader uint64 = 1 << 56
	featureIsSpeechEngine uint64 = 1 << 57

	prismErrorNotImplemented int32 = 3
)

// Engine owns a Prism context and the best available backend.
type Engine struct {
	api      *api
	library  uintptr
	context  uintptr
	backend  uintptr
	name     string
	version  string
	features uint64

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
	backendInitialize func(uintptr) int32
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
	backendOutput     func(uintptr, string, uint8) int32
	backendFeatures   func(uintptr) uint64
	backendCountVoice func(uintptr, *uintptr) int32
	backendVoiceName  func(uintptr, uintptr, **byte) int32
	backendVoiceLang  func(uintptr, uintptr, **byte) int32

	registryCount  func(uintptr) uintptr
	registryIDAt   func(uintptr, uintptr) uint64
	registryID     func(uintptr, string) uint64
	registryName   func(uintptr, uint64) string
	registryCreate func(uintptr, uint64) uintptr

	errorString func(int32) string
}

// Open loads Prism from path and selects the best available backend.
func Open(path string) (*Engine, error) {
	return open(path, "")
}

// OpenBackend loads Prism and selects a backend by name, for example "SAPI" or
// "NVDA". An empty name is equivalent to Open.
func OpenBackend(path, name string) (*Engine, error) {
	if name == "" {
		return Open(path)
	}
	return open(path, name)
}

func open(path, backendName string) (*Engine, error) {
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

	backend, err := selectBackend(binding, context, backendName)
	if err != nil {
		binding.shutdown(context)
		closeLibrary(library)
		return nil, err
	}

	return &Engine{
		api:      binding,
		library:  library,
		context:  context,
		backend:  backend,
		name:     binding.backendName(backend),
		version:  binding.versionString(),
		features: binding.backendFeatures(backend),
	}, nil
}

func selectBackend(binding *api, context uintptr, name string) (uintptr, error) {
	if name == "" {
		backend := binding.createBest(context)
		if backend == 0 {
			return 0, errors.New("speech: no Prism speech backend is available")
		}
		return backend, nil
	}

	id := binding.registryID(context, name)
	if id == 0 {
		return 0, fmt.Errorf("speech: Prism backend %q is not registered", name)
	}
	backend := binding.registryCreate(context, id)
	if backend == 0 {
		return 0, errors.New("speech: no Prism speech backend is available")
	}
	initErr := binding.err(binding.backendInitialize(backend))
	if initErr != nil {
		binding.backendFree(backend)
		return 0, initErr
	}
	return backend, nil
}

// OpenDefault tries MORSE_PRISM_LIB, a library next to the executable, and the
// embedded Windows cache, in that order.
func OpenDefault() (*Engine, error) {
	if path := os.Getenv("MORSE_PRISM_LIB"); path != "" {
		engine, err := Open(path)
		if err != nil {
			return nil, errors.Join(ErrUnavailable, fmt.Errorf("speech: open override %q: %w", path, err))
		}
		return engine, nil
	}

	executable, err := os.Executable()
	if err != nil {
		return nil, errors.Join(ErrUnavailable, fmt.Errorf("speech: locate executable: %w", err))
	}
	dir := filepath.Dir(executable)

	engine, lastErr := openAdjacent(dir)
	if engine != nil {
		return engine, nil
	}
	bundled, bundleErr := bundledPrismPath()
	if bundleErr == nil {
		engine, lastErr = Open(bundled)
		if engine != nil {
			return engine, nil
		}
	}
	return nil, errors.Join(ErrUnavailable, lastErr, bundleErr)
}

func openAdjacent(dir string) (*Engine, error) {
	var names []string
	switch runtime.GOOS {
	case "windows":
		names = []string{"prism.dll"}
	case "darwin":
		names = []string{"libprism.dylib", "prism.dylib"}
	default:
		names = []string{"libprism.so", "prism.so"}
	}
	var lastErr error
	for _, name := range names {
		path := filepath.Join(dir, name)
		_, statErr := os.Stat(path)
		if statErr != nil {
			continue
		}
		engine, openErr := Open(path)
		if openErr == nil {
			return engine, nil
		}
		lastErr = openErr
	}
	return nil, lastErr
}

// BackendName reports the backend Prism selected.
func (e *Engine) BackendName() string {
	return e.name
}

// Version reports the Prism library version.
func (e *Engine) Version() string {
	return e.version
}

// Features reports the active backend's capability bitmask.
func (e *Engine) Features() uint64 {
	return e.features
}

// Backends lists the backend names registered in this Prism context.
func (e *Engine) Backends() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed || e.api.registryCount == nil {
		return nil
	}
	count := int(e.api.registryCount(e.context))
	names := make([]string, 0, count)
	for index := range count {
		id := e.api.registryIDAt(e.context, uintptr(index))
		if id != 0 {
			names = append(names, e.api.registryName(e.context, id))
		}
	}
	return names
}

// IsScreenReader reports whether Prism selected a screen-reader backend.
func (e *Engine) IsScreenReader() bool {
	return e.features&featureIsScreenReader != 0
}

// IsSpeechEngine reports whether Prism selected a standalone TTS backend.
func (e *Engine) IsSpeechEngine() bool {
	return e.features&featureIsSpeechEngine != 0
}

// CanPause reports whether the active backend supports pausing speech.
func (e *Engine) CanPause() bool {
	return e.features&featurePause != 0
}

// CanResume reports whether the active backend supports resuming speech.
func (e *Engine) CanResume() bool {
	return e.features&featureResume != 0
}

// CanSetRate reports whether the backend supports reading and setting the speech rate.
func (e *Engine) CanSetRate() bool {
	const required = featureSetRate | featureGetRate
	return e.features&required == required
}

// CanSetVolume reports whether the backend supports reading and setting the speech volume.
func (e *Engine) CanSetVolume() bool {
	const required = featureSetVolume | featureGetVolume
	return e.features&required == required
}

// CanSetVoice reports whether the backend supports reading and setting the selected voice.
func (e *Engine) CanSetVoice() bool {
	const required = featureSetVoice | featureGetVoice
	return e.features&required == required
}

// Voice describes one backend voice.
type Voice struct {
	ID       int
	Name     string
	Language string
}

// Voices lists the backend voices. Screen readers usually return
// ErrNotImplemented because they own their voice selection.
func (e *Engine) Voices() ([]Voice, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return nil, ErrUnavailable
	}
	if e.features&featureCountVoices == 0 || e.features&featureGetVoiceName == 0 {
		return nil, ErrNotImplemented
	}

	var count uintptr
	err := e.api.err(e.api.backendCountVoice(e.backend, &count))
	if err != nil {
		return nil, err
	}
	voices := make([]Voice, 0, count)
	for index := uintptr(0); index < count; index++ {
		var name *byte
		err = e.api.err(e.api.backendVoiceName(e.backend, index, &name))
		if err != nil {
			return nil, err
		}
		voice := Voice{ID: int(index), Name: cString(name)}
		if e.features&featureGetVoiceLang != 0 {
			var language *byte
			if e.api.backendVoiceLang(e.backend, index, &language) == 0 {
				voice.Language = cString(language)
			}
		}
		voices = append(voices, voice)
	}
	return voices, nil
}

// Speak sends text to the active backend. Screen readers receive it through
// prism_backend_output so braille output is included.
func (e *Engine) Speak(text string, interrupt bool) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return ErrUnavailable
	}
	if e.features&featureIsScreenReader != 0 && e.features&featureOutput != 0 {
		return e.api.err(e.api.backendOutput(e.backend, text, boolByte(interrupt)))
	}
	if e.features&featureSpeak == 0 {
		return ErrNotImplemented
	}
	return e.api.err(e.api.backendSpeak(e.backend, text, boolByte(interrupt)))
}

// Output sends text through the backend's output channel, which may include
// speech and braille. It is intended for screen-reader backends.
func (e *Engine) Output(text string, interrupt bool) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return ErrUnavailable
	}
	if e.features&featureOutput == 0 {
		return ErrNotImplemented
	}
	return e.api.err(e.api.backendOutput(e.backend, text, boolByte(interrupt)))
}

// Stop stops current speech.
func (e *Engine) Stop() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return ErrUnavailable
	}
	if e.features&featureStop == 0 {
		return ErrNotImplemented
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
	if e.features&featurePause == 0 {
		return ErrNotImplemented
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
	if e.features&featureResume == 0 {
		return ErrNotImplemented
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
	if e.features&featureIsSpeaking == 0 {
		return false, ErrNotImplemented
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
	if e.features&featureSetRate == 0 {
		return ErrNotImplemented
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
	if e.features&featureGetRate == 0 {
		return 0, ErrNotImplemented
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
	if e.features&featureSetVolume == 0 {
		return ErrNotImplemented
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
	if e.features&featureGetVolume == 0 {
		return 0, ErrNotImplemented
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
	if e.features&featureSetVoice == 0 {
		return ErrNotImplemented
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
	if e.features&featureGetVoice == 0 {
		return 0, ErrNotImplemented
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
	return e.close(true)
}

// CloseWithoutStop releases the Prism backend and library without calling
// backendStop. Use it after queued screen-reader output so shutdown does not
// cut off speech that the screen reader already accepted.
func (e *Engine) CloseWithoutStop() error {
	return e.close(false)
}

func (e *Engine) close(stop bool) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return nil
	}
	e.closed = true
	if stop && e.features&featureStop != 0 {
		_ = e.api.backendStop(e.backend)
	}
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
	if code == prismErrorNotImplemented {
		if message == "" {
			return ErrNotImplemented
		}
		return fmt.Errorf("%w: %s", ErrNotImplemented, message)
	}
	if message == "" {
		message = fmt.Sprintf("Prism error %d", code)
	}
	return fmt.Errorf("speech: %s", message)
}

// cString copies a NUL-terminated C string owned by Prism.
// The pointer arithmetic follows purego's own cString implementation.
//
//nolint:gosec // G103 is the required, audited boundary for a C string.
func cString(value *byte) string {
	if value == nil {
		return ""
	}
	length := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(value), uintptr(length))) != 0 {
		length++
	}
	return string(unsafe.Slice(value, length))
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
	purego.RegisterLibFunc(&binding.backendInitialize, library, "prism_backend_initialize")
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
	purego.RegisterLibFunc(&binding.backendOutput, library, "prism_backend_output")
	purego.RegisterLibFunc(&binding.backendFeatures, library, "prism_backend_get_features")
	purego.RegisterLibFunc(&binding.backendCountVoice, library, "prism_backend_count_voices")
	purego.RegisterLibFunc(&binding.backendVoiceName, library, "prism_backend_get_voice_name")
	purego.RegisterLibFunc(&binding.backendVoiceLang, library, "prism_backend_get_voice_language")
	purego.RegisterLibFunc(&binding.registryCount, library, "prism_registry_count")
	purego.RegisterLibFunc(&binding.registryIDAt, library, "prism_registry_id_at")
	purego.RegisterLibFunc(&binding.registryID, library, "prism_registry_id")
	purego.RegisterLibFunc(&binding.registryName, library, "prism_registry_name")
	purego.RegisterLibFunc(&binding.registryCreate, library, "prism_registry_create")
	purego.RegisterLibFunc(&binding.errorString, library, "prism_error_string")
	return binding, nil
}

func boolByte(value bool) uint8 {
	if value {
		return 1
	}
	return 0
}
