package arm64

import (
	"encoding/binary"
	"fmt"
	"math"
	"strings"
)

// VirtIOMMIODevice is one virtio-mmio register window in the guest physical map.
// SPI is the GICv3 shared-peripheral index emitted as interrupts = <0 SPI 4>.
type VirtIOMMIODevice struct {
	Base uint64
	Size uint64
	SPI  uint32
}

// FDTConfig describes the guest RAM, virtual CPUs, and Linux boot parameters.
// VirtIOMMIO is optional; a nil or empty slice keeps the historical device tree.
type FDTConfig struct {
	RAMBase, RAMSize       uint64
	CPUs                   uint32
	BootArgs               string
	InitrdStart, InitrdEnd uint64
	VirtIOMMIO             []VirtIOMMIODevice
}

// BuildFDT builds a version 17 device tree for an ARM64 Virt guest.
func BuildFDT(cfg FDTConfig) ([]byte, error) {
	const (
		gicDistributor    = 0x08000000
		gicRedistributor  = 0x080a0000
		redistributorSize = 0x20000
		uartBase          = 0x09000000
	)
	if cfg.CPUs == 0 || cfg.CPUs > (uartBase-gicRedistributor)/redistributorSize ||
		cfg.RAMSize == 0 || cfg.RAMSize > math.MaxUint64-cfg.RAMBase ||
		strings.ContainsRune(cfg.BootArgs, 0) || len(cfg.BootArgs) > math.MaxUint32-65536 {
		return nil, fmt.Errorf("invalid ARM64 Virt FDT configuration")
	}
	hasInitrd := cfg.InitrdStart != 0 || cfg.InitrdEnd != 0
	if hasInitrd && (cfg.InitrdStart < cfg.RAMBase || cfg.InitrdEnd <= cfg.InitrdStart ||
		cfg.InitrdEnd > cfg.RAMBase+cfg.RAMSize) {
		return nil, fmt.Errorf("ARM64 Virt initrd range is outside guest RAM or empty")
	}
	if err := validateVirtIOMMIO(cfg.VirtIOMMIO); err != nil {
		return nil, err
	}

	f := fdtWriter{names: make(map[string]uint32)}
	f.begin("")
	f.str("compatible", "linux,dummy-virt")
	f.cells("#address-cells", 2)
	f.cells("#size-cells", 2)
	f.cells("interrupt-parent", 1)
	f.begin("chosen")
	f.str("bootargs", cfg.BootArgs)
	f.str("stdout-path", "/pl011@9000000")
	if hasInitrd {
		f.reg("linux,initrd-start", cfg.InitrdStart)
		f.reg("linux,initrd-end", cfg.InitrdEnd)
	}
	f.end()
	f.begin(fmt.Sprintf("memory@%x", cfg.RAMBase))
	f.str("device_type", "memory")
	f.reg("reg", cfg.RAMBase, cfg.RAMSize)
	f.end()
	f.begin("cpus")
	f.cells("#address-cells", 2)
	f.cells("#size-cells", 0)
	for cpu := uint32(0); cpu < cfg.CPUs; cpu++ {
		mpidr := uint64(cpu)
		f.begin(fmt.Sprintf("cpu@%x", mpidr))
		f.str("device_type", "cpu")
		f.str("compatible", "arm,arm-v8")
		f.str("enable-method", "psci")
		f.reg("reg", mpidr)
		f.end()
	}
	f.end()
	f.begin("psci")
	f.str("compatible", "arm,psci-0.2")
	f.str("method", "hvc")
	f.end()
	f.begin("timer")
	f.str("compatible", "arm,armv8-timer")
	f.cells("interrupts", 1, 13, 4, 1, 14, 4, 1, 11, 4, 1, 10, 4)
	f.prop("always-on", nil)
	f.end()
	f.begin("intc@8000000")
	f.str("compatible", "arm,gic-v3")
	f.prop("interrupt-controller", nil)
	f.cells("#interrupt-cells", 3)
	f.cells("phandle", 1)
	f.reg("reg", gicDistributor, 0x10000, gicRedistributor, uint64(cfg.CPUs)*redistributorSize)
	f.end()
	f.begin("apb-pclk")
	f.str("compatible", "fixed-clock")
	f.cells("#clock-cells", 0)
	f.cells("clock-frequency", 24000000)
	f.cells("phandle", 2)
	f.end()
	f.begin("pl011@9000000")
	f.str("compatible", "arm,pl011\x00arm,primecell")
	f.reg("reg", uartBase, 0x1000)
	f.cells("interrupts", 0, 1, 4)
	f.cells("clocks", 2, 2)
	f.str("clock-names", "uartclk\x00apb_pclk")
	f.end()
	for _, dev := range cfg.VirtIOMMIO {
		f.begin(fmt.Sprintf("virtio_mmio@%x", dev.Base))
		f.str("compatible", "virtio,mmio")
		f.reg("reg", dev.Base, dev.Size)
		f.cells("interrupts", 0, dev.SPI, 4) // SPI, level-high
		f.prop("dma-coherent", nil)
		f.end()
	}
	f.end()
	f.token(9) // FDT_END

	const reserveOffset = 40
	const structureOffset = reserveOffset + 16 // Empty reservation map terminator.
	stringsOffset := structureOffset + len(f.structure)
	totalSize := stringsOffset + len(f.strings)
	header := []uint32{0xd00dfeed, uint32(totalSize), structureOffset, uint32(stringsOffset),
		reserveOffset, 17, 16, 0, uint32(len(f.strings)), uint32(len(f.structure))}
	dtb := make([]byte, structureOffset, totalSize)
	for i, value := range header {
		binary.BigEndian.PutUint32(dtb[4*i:], value)
	}
	dtb = append(dtb, f.structure...)
	return append(dtb, f.strings...), nil
}

