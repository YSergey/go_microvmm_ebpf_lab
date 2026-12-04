package virtio

import (
	"bytes"
	"github.com/YSergey/go_microvmm_ebpf_lab/internal/memory"
	"os"
	"testing"
)

func TestIRQClear(t *testing.T) {
	for _, clear := range [][2]uint64{{0x64, 2}, {0x70, 0}} {
		m := &MMIO{status: driverOK, interrupt: 3}
		var levels []bool
		m.SetIRQ(func(level bool) { levels = append(levels, level) })
		m.Write(0x64, 4, 1)
		if len(levels) != 1 || !levels[0] || m.interrupt != 2 {
			t.Fatalf("partial acknowledgement left IRQ levels %v and interrupt status %#x", levels, m.interrupt)
		}
		m.Write(clear[0], 4, clear[1])
		if len(levels) != 2 || levels[1] || m.interrupt != 0 {
			t.Fatalf("register %#x left IRQ levels %v and interrupt status %#x", clear[0], levels, m.interrupt)
		}
	}
}

func TestBlockReadOnly(t *testing.T) {
	ram, err := memory.NewGuestMemory(memory.PageSize)
	if err != nil {
		t.Fatal(err)
	}
	defer ram.Close()
	want := bytes.Repeat([]byte{0xa5}, 512)
	m, err := NewBlock(ram, bytes.NewReader(want), nil, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got := m.Read(0x10, 4); got != 1<<5 {
		t.Fatalf("device features = %#x, want VIRTIO_BLK_F_RO", got)
	}
	for _, reg := range [][2]uint64{{0x70, 3}, {0x20, 1 << 5}, {0x24, 1}, {0x20, 1}, {0x70, 11}} {
		m.Write(reg[0], 4, reg[1])
	}
	if m.Read(0x70, 4)&featuresOK == 0 {
		t.Fatal("read-only feature negotiation failed")
	}
	header, data := make([]byte, 16), make([]byte, 512)
	if code, n := m.transfer(header, []descriptor{{data: data, write: true}}); code != 0 || n != 512 || !bytes.Equal(data, want) {
		t.Fatalf("read-only backing read returned status %d, length %d, matching data %t", code, n, bytes.Equal(data, want))
	}
	le.PutUint32(header, 1)
	if code, n := m.transfer(header, []descriptor{{data: data}}); code != 1 || n != 0 {
		t.Fatalf("read-only backing write returned status %d, length %d", code, n)
	}
}

func TestBlockNotify(t *testing.T) {
	ram, err := memory.NewGuestMemory(memory.PageSize)
	if err != nil {
		t.Fatal(err)
	}
	defer ram.Close()
	file, err := os.CreateTemp(t.TempDir(), "disk")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	m, err := NewBlock(ram, file, file, 2)
	if err != nil {
		t.Fatal(err)
	}
	var irq bool
	m.SetIRQ(func(level bool) { irq = level })
	for _, reg := range [][2]uint64{{0x70, 3}, {0x24, 1}, {0x20, 1}, {0x70, 11}, {0x38, 4}, {0x80, 0x100}, {0x90, 0x200}, {0xa0, 0x300}, {0x44, 1}, {0x70, 15}} {
		m.Write(reg[0], 4, reg[1])
	}
	mem, _ := ram.Slice(0, memory.PageSize)
	data := mem[0x600:0x800]
	want := bytes.Repeat([]byte{0xa5}, len(data))
	copy(data, want)
	for i, d := range [][3]uint32{{0x500, 16, 1}, {0x600, 512, 1}, {0x800, 1, 2}} {
		entry := mem[0x100+16*i:]
		le.PutUint64(entry, uint64(d[0]))
		le.PutUint32(entry[8:], d[1])
		le.PutUint16(entry[12:], uint16(d[2]))
		le.PutUint16(entry[14:], uint16(i+1))
	}
	le.PutUint64(mem[0x508:], 1)
	for i, kind := range []uint32{1, 0} {
		clear(data[:len(data)*int(1-kind)])
		le.PutUint32(mem[0x500:], kind)
		le.PutUint16(mem[0x11c:], uint16(3-2*kind))
		le.PutUint16(mem[0x202:], uint16(i+1))
		mem[0x800] = 0xff
m.Write(0x50, 4, 0)
		if !irq {
			t.Fatal("queue completion did not assert IRQ")
		}
		entry := mem[0x304+8*i:]
		if mem[0x800] != 0 || le.Uint16(mem[0x302:]) != uint16(i+1) ||
			le.Uint32(entry) != 0 || le.Uint32(entry[4:]) != 1+512*(1-kind) {
			t.Fatalf("request type %d: status %d, used ring %x", kind, mem[0x800], mem[0x300:0x314])
		}
	}
	if !bytes.Equal(data, want) {
		t.Fatal("read did not return the bytes written to disk")
	}
}
