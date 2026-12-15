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
	for frame := range frames {
		err = writer.WritePCM(sineFrame(frame), frame == frames-1)
		if err != nil {
			t.Fatalf("write frame %d: %v", frame, err)
		}
	}
	err = writer.Close()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(file.Bytes(), []byte("OggS")) {
		t.Fatal("output is not an Ogg stream")
	}

	reader, err := ogg.NewOpusReader(bytes.NewReader(file.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	totalSamples, err := reader.TotalSamples()
	if err != nil {
		t.Fatal(err)
	}
	if totalSamples != frames*FrameSize {
		t.Fatalf("declared samples = %d, want %d", totalSamples, frames*FrameSize)
	}
	assertOggSamples(t, file.Bytes(), frames*FrameSize)
}

func assertOggSamples(t *testing.T, data []byte, want int) {
	t.Helper()
	reader, err := ogg.NewOpusReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	decoder, err := NewDecoderFromHead(reader.Head)
	if err != nil {
		t.Fatal(err)
	}
	defer decoder.Close()

	var pcm []int16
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
		pcm = append(pcm, samples...)
	}
	start := int(reader.Head.PreSkip)
	if len(pcm) < start+want {
		t.Fatalf("only %d playable samples after pre-skip, want %d", len(pcm)-start, want)
	}
	var energy int64
	for _, sample := range pcm[start+want-120 : start+want] {
		energy += int64(sample) * int64(sample)
	}
	if energy < 120*100*100 {
		t.Fatal("end of test tone is silent")
	}
}
