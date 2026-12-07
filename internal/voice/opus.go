// Package voice contains the pure-Go Opus codec used for Telegram voice notes.
package voice

import (
	"errors"
	"fmt"

	"github.com/kazzmir/opus-go/ogg"
	"github.com/kazzmir/opus-go/opus"
)

const (
	// SampleRate is the Opus rate used by Telegram voice messages.
	SampleRate = 48000
	// FrameSize is one 20 ms mono frame at SampleRate.
	FrameSize = 960
)

// Encoder encodes 48 kHz mono PCM frames as Opus packets.
type Encoder struct {
	encoder *opus.Encoder
}

// NewEncoder creates a 48 kHz mono VoIP encoder at the requested bitrate.
func NewEncoder(bitrate int) (*Encoder, error) {
	encoder, err := opus.NewEncoder(SampleRate, 1, opus.ApplicationVoIP)
	if err != nil {
		return nil, fmt.Errorf("voice: create opus encoder: %w", err)
	}
	if err := encoder.SetBitrate(bitrate); err != nil {
		_ = encoder.Close()
		return nil, fmt.Errorf("voice: set opus bitrate: %w", err)
	}
	if err := encoder.SetVBR(true); err != nil {
		_ = encoder.Close()
		return nil, fmt.Errorf("voice: enable opus VBR: %w", err)
	}
	return &Encoder{encoder: encoder}, nil
}

// Encode encodes exactly one frame of 48 kHz mono PCM.
func (e *Encoder) Encode(pcm []int16) ([]byte, error) {
	if len(pcm) != FrameSize {
		return nil, fmt.Errorf("voice: frame has %d samples, want %d", len(pcm), FrameSize)
	}
	packet := make([]byte, 4000)
	n, err := e.encoder.Encode(pcm, FrameSize, packet)
	if err != nil {
		return nil, fmt.Errorf("voice: encode opus: %w", err)
	}
	if n <= 0 {
		return nil, errors.New("voice: opus encoder returned an empty packet")
	}
	return packet[:n], nil
}

// Close releases the encoder.
func (e *Encoder) Close() error {
	return e.encoder.Close()
}

// Decoder decodes Opus packets into 48 kHz mono PCM frames.
type Decoder struct {
	decoder *opus.Decoder
}

// NewDecoder creates a 48 kHz mono Opus decoder.
func NewDecoder() (*Decoder, error) {
	decoder, err := opus.NewDecoder(SampleRate, 1)
	if err != nil {
		return nil, fmt.Errorf("voice: create opus decoder: %w", err)
	}
	return &Decoder{decoder: decoder}, nil
}

// NewDecoderFromHead creates a decoder configured by an Ogg/Opus header.
func NewDecoderFromHead(head ogg.OpusHead) (*Decoder, error) {
	decoder, err := opus.NewDecoderFromHead(head)
	if err != nil {
		return nil, fmt.Errorf("voice: create opus decoder from head: %w", err)
	}
	return &Decoder{decoder: decoder}, nil
}

// Decode decodes one Opus packet into a 20 ms PCM frame.
func (d *Decoder) Decode(packet []byte) ([]int16, error) {
	pcm := make([]int16, FrameSize)
	n, err := d.decoder.Decode(packet, pcm, FrameSize, false)
	if err != nil {
		return nil, fmt.Errorf("voice: decode opus: %w", err)
	}
	return pcm[:n], nil
}

// Close releases the decoder.
func (d *Decoder) Close() error {
	return d.decoder.Close()
}