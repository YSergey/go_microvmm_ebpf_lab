//go:build darwin && arm64

package hvf

/*
#cgo LDFLAGS: -framework Hypervisor
#include <Hypervisor/Hypervisor.h>
#include <Hypervisor/hv_gic.h>
#include <os/object.h>

static void release_gic_config(hv_gic_config_t config) {
	os_release(config);
}
*/
import "C"

import (
	"fmt"

	"github.com/YSergey/go_microvmm_ebpf_lab/internal/hypervisor"
	"github.com/YSergey/go_microvmm_ebpf_lab/internal/memory"
)

const (
	distributorBase   = 0x08000000
	redistributorBase = 0x080a0000
)

var _ hypervisor.GIC = (*gic)(nil)

type gic struct {
	vm                *VM
	distributorSize   uint64
	redistributorSize uint64
}

func (g *gic) DistributorSize() uint64   { return g.distributorSize }
func (g *gic) RedistributorSize() uint64 { return g.redistributorSize }

func (g *gic) overlaps(ram *memory.GuestMemory) bool {
	base, end := ram.BaseGPA(), ram.BaseGPA()+ram.Size()
	return (base < distributorBase+g.distributorSize && distributorBase < end) ||
		(base < redistributorBase+g.redistributorSize && redistributorBase < end)
}

func (vm *VM) CreateGIC() (hypervisor.GIC, error) {
	vm.mu.Lock()
	defer vm.mu.Unlock()
	if vm.closed {
		return nil, fmt.Errorf("create GIC: VM is closed")
	}
	if vm.gic != nil {
		return nil, fmt.Errorf("create GIC: interrupt controller already exists")
	}
	if len(vm.vcpus) != 0 {
		return nil, fmt.Errorf("create GIC: close existing vCPUs first")
	}
	var distSize, redistSize C.size_t
	if err := hvError("hv_gic_get_distributor_size", C.hv_gic_get_distributor_size(&distSize)); err != nil {
		return nil, err
	}
	if err := hvError("hv_gic_get_redistributor_size", C.hv_gic_get_redistributor_size(&redistSize)); err != nil {
		return nil, err
	}
	controller := &gic{vm: vm, distributorSize: uint64(distSize), redistributorSize: uint64(redistSize)}
	if vm.memory != nil && controller.overlaps(vm.memory) {
		return nil, fmt.Errorf("create GIC: guest RAM overlaps the GIC address space")
	}
	config := C.hv_gic_config_create()
	if config == nil {
		return nil, fmt.Errorf("hv_gic_config_create returned no configuration")
	}
	defer C.release_gic_config(config)
	if err := hvError("hv_gic_config_set_distributor_base", C.hv_gic_config_set_distributor_base(config, distributorBase)); err != nil {
		return nil, err
	}
	if err := hvError("hv_gic_config_set_redistributor_base", C.hv_gic_config_set_redistributor_base(config, redistributorBase)); err != nil {
		return nil, err
	}
	if err := hvError("hv_gic_create", C.hv_gic_create(config)); err != nil {
		return nil, err
	}
	vm.gic = controller
	return vm.gic, nil
}

func (g *gic) SetSPI(interruptID uint32, asserted bool) error {
	g.vm.mu.Lock()
	defer g.vm.mu.Unlock()
	if g.vm.closed {
		return fmt.Errorf("set SPI: VM is closed")
	}
	return hvError("hv_gic_set_spi", C.hv_gic_set_spi(C.uint32_t(interruptID), C.bool(asserted)))
}

func (g *gic) RedistributorBase() uint64 { return redistributorBase }
func (g *gic) DistributorBase() uint64   { return distributorBase }
