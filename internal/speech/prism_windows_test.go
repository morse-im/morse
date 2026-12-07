//go:build windows

package speech

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

func TestPrismBundled(t *testing.T) {
	t.Setenv("MORSE_PRISM_LIB", "")
	path, pathErr := bundledPrismPath()
	if pathErr != nil {
		t.Fatal(pathErr)
	}
	info, statErr := os.Stat(path)
	if statErr != nil || info.Size() == 0 {
		t.Fatalf("bundled prism.dll is missing: %v", statErr)
	}
	engine, err := OpenDefault()
	if err != nil {
		if strings.Contains(err.Error(), "no Prism speech backend") {
			t.Skip("the CI runner has no speech backend; the DLL extraction was verified")
		}
		t.Fatal(err)
	}
	defer engine.Close()
	if engine.Version() != BundledPrismVersion {
		t.Fatalf("version = %q, want %q", engine.Version(), BundledPrismVersion)
	}
	if engine.Features() == 0 {
		t.Fatal("bundled Prism reported no features")
	}
}

func TestPrismBundledSpeaks(t *testing.T) {
	if os.Getenv("MORSE_PRISM_SPEAK") != "1" {
		t.Skip("set MORSE_PRISM_SPEAK=1 to speak through the embedded bundle")
	}
	t.Setenv("MORSE_PRISM_LIB", "")
	engine, err := OpenDefault()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = engine.CloseWithoutStop() }()
	err = engine.Speak("MORSE bundled Prism speech test.", true)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(500 * time.Millisecond)
}

func TestPrismSpeaks(t *testing.T) {
	path := os.Getenv("MORSE_PRISM_LIB")
	if path == "" {
		t.Skip("set MORSE_PRISM_LIB to a Prism shared library to run the speech smoke test")
	}

	engine, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer engine.Close()

	t.Logf("Prism %s, backend %s, screen reader=%v, features=0x%x",
		engine.Version(), engine.BackendName(), engine.IsScreenReader(), engine.Features())
	voices, err := engine.Voices()
	switch {
	case errors.Is(err, ErrNotImplemented):
		t.Log("voice enumeration is not implemented by this backend")
	case err != nil:
		t.Fatal(err)
	default:
		t.Logf("voices: %v", voices)
	}
	err = engine.Speak("MORSE speech test.", true)
	if err != nil {
		t.Fatal(err)
	}
}

func TestPrismSpeechEngineControls(t *testing.T) {
	path := os.Getenv("MORSE_PRISM_LIB")
	if path == "" {
		t.Skip("set MORSE_PRISM_LIB to a Prism shared library to run the speech-engine test")
	}

	engine, err := OpenBackend(path, "SAPI")
	if err != nil {
		t.Skipf("SAPI backend is unavailable: %v", err)
	}
	defer engine.Close()

	t.Logf("Prism %s, backend %s, features=0x%x, all backends: %v",
		engine.Version(), engine.BackendName(), engine.Features(), engine.Backends())
	testPrismVoices(t, engine)
	testPrismRateAndVolume(t, engine)
	testPrismLifecycle(t, engine)
}

func testPrismVoices(t *testing.T, engine *Engine) {
	t.Helper()
	if engine.Features()&featureCountVoices == 0 {
		return
	}
	voices, err := engine.Voices()
	if errors.Is(err, ErrNotImplemented) {
		t.Log("voice enumeration is not implemented by SAPI")
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("voices: %v", voices)
	if len(voices) == 0 || engine.Features()&featureSetVoice == 0 {
		return
	}
	err = engine.SetVoice(voices[0].ID)
	if err != nil {
		t.Fatal(err)
	}
}

func testPrismRateAndVolume(t *testing.T, engine *Engine) {
	t.Helper()
	if engine.Features()&featureSetRate != 0 {
		err := engine.SetRate(1)
		if err != nil {
			t.Fatal(err)
		}
		rate, rateErr := engine.Rate()
		if rateErr != nil {
			t.Fatal(rateErr)
		}
		t.Logf("rate: %.2f", rate)
	}
	if engine.Features()&featureSetVolume != 0 {
		err := engine.SetVolume(0.5)
		if err != nil {
			t.Fatal(err)
		}
		volume, volumeErr := engine.Volume()
		if volumeErr != nil {
			t.Fatal(volumeErr)
		}
		t.Logf("volume: %.2f", volume)
	}
}

func testPrismLifecycle(t *testing.T, engine *Engine) {
	t.Helper()
	err := engine.Speak("MORSE speech engine controls.", true)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)
	if engine.Features()&featureIsSpeaking != 0 {
		speaking, speakingErr := engine.Speaking()
		if speakingErr != nil {
			t.Fatal(speakingErr)
		}
		t.Logf("speaking: %v", speaking)
	}
	if engine.Features()&featurePause != 0 {
		err = engine.Pause()
		if err != nil {
			t.Fatal(err)
		}
	}
	if engine.Features()&featureResume != 0 {
		err = engine.Resume()
		if err != nil {
			t.Fatal(err)
		}
	}
	err = engine.Stop()
	if err != nil {
		t.Fatal(err)
	}
}
