package voice

import (
	"math"
	"testing"
)

func TestOpusRoundTrip(t *testing.T) {
	encoder, err := NewEncoder(24000)
	if err != nil {
		t.Fatal(err)
	}
	defer encoder.Close()

	decoder, err := NewDecoder()
	if err != nil {
		t.Fatal(err)
	}
	defer decoder.Close()

	const frames = 50
	packets := make([][]byte, 0, frames)
	for frame := 0; frame < frames; frame++ {
		packet, err := encoder.Encode(sineFrame(frame))
		if err != nil {
			t.Fatalf("encode frame %d: %v", frame, err)
		}
		packets = append(packets, packet)
	}

	var decoded []int16
	for frame, packet := range packets {
		samples, err := decoder.Decode(packet)
		if err != nil {
			t.Fatalf("decode frame %d: %v", frame, err)
		}
		decoded = append(decoded, samples...)
	}
	if got, want := len(decoded), frames*FrameSize; got != want {
		t.Fatalf("decoded %d samples, want %d", got, want)
	}

	var energy float64
	for _, sample := range decoded {
		energy += float64(sample) * float64(sample)
	}
	if rms := math.Sqrt(energy / float64(len(decoded))); rms < 100 {
		t.Fatalf("decoded signal is silent: RMS %.1f", rms)
	}
}

func TestOpusRejectsWrongFrameSize(t *testing.T) {
	encoder, err := NewEncoder(24000)
	if err != nil {
		t.Fatal(err)
	}
	defer encoder.Close()

	if _, err := encoder.Encode(make([]int16, FrameSize-1)); err == nil {
		t.Fatal("accepted a frame with the wrong size")
	}
}

func sineFrame(index int) []int16 {
	frame := make([]int16, FrameSize)
	for i := range frame {
		sample := math.Sin(2 * math.Pi * 440 * float64(index*FrameSize+i) / SampleRate)
		frame[i] = int16(sample * 12000)
	}
	return frame
}