func validateVirtIOMMIO(devices []VirtIOMMIODevice) error {
	for i, dev := range devices {
		if dev.Size == 0 || dev.Base > math.MaxUint64-dev.Size {
			return fmt.Errorf("invalid ARM64 VirtIO-MMIO range")
		}
		for _, earlier := range devices[:i] {
			if dev.Base < earlier.Base+earlier.Size && earlier.Base < dev.Base+dev.Size {
				return fmt.Errorf("overlapping ARM64 VirtIO-MMIO ranges")
			}
		}
	}
	return nil
}

type fdtWriter struct {
	structure, strings []byte
	names              map[string]uint32
}

func (f *fdtWriter) token(value uint32) {
	f.structure = binary.BigEndian.AppendUint32(f.structure, value)
}

func (f *fdtWriter) padded(value []byte) {
	f.structure = append(f.structure, value...)
	f.structure = append(f.structure, make([]byte, -len(f.structure)&3)...)
}

func (f *fdtWriter) begin(name string) {
	f.token(1) // FDT_BEGIN_NODE
	f.padded(append([]byte(name), 0))
}

func (f *fdtWriter) end() { f.token(2) } // FDT_END_NODE

func (f *fdtWriter) prop(name string, value []byte) {
	offset, ok := f.names[name]
	if !ok {
		offset = uint32(len(f.strings))
		f.names[name] = offset
		f.strings = append(append(f.strings, name...), 0)
	}
	f.token(3) // FDT_PROP
	f.token(uint32(len(value)))
	f.token(offset)
	f.padded(value)
}

func (f *fdtWriter) str(name, value string) {
	f.prop(name, append([]byte(value), 0))
}

func (f *fdtWriter) cells(name string, values ...uint32) {
	var data []byte
	for _, value := range values {
		data = binary.BigEndian.AppendUint32(data, value)
	}
	f.prop(name, data)
}

func (f *fdtWriter) reg(name string, values ...uint64) {
	var data []byte
	for _, value := range values {
		data = binary.BigEndian.AppendUint64(data, value)
	}
	f.prop(name, data)
}
