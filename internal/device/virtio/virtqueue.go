package virtio

import "encoding/binary"

var le = binary.LittleEndian

type descriptor struct {
	data  []byte
	write bool
}
type splitQueue struct {
	desc, avail, used uint64
	size, next        uint16
	ready             bool
}

func (q *splitQueue) consume(m *MMIO) bool {
	n := uint64(q.size)
	table, e1 := m.ram.Slice(q.desc, 16*n)
	avail, e2 := m.ram.Slice(q.avail, 4+2*n)
	used, e3 := m.ram.Slice(q.used, 4+8*n)
	if e1 != nil || e2 != nil || e3 != nil {
		return false
	}
	count := le.Uint16(avail[2:]) - q.next
	if count > q.size {
		return false
	}
	for range count {
		head := le.Uint16(avail[4+2*(q.next%q.size):])
		length, ok := m.request(q.chain(m, table, head))
		if !ok {
			return false
		}
		entry := used[4+8*(q.next%q.size):]
		le.PutUint32(entry, uint32(head))
		le.PutUint32(entry[4:], length)
		q.next++
		le.PutUint16(used[2:], q.next)
		if le.Uint16(avail)&1 == 0 {
			m.interrupt |= 1
		}
	}
	return true
}
func (q *splitQueue) chain(m *MMIO, table []byte, index uint16) []descriptor {
	var chain []descriptor
	for steps := uint16(0); steps < q.size && index < q.size; steps++ {
		entry := table[16*index:]
		flags := le.Uint16(entry[12:])
		data, err := m.ram.Slice(le.Uint64(entry), uint64(le.Uint32(entry[8:])))
		if err != nil || flags&^uint16(3) != 0 {
			break
		}
		chain = append(chain, descriptor{data, flags&2 != 0})
		if flags&1 == 0 {
			return chain
		}
		index = le.Uint16(entry[14:])
	}
	return nil
}
