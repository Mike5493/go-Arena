package main

import (
	"fmt"
	"unsafe"
)

// ===========================
// A simple arena-allocator in Go
// that is backed by a byte slice.
// ===========================

type Arena struct {
	buffer []byte
	offset int
}

func NewArena(capacity int) *Arena {
	return &Arena{
		buffer: make([]byte, capacity),
		offset: 0,
	}
}

func (a *Arena) Alloc(n int) unsafe.Pointer {
	if a.offset+n > len(a.buffer) {
		return nil // OOM
	}
	ptr := unsafe.Pointer(&a.buffer[a.offset])
	a.offset += n
	return ptr
}

// AllocSlice allocates a slice of type T with lenght/capacity len.
// It returns a []T backed by the arena's memory.
func AllocSlice[T any](a *Arena, len int) []T {
	size := len * int(unsafe.Sizeof(*new(T)))
	ptr := a.Alloc(size)
	if ptr == nil {
		return nil
	}
	return unsafe.Slice((*T)(ptr), len)
}

func (a *Arena) Reset() {
	a.offset = 0
}

func (a *Arena) Remaining() int {
	return len(a.buffer) - a.offset
}

func main() {
	arena := NewArena(10 * 1024 * 1024)

	width := 1920
	height := 1080
	pixelSize := 4

	screenBufferSize := width * height * pixelSize
	screenBufferPtr := arena.Alloc(screenBufferSize)
	if screenBufferPtr == nil {
		panic("Arena out of memory for screen buffer!")
	}
	// Convert pointer back to a []byte for easy mainupulation
	screenBuffer := unsafe.Slice((*byte)(screenBufferPtr), screenBufferSize)

	// Crude render for test
	for i := 0; i < screenBufferSize; i += pixelSize {
		screenBuffer[i] = 255   // R
		screenBuffer[i+1] = 0   // G
		screenBuffer[i+2] = 0   // B
		screenBuffer[i+3] = 255 // A
	}

	// Simulate using the buffer
	fmt.Printf("Screen buffer allocated at offset 0, size %d bytes.\n", screenBufferSize)
	fmt.Printf("Remaining in arena: %d bytes.\n", arena.Remaining())
	fmt.Printf("Sample pixel data: %v\n", screenBuffer[:16])

	scratch := AllocSlice[int](arena, 1_000)
	if scratch == nil {
		panic("Arena out of memory for scratch!")
	}
	scratch[0] = 42
	fmt.Printf("Scratch allocated, first value: %d\n", scratch[0])

	arena.Reset()
	fmt.Println("Arena Reset; ready for next allocation.")
}
