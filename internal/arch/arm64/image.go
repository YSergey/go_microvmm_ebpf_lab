package arm64

import (
	"encoding/binary"
	"fmt"
	"math"
)

// LoadImage copies a Linux arm64 Image into guest RAM and returns its entry GPA.
// ramBase is the 2 MiB-aligned physical base used by the Linux boot protocol.
func LoadImage(mem interface {
	Slice(gpa, size uint64) ([]byte, error)
}, image []byte, ramBase uint64) (uint64, error) {
	const headerSize = 64
	if len(image) < headerSize {
		return 0, fmt.Errorf("arm64 Image header is truncated: %d bytes", len(image))
	}
	if binary.LittleEndian.Uint32(image[56:60]) != 0x644d5241 {
		return 0, fmt.Errorf("invalid arm64 Image magic")
	}
	if ramBase%(2<<20) != 0 {
		return 0, fmt.Errorf("arm64 Image RAM base %#x is not 2 MiB aligned", ramBase)
	}
	offset := binary.LittleEndian.Uint64(image[8:16])
	size := binary.LittleEndian.Uint64(image[16:24])
	if size == 0 {
		offset = 0x80000 // Legacy Images leave image_size unset.
	}
	size = max(size, uint64(len(image)))
	if offset > math.MaxUint64-ramBase || size > math.MaxUint64-(ramBase+offset) {
		return 0, fmt.Errorf("arm64 Image address range overflows")
	}
	entry := ramBase + offset
	dst, err := mem.Slice(entry, size)
	if err != nil {
		return 0, fmt.Errorf("map arm64 Image at %#x: %w", entry, err)
	}
	copy(dst, image)
	return entry, nil
}
