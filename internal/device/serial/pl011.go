// Package serial provides a guest-facing ARM PL011 UART.
package serial

import "sync"

const (
	data       = 0x000
	flags      = 0x018
	line       = 0x02c
	control    = 0x030
	fifoLevels = 0x034
	mask       = 0x038
	raw        = 0x03c
	masked     = 0x040
	clearIRQ   = 0x044

	rxIRQ = 1 << 4
	txIRQ = 1 << 5
)

var primeCellID = [...]uint64{0x11, 0x10, 0x14, 0, 0x0d, 0xf0, 0x05, 0xb1}

// PL011 serializes MMIO and host FIFO operations.
type PL011 struct {
	mu      sync.Mutex
	regs    [0x4c / 4]uint64
	tx, rx  []byte
	pending uint64
	level   bool
	setSPI  func(bool)
}

// NewPL011 reports level changes through setSPI, which must not reenter the UART.
func NewPL011(setSPI func(bool)) *PL011 {
	u := &PL011{setSPI: setSPI}
	u.regs[control/4], u.regs[fifoLevels/4] = 0x301, 0x12
	return u
}

func (u *PL011) capacity() int {
	if u.regs[line/4]&0x10 != 0 {
		return 16
	}
	return 1
}

func (u *PL011) conditions() uint64 {
	thresholds := [...]int{2, 4, 8, 12, 14, 8, 8, 8}
	rxLimit, txLimit := 1, 0
	if u.capacity() == 16 {
		levels := u.regs[fifoLevels/4]
		rxLimit, txLimit = thresholds[(levels>>3)&7], thresholds[levels&7]
	}
	var bits uint64
	cr := u.regs[control/4]
	if cr&0x201 == 0x201 && len(u.rx) >= rxLimit {
		bits |= rxIRQ
	}
	if cr&0x101 == 0x101 && len(u.tx) <= txLimit {
		bits |= txIRQ
	}
	return bits
}

func (u *PL011) update(before uint64) {
	now := u.conditions()
	u.pending = (u.pending | (now &^ before)) & now
	level := u.pending&u.regs[mask/4] != 0
	if level != u.level {
		u.level = level
	if u.setSPI != nil {
			u.setSPI(level)
		}
	}
}

// Receive queues as much host input as fits and returns the accepted byte count.
func (u *PL011) Receive(input []byte) int {
	u.mu.Lock()
	defer u.mu.Unlock()

	if u.regs[control/4]&0x201 != 0x201 {
		return 0
	}
	before := u.conditions()
	n := min(len(input), max(0, u.capacity()-len(u.rx)))
	u.rx = append(u.rx, input[:n]...)
	u.update(before)
	return n
}

// DrainTX copies queued output in FIFO order and returns the number consumed.
func (u *PL011) DrainTX(output []byte) int {
	u.mu.Lock()
	defer u.mu.Unlock()

	before := u.conditions()
	n := copy(output, u.tx)
	u.tx = u.tx[n:]
	u.update(before)
	return n
}

func (u *PL011) Read(offset uint64, _ uint32) uint64 {
	u.mu.Lock()
	defer u.mu.Unlock()

	if offset >= 0xfe0 && offset <= 0xffc && offset%4 == 0 {
		return primeCellID[(offset-0xfe0)/4]
	}
	switch offset {
	case data:
		if len(u.rx) != 0 {
			before, value := u.conditions(), u.rx[0]
			u.rx = u.rx[1:]
			u.update(before)
			return uint64(value)
		}
	case flags:
		var value uint64
		if len(u.rx) == 0 { value |= 1 << 4 }
		if len(u.tx) >= u.capacity() { value |= 1 << 5 }
		if len(u.rx) >= u.capacity() { value |= 1 << 6 }
		if len(u.tx) == 0 { value |= 1 << 7 } else { value |= 1 << 3 }
		return value
	case raw:
		return u.pending
	case masked:
		return u.pending & u.regs[mask/4]
	case 0x24, 0x28, line, control, fifoLevels, mask, 0x48:
	return u.regs[offset/4]
	}
	return 0
}

func (u *PL011) Write(offset uint64, _ uint32, value uint64) {
	u.mu.Lock()
	defer u.mu.Unlock()

	before := u.conditions()
	switch offset {
	case data:
		if u.regs[control/4]&0x101 == 0x101 && len(u.tx) < u.capacity() {
			u.tx = append(u.tx, byte(value))
		}
	case clearIRQ:
		u.pending &^= value
	case 0x24, 0x28, line, control, fifoLevels, mask, 0x48:
		u.regs[offset/4] = value & 0xffff
	}
	u.update(before)
}
