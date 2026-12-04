//go:build cgo

package vmm

import (
	"bytes"
	"encoding/binary"
	"testing"
	"time"
)

func TestPL011PSCIPowerOff(t *testing.T) {
	const headerSize = 64
	payload := [...]uint32{0xd2a12001, 0x52800ac2, 0xb9000022,
		0x52800100, 0x72b08000, 0xd4000002, 0x14000000}
	image := make([]byte, headerSize+4*len(payload))
	binary.LittleEndian.PutUint32(image[0:4], 0x14000010) // B to byte 64.
	binary.LittleEndian.PutUint64(image[8:16], 0x80000) // text_offset
	binary.LittleEndian.PutUint64(image[16:24], uint64(len(image)))
	binary.LittleEndian.PutUint32(image[56:60], 0x644d5241) // ARM64 Image magic
	// Load the UART address, write 'V', then issue PSCI SYSTEM_OFF.
	for i, instruction := range payload {
		binary.LittleEndian.PutUint32(image[headerSize+i*4:], instruction)
	}
	// A stuck native vCPU must fail the test process, as with go test -timeout.
	watchdog := time.AfterFunc(5*time.Second, func() {
		panic("timed out waiting for PL011 output and PSCI power off")
	})
	defer watchdog.Stop()
	var output bytes.Buffer
	if err := Run(image, "", &output); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != "V" {
		t.Fatalf("PL011 output = %q, want V", got)
	}
}
