package virtio

import (
	"errors"
	"github.com/YSergey/go_microvmm_ebpf_lab/internal/memory"
	"io"
	"math"
)

type block struct {
	reader   io.ReaderAt
	writer   io.WriterAt
	capacity uint64
}

// NewBlock creates a block transport with capacity measured in 512-byte sectors.
// A nil writer makes the device read-only.
func NewBlock(ram *memory.GuestMemory, reader io.ReaderAt, writer io.WriterAt, sectors uint64) (*MMIO, error) {
	if ram == nil || reader == nil || sectors == 0 || sectors > math.MaxInt64/512 {
		return nil, errors.New("invalid virtio block memory, backing, or capacity")
	}
	return &MMIO{ram: ram, block: block{reader, writer, sectors}}, nil
}
func (b block) request(chain []descriptor) (uint32, bool) {
	if len(chain) < 2 {
		return 0, false
	}
	header, status := chain[0], chain[len(chain)-1]
	if header.write || len(header.data) < 16 || !status.write || len(status.data) == 0 {
		return 0, false
	}
	code, written := b.transfer(header.data, chain[1:len(chain)-1])
	status.data[0] = code
	return written + 1, true
}
func (b block) transfer(header []byte, buffers []descriptor) (byte, uint32) {
	kind, sector := le.Uint32(header), le.Uint64(header[8:])
	if kind > 1 {
		return 2, 0 // UNSUPP
	}
	if kind == 1 && b.writer == nil {
		return 1, 0 // IOERR
	}
	var total uint64
	for _, d := range buffers {
		if d.write != (kind == 0) {
			return 1, 0
		}
		total += uint64(len(d.data))
	}
	if sector >= b.capacity || total > (b.capacity-sector)*512 || total >= math.MaxUint32 || total%512 != 0 {
		return 1, 0
	}
	offset := int64(sector * 512)
	var written uint32
	for _, d := range buffers {
		if kind == 0 {
			n, err := b.reader.ReadAt(d.data, offset)
			written += uint32(n)
			if n != len(d.data) || (err != nil && err != io.EOF) {
				return 1, written
			}
		} else if n, err := b.writer.WriteAt(d.data, offset); n != len(d.data) || err != nil {
			return 1, written
		}
		offset += int64(len(d.data))
	}
	return 0, written
}
