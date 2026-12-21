package ui

import (
	"encoding/json"
	"math"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	speechUnavailable         = "Speech unavailable"
	speechControlsUnavailable = "Speech controls unavailable"
	actionPause               = "pause"
	actionResume              = "resume"
)

// ReadAloud controls explicit requests to speak a chat message locally.
type ReadAloud interface {
	Read(text string) error
	Stop() error
}

// SpeechVoice describes one voice offered by the active speech backend.
type SpeechVoice struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Language string `json:"language"`
}

// SpeechControls reports which speech controls the backend supports and their values.
type SpeechControls struct {
	ScreenReader bool          `json:"screenReader"`
	CanPause     bool          `json:"canPause"`
	CanResume    bool          `json:"canResume"`
	CanRate      bool          `json:"canRate"`
	CanVolume    bool          `json:"canVolume"`
	CanVoice     bool          `json:"canVoice"`
	Rate         float64       `json:"rate"`
	Volume       float64       `json:"volume"`
	Voice        int           `json:"voice"`
	Voices       []SpeechVoice `json:"voices"`
}

// SpeechController is implemented by backends with more than read and stop.
type SpeechController interface {
	ReadAloud
	Pause() error
	Resume() error
	Controls() (SpeechControls, error)
	SetRate(rate float64) error
	SetVolume(volume float64) error
	SetVoice(id int) error
}

func registerReadAloud(mux *http.ServeMux, reader ReadAloud) {
	mux.HandleFunc("GET /chats/read-aloud", func(w http.ResponseWriter, _ *http.Request) {
		speechControls(w, reader)
	})
	mux.HandleFunc("POST /chats/read-aloud", func(w http.ResponseWriter, r *http.Request) {
		postReadAloud(w, r, reader)
	})
}

func speechControls(w http.ResponseWriter, reader ReadAloud) {
	controller, ok := reader.(SpeechController)
	if !ok {
		http.Error(w, speechControlsUnavailable, http.StatusServiceUnavailable)
		return
	}
	controls, err := controller.Controls()
	if err != nil {
		http.Error(w, speechControlsUnavailable, http.StatusServiceUnavailable)
		return
	}
	if controls.Voices == nil {
		controls.Voices = []SpeechVoice{}
	}
	data, err := json.Marshal(controls)
	if err != nil {
		http.Error(w, speechControlsUnavailable, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

func postReadAloud(w http.ResponseWriter, r *http.Request, reader ReadAloud) {
	if reader == nil {
		http.Error(w, speechUnavailable, http.StatusServiceUnavailable)
		return
	}
	switch action := r.PostFormValue("action"); action {
	case "read":
		readSpeechText(w, r, reader)
	case "stop":
		speechResult(w, reader.Stop())
	default:
		setSpeechControl(w, r, reader, action)
	}
}

func readSpeechText(w http.ResponseWriter, r *http.Request, reader ReadAloud) {
	text := strings.TrimSpace(r.PostFormValue("text"))
	if text == "" || len(text) > 64*1024 || strings.ContainsRune(text, 0) || !utf8.ValidString(text) {
		http.Error(w, "Invalid speech text", http.StatusBadRequest)
		return
	}
	speechResult(w, reader.Read(text))
}

func setSpeechControl(w http.ResponseWriter, r *http.Request, reader ReadAloud, action string) {
	switch action {
	case actionPause, actionResume, "rate", "volume", "voice":
	default:
		http.Error(w, "Unknown speech command", http.StatusBadRequest)
		return
	}
	controller, ok := reader.(SpeechController)
	if !ok {
		http.Error(w, "Speech control unavailable", http.StatusServiceUnavailable)
		return
	}
	switch action {
	case actionPause:
		speechResult(w, controller.Pause())
	case actionResume:
		speechResult(w, controller.Resume())
	case "rate":
		setSpeechRate(w, r, controller)
	case "volume":
		setSpeechVolume(w, r, controller)
	case "voice":
		setSpeechVoice(w, r, controller)
	}
}

func setSpeechRate(w http.ResponseWriter, r *http.Request, controller SpeechController) {
	value, ok := speechNumber(r.PostFormValue("value"))
	if !ok {
		http.Error(w, "Invalid speech rate", http.StatusBadRequest)
		return
	}
	speechResult(w, controller.SetRate(value))
}

func setSpeechVolume(w http.ResponseWriter, r *http.Request, controller SpeechController) {
	value, ok := speechNumber(r.PostFormValue("value"))
	if !ok || value < 0 || value > 1 {
		http.Error(w, "Invalid speech volume", http.StatusBadRequest)
		return
	}
	speechResult(w, controller.SetVolume(value))
}

func setSpeechVoice(w http.ResponseWriter, r *http.Request, controller SpeechController) {
	id, err := strconv.Atoi(strings.TrimSpace(r.PostFormValue("value")))
	if err != nil || id < 0 {
		http.Error(w, "Invalid speech voice", http.StatusBadRequest)
		return
	}
	speechResult(w, controller.SetVoice(id))
}

func speechNumber(raw string) (float64, bool) {
	value, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || math.Abs(value) > math.MaxFloat32 {
		return 0, false
	}
	return value, true
}

func speechResult(w http.ResponseWriter, err error) {
	if err != nil {
		http.Error(w, speechUnavailable, http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
