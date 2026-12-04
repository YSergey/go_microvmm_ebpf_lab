package arm64

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestBuildFDT(t *testing.T) {
	dtb, err := BuildFDT(FDTConfig{RAMBase: 0x40000000, RAMSize: 0x10000000, CPUs: 2,
		BootArgs: "console=ttyAMA0", InitrdStart: 0x44000000, InitrdEnd: 0x44100000})
	if err != nil {
		t.Fatal(err)
	}
	word := binary.BigEndian.Uint32
	if len(dtb) < 56 || word(dtb) != 0xd00dfeed || word(dtb[4:]) != uint32(len(dtb)) ||
		word(dtb[20:]) != 17 || word(dtb[24:]) != 16 {
		t.Fatalf("invalid DTB header: %x", dtb)
	}
	structure, strings := word(dtb[8:]), word(dtb[12:])
	if structure != 56 || strings <= structure || strings > uint32(len(dtb)) ||
		strings-structure != word(dtb[36:]) || uint32(len(dtb))-strings != word(dtb[32:]) ||
		word(dtb[strings-4:]) != 9 {
		t.Fatal("invalid DTB block offsets or structure terminator")
	}
	for _, value := range []string{"arm,gic-v3", "arm,pl011", "arm,armv8-timer", "arm,psci-0.2",
		"chosen", "cpu@1", "console=ttyAMA0", "linux,initrd-start", "linux,initrd-end"} {
		if !bytes.Contains(dtb, append([]byte(value), 0)) {
			t.Errorf("missing DTB entry %q", value)
		}
	}
	if bytes.Contains(dtb, []byte("virtio,mmio")) || bytes.Contains(dtb, []byte("dma-coherent")) {
		t.Fatal("empty VirtIOMMIO changed the device tree")
	}
}

func TestBuildFDTVirtIOMMIO(t *testing.T) {
	devices := []VirtIOMMIODevice{
		{Base: 0x0a000000, Size: 0x200, SPI: 16},
		{Base: 0x0a000200, Size: 0x200, SPI: 17},
	}
	dtb, err := BuildFDT(FDTConfig{RAMBase: 0x40000000, RAMSize: 0x10000000, CPUs: 1,
		BootArgs: "console=ttyAMA0", VirtIOMMIO: devices})
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"arm,pl011", "virtio,mmio", "virtio_mmio@a000000",
		"virtio_mmio@a000200", "dma-coherent"} {
		if !bytes.Contains(dtb, append([]byte(value), 0)) {
			t.Errorf("missing DTB entry %q", value)
		}
	}
	for _, dev := range devices {
		reg := binary.BigEndian.AppendUint64(binary.BigEndian.AppendUint64(nil, dev.Base), dev.Size)
		irq := binary.BigEndian.AppendUint32(
			binary.BigEndian.AppendUint32(binary.BigEndian.AppendUint32(nil, 0), dev.SPI), 4)
		if !bytes.Contains(dtb, reg) || !bytes.Contains(dtb, irq) {
			t.Errorf("missing reg or level-high SPI interrupt for virtio_mmio@%x", dev.Base)
		}
	}
}

func TestBuildFDTVirtIOMMIORejected(t *testing.T) {
	cfg := FDTConfig{RAMBase: 0x40000000, RAMSize: 0x10000000, CPUs: 1}
	for _, devices := range [][]VirtIOMMIODevice{
		{{Base: 0x0a000000, Size: 0, SPI: 16}},
		{{Base: ^uint64(0), Size: 1, SPI: 16}},
		{{Base: 0x0a000100, Size: 0x200, SPI: 17}, {Base: 0x0a000000, Size: 0x200, SPI: 16}},
	} {
		cfg.VirtIOMMIO = devices
		if _, err := BuildFDT(cfg); err == nil {
			t.Fatalf("accepted VirtIO-MMIO devices %+v", devices)
		}
	}
}
