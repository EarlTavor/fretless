// Package audio implements native audio capture infrastructure using a lock-free
// ring buffer and malgo (miniaudio).
package audio

import "sync/atomic"

// DefaultRingBufferCapacity is the default interleaved float32 slot capacity (128 KB).
const DefaultRingBufferCapacity = 32768

// Float32RingBuffer is a lock-free, power-of-two single-producer single-consumer ring buffer.
type Float32RingBuffer struct {
	buf      []float32
	mask     uint64
	writeIdx atomic.Uint64
	readIdx  atomic.Uint64
	overruns atomic.Uint64
}

// NewFloat32RingBuffer allocates a ring buffer rounded up to the next power of two (minimum 2).
func NewFloat32RingBuffer(minCapacity int) *Float32RingBuffer {
	capPow2 := nextPowerOfTwo(max(minCapacity, 2))
	return &Float32RingBuffer{
		buf:  make([]float32, capPow2),
		mask: uint64(capPow2 - 1), //nolint:gosec // capPow2 >= 2
	}
}

// Capacity returns the usable sample capacity of the ring buffer.
func (r *Float32RingBuffer) Capacity() int {
	return len(r.buf)
}

// Write pushes samples without blocking; if space is insufficient, the chunk is dropped
// and the overrun counter is incremented.
func (r *Float32RingBuffer) Write(samples []float32) bool {
	if len(samples) == 0 {
		return true
	}

	writeIdx := r.writeIdx.Load()
	readIdx := r.readIdx.Load()
	used := writeIdx - readIdx
	free := uint64(len(r.buf)) - used
	if uint64(len(samples)) > free {
		r.overruns.Add(1)
		return false
	}

	start := writeIdx & r.mask
	first := min(uint64(len(samples)), uint64(len(r.buf))-start)
	copy(r.buf[start:start+first], samples[:first])
	if remaining := uint64(len(samples)) - first; remaining > 0 {
		copy(r.buf[:remaining], samples[first:])
	}

	r.writeIdx.Store(writeIdx + uint64(len(samples)))
	return true
}

// Read drains up to len(dst) available samples into dst and returns the count read.
func (r *Float32RingBuffer) Read(dst []float32) int {
	if len(dst) == 0 {
		return 0
	}

	readIdx := r.readIdx.Load()
	writeIdx := r.writeIdx.Load()
	avail := writeIdx - readIdx
	if avail == 0 {
		return 0
	}

	toRead := min(uint64(len(dst)), avail)
	start := readIdx & r.mask
	first := min(toRead, uint64(len(r.buf))-start)
	copy(dst[:first], r.buf[start:start+first])
	if remaining := toRead - first; remaining > 0 {
		copy(dst[first:toRead], r.buf[:remaining])
	}

	r.readIdx.Store(readIdx + toRead)
	return int(toRead) //nolint:gosec // bounded by len(dst) <= math.MaxInt
}

// Available returns the number of unread samples currently buffered.
func (r *Float32RingBuffer) Available() int {
	return int(r.writeIdx.Load() - r.readIdx.Load()) //nolint:gosec // bounded by ring capacity
}

// TakeOverruns returns and resets the number of dropped writes since the previous call.
func (r *Float32RingBuffer) TakeOverruns() uint64 {
	return r.overruns.Swap(0)
}

// Reset discards all buffered samples and resets overrun tracking.
func (r *Float32RingBuffer) Reset() {
	r.writeIdx.Store(0)
	r.readIdx.Store(0)
	r.overruns.Store(0)
}

func nextPowerOfTwo(n int) int {
	p := 1
	for p < n {
		p <<= 1
	}

	return p
}
