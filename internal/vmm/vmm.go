//go:build darwin && arm64 && cgo

package vmm

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"

	"github.com/YSergey/go_microvmm_ebpf_lab/internal/arch/arm64"
	"github.com/YSergey/go_microvmm_ebpf_lab/internal/device/bus"
	"github.com/YSergey/go_microvmm_ebpf_lab/internal/device/serial"
	"github.com/YSergey/go_microvmm_ebpf_lab/internal/hypervisor"
	"github.com/YSergey/go_microvmm_ebpf_lab/internal/hypervisor/hvf"
	"github.com/YSergey/go_microvmm_ebpf_lab/internal/memory"
)

const ramBase = 0x40000000

type BootConfig struct {
	bootArgs string
	ramSize  uint64
}

func NewBootConfig(bootArgs string, memoryMiB uint64) (BootConfig, error) {
	// Guest memory must fit in a Go slice and its physical end must not overflow.
	if memoryMiB == 0 || memoryMiB > uint64(^uint(0)>>1)>>20 {
		return BootConfig{}, fmt.Errorf("invalid guest RAM size: %d MiB", memoryMiB)
	}
	return BootConfig{bootArgs: bootArgs, ramSize: memoryMiB << 20}, nil
}

// Run boots an arm64 Image with 256 MiB of guest RAM.
func Run(image []byte, bootArgs string, output io.Writer) error {
	return (BootConfig{bootArgs: bootArgs, ramSize: 256 << 20}).Run(image, output)
}

// Run boots an arm64 Image and returns nil when the guest requests PSCI power off.
func (config BootConfig) Run(image []byte, output io.Writer) (err error) {
	const uartBase = 0x09000000
	ramSize := config.ramSize
	if ramSize == 0 {
		return errors.New("guest RAM size must be positive")
	}
	ram, err := memory.NewGuestMemoryAt(ramBase, ramSize)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, ram.Close()) }()
	entry, err := arm64.LoadImage(ram, image, ramBase)
	if err != nil {
		return err
	}
	dtb, err := arm64.BuildFDT(arm64.FDTConfig{RAMBase: ramBase, RAMSize: ramSize, CPUs: 1, BootArgs: config.bootArgs})
	if err != nil {
		return err
	}
	imageEnd := entry + max(uint64(len(image)), binary.LittleEndian.Uint64(image[16:24]))
	dtbAddress := (imageEnd + 7) &^ 7
	dst, err := ram.Slice(dtbAddress, uint64(len(dtb)))
	if err != nil {
		return fmt.Errorf("place device tree: %w", err)
	}
	copy(dst, dtb)
	vm, err := hvf.NewVM()
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, vm.Close()) }()
	if err := vm.MapMemory(ram); err != nil {
		return err
	}
	gic, err := vm.CreateGIC()
	if err != nil {
		return err
	}
	var irqErr error
	uart := serial.NewPL011(func(asserted bool) { irqErr = errors.Join(irqErr, gic.SetSPI(33, asserted)) })
	var mmio bus.Bus
	if err := mmio.Map(uartBase, 0x1000, uart); err != nil {
		return err
	}
	cpu, err := vm.CreateVCPU(0)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, cpu.Close()) }()
	if err := errors.Join(cpu.SetSysReg(hvf.SysSCTLR_EL1, 0x30d00800),
		cpu.SetReg(hvf.RegCPSR, 0x3c5), cpu.SetReg(hvf.RegPC, entry), cpu.SetReg(hvf.RegX0, dtbAddress),
		cpu.SetReg(hvf.RegX1, 0), cpu.SetReg(hvf.RegX2, 0), cpu.SetReg(hvf.RegX3, 0)); err != nil {
		return err
	}
	var tx [16]byte
	for {
		event, err := cpu.Run()
		if err != nil {
			return err
		}
		switch exit := event.(type) {
		case hypervisor.MMIOExit:
			if err := emulateMMIO(cpu, &mmio, exit); err != nil {
				return err
			}
			n := uart.DrainTX(tx[:])
			_, writeErr := bytes.NewReader(tx[:n]).WriteTo(output)
			if err := errors.Join(irqErr, writeErr); err != nil {
				return err
			}
		case hypervisor.HVCExit:
			fn, fnErr := cpu.GetReg(hvf.RegX0)
			arg, argErr := cpu.GetReg(hvf.RegX1)
			if err := errors.Join(fnErr, argErr); err != nil {
				return err
			}
			result, action := handlePSCI(fn, arg)
			switch action {
			case psciPowerOff:
				return nil
			case psciReset:
				return errors.New("guest requested PSCI system reset")
			}
			if err := cpu.SetReg(hvf.RegX0, result); err != nil {
				return err
			}
			continue // HVC already advances PC.
		case hypervisor.WFIExit:
		case hypervisor.VTimerExit:
			continue
		case hypervisor.CanceledExit:
			return errors.New("vCPU canceled")
		default:
			return fmt.Errorf("unsupported vCPU exit %#v", event)
		}
		pc, err := cpu.GetReg(hvf.RegPC)
		if err != nil {
			return err
		}
		if err := cpu.SetReg(hvf.RegPC, pc+4); err != nil {
			return err
		}
	}
}

func emulateMMIO(cpu hypervisor.VCPU, mmio *bus.Bus, exit hypervisor.MMIOExit) error {
	reg := hvf.RegX0 + exit.Register
	width := uint32(exit.Size)
	mask := ^uint64(0) >> (64 - 8*width)
	if exit.Write {
		if exit.Register == 31 {
			return mmio.Write(exit.Address, width, 0)
		}
		value, err := cpu.GetReg(reg)
		if err != nil {
			return err
		}
		return mmio.Write(exit.Address, width, value&mask)
	}
	value, err := mmio.Read(exit.Address, width)
	if err != nil || exit.Register == 31 {
		return err
	}
	value &= mask
	if exit.SignExtend {
		shift := 64 - 8*width
		value = uint64(int64(value<<shift) >> shift)
	}
	if !exit.Register64 && width < 8 {
		value = uint64(uint32(value))
	}
	return cpu.SetReg(reg, value)
}
