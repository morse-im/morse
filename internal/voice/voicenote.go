package voice

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
)

// MaxPCMBytes bounds a minute of mono signed 16-bit PCM in memory.
const MaxPCMBytes = 60 * SampleRate * 2

// Note carries a complete Ogg/Opus stream and its Telegram duration.
type Note struct {
	Ogg     []byte
	Seconds int
}

// EncodeVoiceNote takes signed little-endian mono PCM at 48 kHz.
func EncodeVoiceNote(ctx context.Context, pcm []byte) (Note, error) {
	if len(pcm) == 0 || len(pcm) > MaxPCMBytes || len(pcm)%2 != 0 {
		return Note{}, errors.New("voice: invalid PCM length")
	}
	var buf bytes.Buffer
	writer, err := NewOggWriter(&buf, 24000)
	if err != nil {
		return Note{}, err
	}
	seconds := (len(pcm)/2 + SampleRate - 1) / SampleRate
	err = writeVoiceFrames(ctx, writer, pcm)
	err = errors.Join(err, writer.Close())
	if err != nil {
		return Note{}, err
	}
	return Note{Ogg: buf.Bytes(), Seconds: seconds}, nil
}

func writeVoiceFrames(ctx context.Context, writer *OggWriter, pcm []byte) error {
	for len(pcm) > 0 {
		err := ctx.Err()
		if err != nil {
			return err
		}
		// Only the last frame may need zero padding.
		var frame [FrameSize]int16
		count := min(len(pcm)/2, FrameSize)
		_, err = binary.Decode(pcm, binary.LittleEndian, frame[:count])
		if err != nil {
			return err
		}
		pcm = pcm[count*2:]
		err = writer.WritePCM(frame[:], len(pcm) == 0)
		if err != nil {
			return err
		}
	}
	return nil
}
