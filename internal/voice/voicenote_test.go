package voice

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"testing"
)

func TestVoiceNote(t *testing.T) {
	var pcm bytes.Buffer
	for i := range 51 {
		err := binary.Write(&pcm, binary.LittleEndian, sineFrame(i))
		if err != nil {
			t.Fatal(err)
		}
	}
	note, err := EncodeVoiceNote(t.Context(), pcm.Bytes()[:pcm.Len()-2])
	if err != nil {
		t.Fatal(err)
	}
	if note.Seconds != 2 {
		t.Fatalf("duration %d", note.Seconds)
	}
	assertOggSamples(t, note.Ogg, 51*FrameSize)
	for _, bad := range [][]byte{nil, {1}, make([]byte, MaxPCMBytes+2)} {
		_, err = EncodeVoiceNote(t.Context(), bad)
		if err == nil {
			t.Fatalf("accepted %d bytes", len(bad))
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err = EncodeVoiceNote(ctx, pcm.Bytes())
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
