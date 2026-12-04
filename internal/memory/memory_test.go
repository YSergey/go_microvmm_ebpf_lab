package memory

import (
	"bytes"
	"testing"
	"unsafe"
)

func TestGuestMemoryAlignment(t *testing.T) {
	const size = 2 * PageSize
	m := newTestMemory(t, size)
	if base := uintptr(m.Base()); base == 0 || base%16384 != 0 {
		t.Fatalf("base address %#x is not 16 KiB aligned", base)
	}
	if got := m.Size(); got != size {
		t.Fatalf("Size() = %d, want %d", got, size)
	}
	view, err := m.Slice(0, size)
	if err != nil {
		t.Fatal(err)
	}
	if m.Base() != unsafe.Pointer(&view[0]) {
		t.Fatal("base address does not refer to the first guest byte")
	}
	if cap(view) != size || !bytes.Equal(view, make([]byte, size)) {
		t.Fatal("allocation must be zeroed and limited to the requested size")
	}
}

func TestGuestMemorySliceSharesBacking(t *testing.T) {
	m := newTestMemory(t, PageSize)
	write, err := m.Slice(PageSize-3, 3)
	if err != nil {
		t.Fatal(err)
	}
	copy(write, []byte{1, 2, 3})

	read, err := m.Slice(PageSize-2, 2)
	if err != nil {
		t.Fatal(err)
	}
	if want := []byte{2, 3}; !bytes.Equal(read, want) {
		t.Fatalf("read = %v, want %v", read, want)
	}
	if cap(read) != len(read) {
		t.Fatalf("read capacity = %d, want %d", cap(read), len(read))
	}
}

func TestGuestMemorySliceBounds(t *testing.T) {
	m := newTestMemory(t, PageSize)
	const maxUint64 = ^uint64(0)
	tests := []struct {
		name   string
		gpa    uint64
		length uint64
		valid  bool
	}{
		{name: "full range", length: PageSize, valid: true},
		{name: "last byte", gpa: PageSize - 1, length: 1, valid: true},
		{name: "empty at start", valid: true},
		{name: "empty inside", gpa: 1, valid: true},
		{name: "empty at end", gpa: PageSize, valid: true},
		{name: "empty past end", gpa: PageSize + 1},
		{name: "nonempty at end", gpa: PageSize, length: 1},
		{name: "crosses end", gpa: PageSize - 1, length: 2},
		{name: "overflow with valid start", gpa: 1, length: maxUint64},
		{name: "overflow with invalid start", gpa: maxUint64, length: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			view, err := m.Slice(tt.gpa, tt.length)
			if !tt.valid {
				if err == nil || view != nil {
					t.Fatalf("Slice(%d, %d) returned %v, %v; want nil and an error", tt.gpa, tt.length, view, err)
				}
				return
			}
			if err != nil || uint64(len(view)) != tt.length || cap(view) != len(view) {
				t.Fatalf("Slice(%d, %d) returned len=%d, cap=%d, err=%v", tt.gpa, tt.length, len(view), cap(view), err)
			}
		})
	}
}

func TestNewGuestMemoryInvalidSize(t *testing.T) {
	maxInt := uint64(^uint(0) >> 1)
	for _, size := range []uint64{0, PageSize + 1, maxInt, ^uint64(0)} {
		if m, err := NewGuestMemory(size); err == nil || m != nil {
			t.Errorf("NewGuestMemory(%d) returned memory=%p, err=%v; want nil and an error", size, m, err)
		}
	}
}

func newTestMemory(t *testing.T, size uint64) *GuestMemory {
	t.Helper()
	m, err := NewGuestMemory(size)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = m.Close() })
	return m
}

func TestGuestMemoryAt(t *testing.T) {
	const base = 0x40000000
	const size = 2 * PageSize
	if _, err := NewGuestMemoryAt(1, PageSize); err == nil {
		t.Fatal("accepted an unaligned guest RAM base")
	}
	if _, err := NewGuestMemoryAt(^uint64(PageSize-1), PageSize); err == nil {
		t.Fatal("accepted a guest RAM range that wraps the GPA space")
	}
	ram, err := NewGuestMemoryAt(base, size)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := ram.Close(); err != nil {
			t.Error(err)
		}
	})
	if ram.BaseGPA() != base || ram.Size() != size {
		t.Fatalf("unexpected guest RAM range %#x + %#x", ram.BaseGPA(), ram.Size())
	}
	for _, gpa := range []uint64{base, base + size - 1} {
		view, err := ram.Slice(gpa, 1)
		if err != nil {
			t.Fatal(err)
		}
		view[0] = 0xa5
	}
	view, err := ram.Slice(base, size)
	if err != nil || view[0] != 0xa5 || view[size-1] != 0xa5 {
		t.Fatalf("views did not alias the mapped endpoints: %v", err)
	}
	for _, request := range [][2]uint64{{base - 1, 1}, {base + size, 1}, {base + 1, ^uint64(0)}, {^uint64(0), 1}} {
		if _, err := ram.Slice(request[0], request[1]); err == nil {
			t.Errorf("accepted invalid range %#x + %#x", request[0], request[1])
		}
	}
	if err := ram.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := ram.Slice(base, 0); err == nil {
		t.Error("accepted slice of closed memory")
	}
}
