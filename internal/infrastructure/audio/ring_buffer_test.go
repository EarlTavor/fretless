package audio_test

import (
	"sync"
	"sync/atomic"
	"testing"

	audioinfra "fretless/internal/infrastructure/audio"
)

func TestFloat32RingBuffer_BasicAndWraparound(t *testing.T) {
	t.Parallel()

	rb := audioinfra.NewFloat32RingBuffer(5) // rounds up to 8
	if rb.Capacity() != 8 {
		t.Fatalf("Capacity() = %d, want 8 (power of 2)", rb.Capacity())
	}
	if rb.Available() != 0 {
		t.Fatalf("Available() = %d, want 0", rb.Available())
	}

	if ok := rb.Write([]float32{1, 2, 3, 4, 5}); !ok {
		t.Fatalf("initial Write failed")
	}
	if rb.Available() != 5 {
		t.Fatalf("Available() = %d, want 5", rb.Available())
	}

	dst := make([]float32, 3)
	if n := rb.Read(dst); n != 3 {
		t.Fatalf("Read = %d, want 3", n)
	}
	for i, want := range []float32{1, 2, 3} {
		if dst[i] != want {
			t.Fatalf("dst[%d] = %f, want %f", i, dst[i], want)
		}
	}

	// Write across end boundary (wraparound): indices 5,6,7,0,1,2.
	if ok := rb.Write([]float32{6, 7, 8, 9, 10, 11}); !ok {
		t.Fatalf("wraparound Write failed")
	}
	out := make([]float32, 10)
	n := rb.Read(out)
	if n != 8 {
		t.Fatalf("Read = %d, want 8", n)
	}
	for i, want := range []float32{4, 5, 6, 7, 8, 9, 10, 11} {
		if out[i] != want {
			t.Fatalf("out[%d] = %f, want %f", i, out[i], want)
		}
	}
}

func TestFloat32RingBuffer_OverrunAndReset(t *testing.T) {
	t.Parallel()

	rb := audioinfra.NewFloat32RingBuffer(4)
	if !rb.Write([]float32{1, 2, 3}) {
		t.Fatalf("Write 3 into cap 4 failed")
	}
	// Full chunk doesn't fit -> must drop without blocking and record overrun.
	if rb.Write([]float32{4, 5}) {
		t.Fatalf("Write 2 into cap 4 with 3 used should fail")
	}
	if got := rb.TakeOverruns(); got != 1 {
		t.Fatalf("TakeOverruns() = %d, want 1", got)
	}
	if got := rb.TakeOverruns(); got != 0 {
		t.Fatalf("second TakeOverruns() = %d, want 0", got)
	}

	rb.Reset()
	if rb.Available() != 0 {
		t.Fatalf("Available() after Reset = %d, want 0", rb.Available())
	}
	if !rb.Write([]float32{10, 20, 30, 40}) {
		t.Fatalf("Write full capacity after Reset failed")
	}
}

func TestFloat32RingBuffer_ConcurrentSPSC(t *testing.T) {
	t.Parallel()

	rb := audioinfra.NewFloat32RingBuffer(1024)
	const totalSamples = 64 * 320
	var done atomic.Bool
	var wg sync.WaitGroup

	wg.Go(func() {
		defer done.Store(true)
		chunk := make([]float32, 64)
		written := 0
		for written < totalSamples {
			for i := range chunk {
				chunk[i] = float32(written + i)
			}
			if rb.Write(chunk) {
				written += len(chunk)
			}
		}
	})

	readBuf := make([]float32, 128)
	readCount := 0
	for readCount < totalSamples || !done.Load() || rb.Available() > 0 {
		n := rb.Read(readBuf)
		for i := range n {
			want := float32(readCount + i)
			if readBuf[i] != want {
				t.Errorf("sample %d: got %f, want %f", readCount+i, readBuf[i], want)
				return
			}
		}
		readCount += n
	}

	wg.Wait()
	if readCount != totalSamples {
		t.Fatalf("readCount = %d, want %d", readCount, totalSamples)
	}
}
