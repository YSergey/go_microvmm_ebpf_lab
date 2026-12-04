package arm64

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"testing"
)

type imageTestRAM []byte

const imageTestRAMBase = 0x40000000

func (ram imageTestRAM) Slice(gpa, size uint64) ([]byte, error) {
	if gpa < imageTestRAMBase {
		return nil, fmt.Errorf("address is below RAM")
	}
	offset := gpa - imageTestRAMBase
	if offset > uint64(len(ram)) || size > uint64(len(ram))-offset {
		return nil, fmt.Errorf("range exceeds RAM")
	}
	return ram[offset : offset+size], nil
}

func TestLoadImage(t *testing.T) {
	const ramBase = imageTestRAMBase
	ram := make(imageTestRAM, 4096)
	image := make([]byte, 65)
	binary.LittleEndian.PutUint64(image[8:], 0x200)
	binary.LittleEndian.PutUint64(image[16:], 0x100)
	copy(image[56:], "ARM\x64")
	image[64] = 0x5a
	entry, err := LoadImage(ram, image, ramBase)
	const wantEntry = ramBase + 0x200
	if err != nil || entry != wantEntry {
		t.Fatalf("entry = %#x, err = %v, want %#x", entry, err, wantEntry)
	}
	loaded, err := ram.Slice(wantEntry, uint64(len(image)))
	if err != nil || !bytes.Equal(loaded, image) {
		t.Fatalf("loaded bytes at %#x = %x, err = %v", wantEntry, loaded, err)
	}
	for name, invalid := range map[string][]byte{
		"truncated": image[:63], "magic": make([]byte, 64), "outside RAM": image,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := LoadImage(ram[:0x280], invalid, ramBase); err == nil {
				t.Fatal("accepted invalid Image")
			}
		})
	}
}
