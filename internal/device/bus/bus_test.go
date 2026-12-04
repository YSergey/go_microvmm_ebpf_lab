package bus

import "testing"

type register struct{ offset, value uint64 }

func (r *register) Read(offset uint64, _ uint32) uint64 {
	r.offset = offset
	return r.value
}

func (r *register) Write(offset uint64, _ uint32, value uint64) {
	r.offset, r.value = offset, value
}

func TestRouting(t *testing.T) {
	var b Bus
	var r register
	if err := b.Map(0x1000, 0x100, &r); err != nil {
		t.Fatal(err)
	}
	for _, addr := range []uint64{0x1000, 0x10fc} {
		if err := b.Write(addr, 4, addr); err != nil || r.offset != addr-0x1000 {
			t.Fatalf("write at %#x: offset %#x, error %v", addr, r.offset, err)
		}
		r.offset = ^uint64(0)
		if got, err := b.Read(addr, 4); err != nil || got != addr || r.offset != addr-0x1000 {
			t.Fatalf("read at %#x: value %#x, offset %#x, error %v", addr, got, r.offset, err)
		}
	}
	for _, addr := range []uint64{0xfff, 0x10fd, 0x1100} {
		_, readErr := b.Read(addr, 4)
		if b.Write(addr, 4, 0) == nil || readErr == nil {
			t.Fatalf("access at %#x succeeded", addr)
		}
	}
}
