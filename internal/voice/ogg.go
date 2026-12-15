package voice

import (
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"io"

	"github.com/kazzmir/opus-go/ogg"
)

// OggWriter produces an Ogg/Opus stream suitable for Telegram voice messages.
//
// WritePCM must be called with 48 kHz mono frames of FrameSize samples. The
// final frame must pass eos=true so the stream carries an end-of-stream page.
type OggWriter struct {
	encoder *Encoder
	pages   *ogg.PageWriter
	granule uint64
	preSkip uint64
	closed  bool
	eos     bool
}

// NewOggWriter writes the Opus headers and prepares an Ogg/Opus stream.
func NewOggWriter(w io.Writer, bitrate int) (*OggWriter, error) {
	encoder, err := NewEncoder(bitrate)
	if err != nil {
		return nil, err
	}

	preSkip, err := encoder.encoder.PreSkip()
	if err != nil {
		_ = encoder.Close()
		return nil, fmt.Errorf("voice: read opus pre-skip: %w", err)
	}
	if preSkip < 0 || preSkip > 0xffff {
		_ = encoder.Close()
		return nil, fmt.Errorf("voice: opus pre-skip %d does not fit in uint16", preSkip)
	}
	head, err := ogg.BuildOpusHeadPacket(ogg.OpusHead{
		Version:              1,
		Channels:             1,
		PreSkip:              uint16(preSkip), // #nosec G115 -- range checked above.
		InputSampleRate:      SampleRate,
		ChannelMappingFamily: 0,
	})
	if err != nil {
		_ = encoder.Close()
		return nil, fmt.Errorf("voice: build opus head: %w", err)
	}
	tags, err := ogg.BuildOpusTagsPacket(ogg.OpusTags{Vendor: "MORSE"})
	if err != nil {
		_ = encoder.Close()
		return nil, fmt.Errorf("voice: build opus tags: %w", err)
	}

	pages := ogg.NewPageWriter(w, randomSerial())
	err = pages.WriteHeaderPacket(head, true)
	if err != nil {
		_ = encoder.Close()
		return nil, fmt.Errorf("voice: write opus head: %w", err)
	}
	err = pages.WriteHeaderPacket(tags, false)
	if err != nil {
		_ = encoder.Close()
		return nil, fmt.Errorf("voice: write opus tags: %w", err)
	}
	return &OggWriter{encoder: encoder, pages: pages, preSkip: uint64(preSkip)}, nil
}

// WritePCM encodes one frame and appends it to the Ogg stream.
func (w *OggWriter) WritePCM(pcm []int16, eos bool) error {
	if w.closed {
		return errors.New("voice: Ogg writer is closed")
	}
	if w.eos {
		return errors.New("voice: Ogg stream already has an EOS frame")
	}
	packet, err := w.encoder.Encode(pcm)
	if err != nil {
		return err
	}
	nextGranule := w.granule + FrameSize
	err = w.pages.WritePacket(packet, nextGranule, eos && w.preSkip == 0)
	if err != nil {
		return fmt.Errorf("voice: write opus packet: %w", err)
	}
	w.granule = nextGranule
	if eos {
		// Encode silence to drain the delayed input. EOS trims the padded tail.
		for remaining := w.preSkip; remaining > 0; {
			packet, err = w.encoder.Encode(make([]int16, FrameSize))
			if err != nil {
				return err
			}
			count := min(remaining, uint64(FrameSize))
			remaining -= count
			w.granule += count
			err = w.pages.WritePacket(packet, w.granule, remaining == 0)
			if err != nil {
				return fmt.Errorf("voice: drain opus: %w", err)
			}
		}
		w.eos = true
	}
	return nil
}

// Close flushes the final page and releases the encoder.
func (w *OggWriter) Close() error {
	if w.closed {
		return nil
	}
	w.closed = true
	errs := []error{w.pages.Flush(), w.encoder.Close()}
	if !w.eos {
		errs = append(errs, errors.New("voice: Ogg stream closed without an EOS frame"))
	}
	return errors.Join(errs...)
}

func randomSerial() uint32 {
	var bytes [4]byte
	_, readErr := rand.Read(bytes[:])
	if readErr != nil {
		return 1
	}
	return binary.LittleEndian.Uint32(bytes[:])
}
