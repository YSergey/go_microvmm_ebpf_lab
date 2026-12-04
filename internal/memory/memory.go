// Package memory provides page-aligned guest physical memory.
package memory

import (
	"fmt"
	"syscall"
	"unsafe"
)

const PageSize = 16 * 1024

// GuestMemory owns an anonymous mapping. Close it after the VM and all
// users of its slices and host pointer have stopped accessing it.
type GuestMemory struct {
	baseGPA uint64
	mapping []byte
	data    []byte
}

// NewGuestMemory allocates guest RAM at GPA zero.
func NewGuestMemory(size uint64) (*GuestMemory, error) {
	return NewGuestMemoryAt(0, size)
}

// NewGuestMemoryAt allocates size bytes of guest RAM at a page-aligned GPA.
func NewGuestMemoryAt(baseGPA, size uint64) (*GuestMemory, error) {
	if baseGPA%PageSize != 0 || size == 0 || size%PageSize != 0 {
		return nil, fmt.Errorf("guest memory base %#x and nonzero size %#x must be page aligned", baseGPA, size)
	}
	if size > ^uint64(0)-baseGPA {
		return nil, fmt.Errorf("guest memory range overflows GPA space")
	}
	// A host with smaller pages may return a mapping that needs an
	// alignment prefix before it can be passed to HVF.
	var padding uint64
	if syscall.Getpagesize()%PageSize != 0 {
		padding = PageSize - 1
	}
	if size > uint64(^uint(0)>>1)-padding {
		return nil, fmt.Errorf("guest memory size %#x exceeds host limit", size)
	}
	mapping, err := syscall.Mmap(-1, 0, int(size+padding), syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_PRIVATE|syscall.MAP_ANON)
	if err != nil {
		return nil, fmt.Errorf("map guest memory: %w", err)
	}
	offset := int(-uintptr(unsafe.Pointer(unsafe.SliceData(mapping))) & (PageSize - 1))
	end := offset + int(size)
	return &GuestMemory{baseGPA: baseGPA, mapping: mapping, data: mapping[offset:end:end]}, nil
}

func (m *GuestMemory) BaseGPA() uint64 { return m.baseGPA }

func (m *GuestMemory) Size() uint64 { return uint64(len(m.data)) }

func (m *GuestMemory) Base() unsafe.Pointer { return unsafe.Pointer(unsafe.SliceData(m.data)) }

// Slice returns a bounded view of length bytes starting at gpa.
func (m *GuestMemory) Slice(gpa, length uint64) ([]byte, error) {
	if m.mapping == nil || gpa < m.baseGPA {
		return nil, fmt.Errorf("GPA %#x is outside guest memory", gpa)
	}
	offset := gpa - m.baseGPA
	size := m.Size()
	if offset > size || length > size-offset {
		return nil, fmt.Errorf("GPA %#x with length %#x is outside guest memory", gpa, length)
	}
	end := offset + length
	return m.data[offset:end:end], nil
}

// Close releases the host mapping. It is safe to call again after success.
func (m *GuestMemory) Close() error {
	if m.mapping == nil {
		return nil
	}
	if err := syscall.Munmap(m.mapping); err != nil {
		return fmt.Errorf("unmap guest memory: %w", err)
	}
	m.mapping, m.data = nil, nil
	return nil
}
