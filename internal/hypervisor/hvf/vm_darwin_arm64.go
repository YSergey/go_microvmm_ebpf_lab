//go:build darwin && arm64

// Package hvf implements the Apple Silicon Hypervisor.framework backend.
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
	"github.com/YSergey/go_microvmm_ebpf_lab/internal/memory"
)

var _ hypervisor.VM = (*VM)(nil)

// VM owns the process's Hypervisor.framework virtual machine.
type VM struct {
	mu     sync.Mutex
	closed bool
	memory *memory.GuestMemory
	pin    runtime.Pinner
	gic    *gic
	vcpus  map[uint32]struct{}
}

// NewVM creates the process's Hypervisor.framework VM.
func NewVM() (*VM, error) {
	if err := hvError("hv_vm_create", C.hv_vm_create(nil)); err != nil {
		return nil, err
	}
	return &VM{vcpus: make(map[uint32]struct{})}, nil
}

func (vm *VM) MapMemory(guestMemory *memory.GuestMemory) error {
	vm.mu.Lock()
	defer vm.mu.Unlock()
	if vm.closed {
		return fmt.Errorf("map memory: VM is closed")
	}
	if vm.memory != nil {
		return fmt.Errorf("map memory: guest RAM is already mapped")
	}
	if guestMemory == nil || guestMemory.Size() == 0 || guestMemory.Size()%memory.PageSize != 0 {
		return fmt.Errorf("map memory: guest RAM must be a nonzero multiple of %d bytes", memory.PageSize)
	}
	size := guestMemory.Size()
	if vm.gic != nil && vm.gic.overlaps(guestMemory) {
		return fmt.Errorf("map memory: guest RAM overlaps the GIC address space")
	}
	base := guestMemory.Base()
	if gpa := guestMemory.BaseGPA(); gpa != 0 {
		if base == nil || size == 0 {
			return fmt.Errorf("map memory: guest RAM is closed")
		}
		const permissions = C.HV_MEMORY_READ | C.HV_MEMORY_WRITE | C.HV_MEMORY_EXEC
		if err := hvError("hv_vm_map", C.hv_vm_map(base, C.hv_ipa_t(gpa), C.size_t(size), permissions)); err != nil {
			return err
		}
		vm.memory = guestMemory
		return nil
	}
	vm.pin.Pin(base)
	err := hvError("hv_vm_map", C.hv_vm_map(base, 0, C.size_t(size), C.HV_MEMORY_READ|C.HV_MEMORY_WRITE|C.HV_MEMORY_EXEC))
	if err != nil {
		vm.pin.Unpin()
		return err
	}
	vm.memory = guestMemory
	return nil
}

func (vm *VM) CreateVCPU(id uint32) (hypervisor.VCPU, error) {
	vm.mu.Lock()
	defer vm.mu.Unlock()
	if vm.closed {
		return nil, fmt.Errorf("create vCPU: VM is closed")
	}
	if _, exists := vm.vcpus[id]; exists {
		return nil, fmt.Errorf("create vCPU: id %d already exists", id)
	}
	cpu, err := newVCPU(vm, id)
	if err != nil {
		return nil, err
	}
	vm.vcpus[id] = struct{}{}
	return cpu, nil
}

// Close destroys the VM after all its vCPUs have been closed.
func (vm *VM) Close() error {
	vm.mu.Lock()
	defer vm.mu.Unlock()
	if vm.closed {
		return nil
	}
	if len(vm.vcpus) != 0 {
		return fmt.Errorf("close VM: %d vCPUs still open", len(vm.vcpus))
	}
	if err := hvError("hv_vm_destroy", C.hv_vm_destroy()); err != nil {
		return err
	}
	vm.closed = true
	vm.pin.Unpin()
	vm.memory = nil
	return nil
}

func hvError(operation string, result C.hv_return_t) error {
	if result == C.HV_SUCCESS {
		return nil
	}
	return fmt.Errorf("%s failed with Hypervisor.framework status %#08x", operation, uint32(result))
}
