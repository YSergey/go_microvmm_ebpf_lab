package virtio

import "github.com/YSergey/go_microvmm_ebpf_lab/internal/memory"

const blockFeatureRO = 1 << 5 // VIRTIO_BLK_F_RO

// MMIO exposes one modern virtio-blk queue. Callers serialize MMIO accesses.
type MMIO struct {
	ram *memory.GuestMemory
	block
	queue                          splitQueue
	deviceSel, driverSel, queueSel uint32
	features                       [2]uint32
	status, interrupt              uint32
	irq                            func(bool)
}

// SetIRQ registers a callback and reports the current interrupt level to it.
// Callers serialize registration with MMIO accesses.
func (m *MMIO) SetIRQ(irq func(bool)) {
	m.irq = irq
	if irq != nil {
		irq(m.interrupt != 0)
	}
}

func (m *MMIO) Read(offset uint64, size uint32) uint64 {
	if offset >= 0x100 && offset < 0x108 &&
		(size == 1 || size == 2 || size == 4 || size == 8) &&
		offset%uint64(size) == 0 {
		return (m.capacity >> (8 * (offset - 0x100))) & (^uint64(0) >> (64 - 8*size))
	}
	if size != 4 || offset%4 != 0 {
		return 0
	}
	if offset <= 0x0c {
		return [...]uint64{0x74726976, 2, 2, 0x554d4551}[offset/4]
	}
	switch offset {
	case 0x10:
		if m.deviceSel == 0 && m.writer == nil {
			return blockFeatureRO
		}
		if m.deviceSel == 1 {
			return 1 // VIRTIO_F_VERSION_1
		}
	case 0x34:
		if m.queueSel == 0 {
			return queueMax
		}
	case 0x44:
		if m.queueSel == 0 && m.queue.ready {
			return 1
		}
	case 0x60, 0x70:
		return [...]uint64{uint64(m.interrupt), uint64(m.status)}[(offset-0x60)/16]
	}
	return 0
}

const queueMax, featuresOK, driverOK, needsReset, failed = 128, 8, 4, 64, 128

func (m *MMIO) Write(offset uint64, size uint32, value uint64) {
	wasPending := m.interrupt != 0
	defer func() {
		if pending := m.interrupt != 0; pending != wasPending && m.irq != nil {
			m.irq(pending)
		}
	}()
	if size != 4 {
		return
	}
	v := uint32(value)
	switch offset {
	case 0x14:
		m.deviceSel = v
	case 0x20:
		if m.driverSel < 2 && m.status&featuresOK == 0 {
			if m.driverSel == 0 && m.writer == nil {
				v &^= blockFeatureRO // The backing enforces read-only mode independently.
			}
			m.features[m.driverSel] = v
		}
	case 0x24:
		m.driverSel = v
	case 0x30:
		m.queueSel = v
	case 0x50:
		if v == 0 && m.queue.ready && m.status&(driverOK|featuresOK|needsReset|failed) == driverOK|featuresOK && !m.queue.consume(m) {
			m.status |= needsReset
			m.interrupt |= 2
		}
	case 0x64:
		m.interrupt &^= v
	case 0x70:
		if v == 0 {
		*m = MMIO{ram: m.ram, block: m.block, irq: m.irq}
			return
		}
		m.status |= v & (1 | 2 | featuresOK | driverOK | failed)
		if m.features != [2]uint32{0, 1} || m.status&3 != 3 {
			m.status &^= featuresOK | driverOK
		}
	default:
		if m.queueSel == 0 && (!m.queue.ready || offset == 0x44 && v == 0) {
			m.queue.configure(offset, v)
		}
	}
}
func (q *splitQueue) configure(offset uint64, v uint32) {
	switch offset {
	case 0x38:
		if v > 0 && v <= queueMax && v&(v-1) == 0 {
			q.size = uint16(v)
		}
	case 0x44:
		q.ready = v == 1 && q.size != 0 && q.desc%16 == 0 && q.avail%2 == 0 && q.used%4 == 0
	case 0x80, 0x84, 0x90, 0x94, 0xa0, 0xa4:
		addr := [...]*uint64{&q.desc, &q.avail, &q.used}[(offset-0x80)/16]
		shift := 8 * (offset & 4)
		*addr = (*addr &^ (uint64(0xffffffff) << shift)) | uint64(v)<<shift
	}
}
