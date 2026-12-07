package voice

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/kazzmir/opus-go/ogg"
)

func TestOggOpusRoundTrip(t *testing.T) {
	var file bytes.Buffer
	writer, err := NewOggWriter(&file, 24000)
	if err != nil {
		t.Fatal(err)
	}

	const frames = 50
	for frame := 0; frame < frames; frame++ {
		if err := writer.WritePCM(sineFrame(frame), frame == frames-1); err != nil {
			t.Fatalf("write frame %d: %v", frame, err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(file.Bytes(), []byte("OggS")) {
		t.Fatal("output is not an Ogg stream")
	}

	reader, err := ogg.NewOpusReader(bytes.NewReader(file.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	decoder, err := NewDecoderFromHead(reader.Head)
	if err != nil {
		t.Fatal(err)
	}
	defer decoder.Close()

	total := 0
	for {
		packet, err := reader.ReadAudioPacket()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		samples, err := decoder.Decode(packet.Data)
		if err != nil {
			t.Fatal(err)
		}
		total += len(samples)
	}
	if total != frames*FrameSize {
		t.Fatalf("decoded %d samples, want %d", total, frames*FrameSize)
	}
}