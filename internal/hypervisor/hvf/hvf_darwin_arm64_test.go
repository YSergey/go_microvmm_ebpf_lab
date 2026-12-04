//go:build darwin && arm64

package hvf_test

import (
	"encoding/binary"
	"testing"

	"github.com/YSergey/go_microvmm_ebpf_lab/internal/hypervisor"
	"github.com/YSergey/go_microvmm_ebpf_lab/internal/hypervisor/hvf"
	"github.com/YSergey/go_microvmm_ebpf_lab/internal/memory"
)

func TestMMIOThenHVC(t *testing.T) {
	const (
		ramBase      = 0x40000000
		mmioAddress  = 0x10000000
		mmioValue    = 0x12345678
		hvcImmediate = 0x42
	)
	ram, err := memory.NewGuestMemoryAt(ramBase, memory.PageSize)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := ram.Close(); err != nil {
			t.Error(err)
		}
	})
	program, err := ram.Slice(ramBase, 8)
	if err != nil {
		t.Fatal(err)
	}
	binary.LittleEndian.PutUint32(program, 0xb9000001) // str w1, [x0]
	binary.LittleEndian.PutUint32(program[4:], 0xd4000002|(hvcImmediate<<5))

	vm, err := hvf.NewVM()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := vm.Close(); err != nil {
			t.Error(err)
		}
	})
	if err := vm.MapMemory(ram); err != nil {
		t.Fatal(err)
	}
	gic, err := vm.CreateGIC()
	if err != nil {
		t.Fatal(err)
	}
	if gic.DistributorSize() == 0 || gic.RedistributorSize() == 0 {
		t.Fatal("GIC region sizes must be nonzero")
	}
	cpu, err := vm.CreateVCPU(0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := cpu.Close(); err != nil {
			t.Error(err)
		}
	})
	if err := cpu.SetSysReg(hvf.SysSCTLR_EL1, 0x30d00800); err != nil {
		t.Fatal(err)
	}
	if err := cpu.SetVTimerMask(true); err != nil {
		t.Fatal(err)
	}
	for _, reg := range []struct {
		id    uint32
		value uint64
	}{
		{hvf.RegCPSR, 0x3c5}, // EL1h with DAIF masked.
		{hvf.RegPC, ramBase},
		{hvf.RegX0, mmioAddress},
		{hvf.RegX0 + 1, mmioValue},
	} {
		if err := cpu.SetReg(reg.id, reg.value); err != nil {
			t.Fatal(err)
		}
	}

	event, err := cpu.Run()
	if err != nil {
		t.Fatal(err)
	}
	wantMMIO := hypervisor.MMIOExit{Address: mmioAddress, Size: 4, Register: 1, Write: true}
	if event != wantMMIO {
		t.Fatalf("first exit = %#v, want %#v", event, wantMMIO)
	}
	value, err := cpu.GetReg(hvf.RegX0 + wantMMIO.Register)
	if err != nil {
		t.Fatal(err)
	}
	if value != mmioValue {
		t.Fatalf("MMIO write value = %#x, want %#x", value, mmioValue)
	}
	pc, err := cpu.GetReg(hvf.RegPC)
	if err != nil {
		t.Fatal(err)
	}
	if pc != ramBase {
		t.Fatalf("MMIO exit PC = %#x, want 0", pc)
	}
	if err := cpu.SetReg(hvf.RegPC, pc+4); err != nil {
		t.Fatal(err)
	}

	event, err = cpu.Run()
	if err != nil {
		t.Fatal(err)
	}
	wantHVC := hypervisor.HVCExit{Immediate: hvcImmediate}
	if event != wantHVC {
		t.Fatalf("second exit = %#v, want %#v", event, wantHVC)
	}
}
