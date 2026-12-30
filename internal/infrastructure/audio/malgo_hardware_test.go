//go:build audio_hardware

package audio_test

import (
	"testing"
	"time"

	audioapp "fretless/internal/application/audio"
	audioinfra "fretless/internal/infrastructure/audio"
)

func TestMalgoEngine_HardwareSmoke(t *testing.T) {
	engine := audioinfra.NewMalgoEngine()
	defer func() {
		if err := engine.Close(); err != nil {
			t.Errorf("engine.Close: %v", err)
		}
	}()

	devices, err := engine.ListInputDevices()
	if err != nil {
		t.Fatalf("ListInputDevices: %v", err)
	}
	if len(devices) == 0 {
		t.Skip("no audio capture devices attached")
	}

	stream, dev, _, err := engine.OpenStream(audioapp.StreamOpenRequest{PreferredRateHz: 44100})
	if err != nil {
		t.Fatalf("OpenStream: %v", err)
	}
	defer func() {
		if err := stream.Close(); err != nil {
			t.Errorf("stream.Close: %v", err)
		}
	}()

	t.Logf("opened %q (%d Hz, %d ch)", dev.Name, stream.SampleRate(), stream.Channels())
	time.Sleep(150 * time.Millisecond)

	buf := make([]float32, 4096)
	if n := stream.Read(buf); n == 0 {
		t.Errorf("expected audio frames within 150ms, read 0")
	}
}
