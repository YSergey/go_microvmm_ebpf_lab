package bus

import "fmt"

// Device receives byte offsets relative to its mapping.
type Device interface {
	Read(offset uint64, size uint32) uint64
	Write(offset uint64, size uint32, value uint64)
}

// Bus has no mappings at its zero value. Configure mappings before dispatch.
type Bus struct{ mappings []mapping }

type mapping struct {
	base, last uint64
	device     Device
}

func (b *Bus) Map(base, size uint64, device Device) error {
	if size == 0 || size-1 > ^uint64(0)-base || device == nil {
		return fmt.Errorf("invalid MMIO mapping at %#x with size %#x", base, size)
	}
	last := base + (size - 1)
	for _, m := range b.mappings {
		if base <= m.last && m.base <= last {
			return fmt.Errorf("MMIO mapping at %#x overlaps mapping at %#x", base, m.base)
		}
	}
	b.mappings = append(b.mappings, mapping{base, last, device})
	return nil
}

func (b *Bus) lookup(addr uint64, size uint32) (Device, uint64, error) {
	for _, m := range b.mappings {
		if size != 0 && addr >= m.base && addr <= m.last && uint64(size-1) <= m.last-addr {
			return m.device, addr - m.base, nil
		}
	}
	return nil, 0, fmt.Errorf("unmapped MMIO access at %#x with size %d", addr, size)
}

func (b *Bus) Read(addr uint64, size uint32) (uint64, error) {
	device, offset, err := b.lookup(addr, size)
	if err != nil {
		return 0, err
	}
	return device.Read(offset, size), nil
}

func (b *Bus) Write(addr uint64, size uint32, value uint64) error {
	device, offset, err := b.lookup(addr, size)
	if err != nil {
		return err
	}
	device.Write(offset, size, value)
	return nil
}
