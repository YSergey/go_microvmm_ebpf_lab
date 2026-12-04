//go:build darwin && arm64

package hvf

/*
#cgo LDFLAGS: -framework Hypervisor
#include <Hypervisor/Hypervisor.h>
*/
import "C"

import (
	"fmt"
	"runtime"
	"sync"

	"github.com/YSergey/go_microvmm_ebpf_lab/internal/hypervisor"
)

const (
	RegX0        = uint32(C.HV_REG_X0)
	RegPC        = uint32(C.HV_REG_PC)
	RegCPSR      = uint32(C.HV_REG_CPSR)
	SysSCTLR_EL1 = uint32(C.HV_SYS_REG_SCTLR_EL1)
	RegX1        = uint32(C.HV_REG_X1)
	RegX2        = uint32(C.HV_REG_X2)
	RegX3        = uint32(C.HV_REG_X3)
	SysMPIDR_EL1 = uint32(C.HV_SYS_REG_MPIDR_EL1)
	SysTTBR0_EL1 = uint32(C.HV_SYS_REG_TTBR0_EL1)
	SysTTBR1_EL1 = uint32(C.HV_SYS_REG_TTBR1_EL1)
	SysTCR_EL1   = uint32(C.HV_SYS_REG_TCR_EL1)
	SysMAIR_EL1  = uint32(C.HV_SYS_REG_MAIR_EL1)
	SysVBAR_EL1  = uint32(C.HV_SYS_REG_VBAR_EL1)

	// Architectural encodings for registers used by the guest kernel.
	SysCNTKCTL_EL1   uint32 = 0xc708
	SysCNTV_CTL_EL0  uint32 = 0xdf19
	SysCNTV_CVAL_EL0 uint32 = 0xdf1a
	SysCPACR_EL1     uint32 = 0xc082
	SysELR_EL1       uint32 = 0xc201
	SysSP_EL1        uint32 = 0xe208
	SysSPSR_EL1      uint32 = 0xc200
)

var _ hypervisor.VCPU = (*vcpu)(nil)

type vcpu struct {
	cancelMu sync.Mutex
	vm       *VM
	id       uint32
	mu       sync.Mutex
	closed   bool
	commands chan func() error
	results  chan error
	handle   C.hv_vcpu_t
	exit     *C.hv_vcpu_exit_t
}

// Cancel requests that a running vCPU return from Run.
func (cpu *vcpu) Cancel() error {
	cpu.cancelMu.Lock()
	defer cpu.cancelMu.Unlock()
	if cpu.closed {
		return fmt.Errorf("cancel vCPU: vCPU is closed")
	}
	handle := cpu.handle
	return hvError("hv_vcpus_exit", C.hv_vcpus_exit(&handle, 1))
}

func (cpu *vcpu) SetVTimerMask(masked bool) error {
	return cpu.call(func() error {
		return hvError("hv_vcpu_set_vtimer_mask", C.hv_vcpu_set_vtimer_mask(cpu.handle, C.bool(masked)))
	})
}

func newVCPU(vm *VM, id uint32) (*vcpu, error) {
	cpu := &vcpu{
		vm:       vm,
		id:       id,
		commands: make(chan func() error),
		results:  make(chan error),
	}
	go cpu.serve()
	if err := <-cpu.results; err != nil {
		return nil, err
	}
	return cpu, nil
}

func (cpu *vcpu) serve() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	var handle C.hv_vcpu_t
	var exit *C.hv_vcpu_exit_t
	err := hvError("hv_vcpu_create", C.hv_vcpu_create(&handle, &exit, nil))
	cpu.handle, cpu.exit = handle, exit
	cpu.results <- err
	if err != nil {
		return
	}
	for command := range cpu.commands {
		cpu.results <- command()
	}
}

func (cpu *vcpu) call(command func() error) error {
	cpu.mu.Lock()
	defer cpu.mu.Unlock()
	if cpu.closed {
		return fmt.Errorf("vCPU %d is closed", cpu.id)
	}
	cpu.commands <- command
	return <-cpu.results
}

// Run reports a guest data abort with a valid access syndrome as a candidate
// MMIO exit. The caller handles the access and advances PC before resuming.
func (cpu *vcpu) Run() (hypervisor.ExitEvent, error) {
	var event hypervisor.ExitEvent
	err := cpu.call(func() error {
		if err := hvError("hv_vcpu_run", C.hv_vcpu_run(cpu.handle)); err != nil {
			return err
		}
		switch cpu.exit.reason {
		case C.HV_EXIT_REASON_VTIMER_ACTIVATED:
			event = hypervisor.VTimerExit{}
		case C.HV_EXIT_REASON_CANCELED:
			event = hypervisor.CanceledExit{}
		case C.HV_EXIT_REASON_EXCEPTION:
			esr := uint64(cpu.exit.exception.syndrome)
			switch (esr >> 26) & 0x3f {
			case 0x18: // Trapped AArch64 system-register access.
				event = hypervisor.SysRegExit{ESR: esr}
			case 0x01: // Trapped WFI or WFE. ISS bit 0 selects WFE.
				if esr&1 == 0 {
					event = hypervisor.WFIExit{}
				} else {
					event = hypervisor.UnknownExit{ESR: esr}
				}
			default:
				event = hypervisor.DecodeESR(esr, uint64(cpu.exit.exception.physical_address))
			}
		default:
			return fmt.Errorf("hv_vcpu_run returned unsupported exit reason %d", cpu.exit.reason)
		}
		return nil
	})
	return event, err
}

func (cpu *vcpu) GetReg(reg uint32) (uint64, error) {
	var value C.uint64_t
	err := cpu.call(func() error {
		return hvError("hv_vcpu_get_reg", C.hv_vcpu_get_reg(cpu.handle, C.hv_reg_t(reg), &value))
	})
	return uint64(value), err
}

func (cpu *vcpu) SetReg(reg uint32, value uint64) error {
	return cpu.call(func() error {
		return hvError("hv_vcpu_set_reg", C.hv_vcpu_set_reg(cpu.handle, C.hv_reg_t(reg), C.uint64_t(value)))
	})
}

func (cpu *vcpu) GetSysReg(reg uint32) (uint64, error) {
	var value C.uint64_t
	err := cpu.call(func() error {
		return hvError("hv_vcpu_get_sys_reg", C.hv_vcpu_get_sys_reg(cpu.handle, C.hv_sys_reg_t(reg), &value))
	})
	return uint64(value), err
}

func (cpu *vcpu) SetSysReg(reg uint32, value uint64) error {
	return cpu.call(func() error {
		return hvError("hv_vcpu_set_sys_reg", C.hv_vcpu_set_sys_reg(cpu.handle, C.hv_sys_reg_t(reg), C.uint64_t(value)))
	})
}

func (cpu *vcpu) Close() error {
	cpu.mu.Lock()
	cpu.cancelMu.Lock()
	defer cpu.cancelMu.Unlock()
	defer cpu.mu.Unlock()
	if cpu.closed {
		return nil
	}
	cpu.commands <- func() error {
		return hvError("hv_vcpu_destroy", C.hv_vcpu_destroy(cpu.handle))
	}
	if err := <-cpu.results; err != nil {
		return err
	}
	cpu.closed = true
	close(cpu.commands)
	cpu.vm.mu.Lock()
	delete(cpu.vm.vcpus, cpu.id)
	cpu.vm.mu.Unlock()
	return nil
}
