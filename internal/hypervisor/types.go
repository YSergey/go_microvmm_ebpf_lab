// Package hypervisor defines the platform-independent virtual machine contract.
package hypervisor

import "github.com/YSergey/go_microvmm_ebpf_lab/internal/memory"

// VM owns guest memory mappings and provides access to virtual CPUs and the GIC.
type VM interface {
	// MapMemory maps RAM at its configured guest physical base.
	// The caller must keep the RAM open until the VM closes.
	MapMemory(guestMemory *memory.GuestMemory) error
	CreateGIC() (GIC, error)
	CreateVCPU(id uint32) (VCPU, error)
	Close() error
}

// GIC exposes interrupt injection and guest physical addresses for the
// interrupt controller's register frames.
type GIC interface {
	SetSPI(interruptID uint32, asserted bool) error
	RedistributorBase() uint64
	DistributorBase() uint64
	RedistributorSize() uint64
	DistributorSize() uint64
}

// VCPU exposes execution and architectural register access.
type VCPU interface {
	Run() (ExitEvent, error)
	// Cancel requests a VM exit and may be called concurrently with Run.
	Cancel() error
	SetVTimerMask(masked bool) error
	GetReg(reg uint32) (uint64, error)
	SetReg(reg uint32, value uint64) error
	GetSysReg(reg uint32) (uint64, error)
	SetSysReg(reg uint32, value uint64) error
	Close() error
}

// ExitEvent is a reason why guest execution returned to the caller.
type ExitEvent interface {
	exitEvent()
}

// VTimerExit reports activation of the guest virtual timer.
type VTimerExit struct{}

func (VTimerExit) exitEvent() {}

// MMIOExit describes a data access that needs emulation. For writes, the
// caller reads the value from Register. For reads, it writes the result there.
// Register 31 denotes the zero register and requires no register access.
type MMIOExit struct {
	Address    uint64 // Guest physical address.
	Size       uint8  // Access width in bytes.
	Register   uint32 // Architectural transfer register.
	Write      bool
	SignExtend bool // Whether a load sign-extends to the destination width.
	Register64 bool // Whether the transfer register is 64 bits wide.
}

// HVCExit describes a guest hypervisor call.
type HVCExit struct {
	Immediate uint16
}

// SysRegExit preserves the syndrome for a trapped system-register access.
type SysRegExit struct {
	ESR uint64
}

// WFIExit reports a guest wait-for-interrupt instruction.
type WFIExit struct{}

// CanceledExit reports that execution was interrupted by the host.
type CanceledExit struct{}

// UnknownExit preserves the syndrome of an unrecognized or unsupported exit.
type UnknownExit struct {
	ESR uint64
}

func (MMIOExit) exitEvent()     {}
func (HVCExit) exitEvent()      {}
func (SysRegExit) exitEvent()   {}
func (WFIExit) exitEvent()      {}
func (CanceledExit) exitEvent() {}
func (UnknownExit) exitEvent()  {}
