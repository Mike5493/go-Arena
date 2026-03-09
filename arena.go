package garena

import "unsafe"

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
