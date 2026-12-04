package serial

import (
	"slices"
	"sync"
	"testing"
)

func TestPL011ConcurrentAccess(t *testing.T) {
	u := NewPL011(func(bool) {})
	if got := u.Read(control, 4); got != 0x301 {
		t.Fatalf("initial UARTCR = %#x, want 0x301", got)
	}
	u.Write(mask, 4, rxIRQ|txIRQ)

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			u.Write(data, 4, 'x')
			u.Read(data, 4)
		}
	}()
	go func() {
		defer wg.Done()
		var output [1]byte
		for i := 0; i < 1000; i++ {
			u.Receive([]byte{'y'})
			u.DrainTX(output[:])
		}
	}()
	wg.Wait()
}

func TestPL011(t *testing.T) {
	var levels []bool
	u := NewPL011(func(level bool) { levels = append(levels, level) })
	for i, want := range []uint64{0x11, 0x10, 0x14, 0, 0x0d, 0xf0, 0x05, 0xb1} {
		if got := u.Read(0xfe0+uint64(i)*4, 4); got != want {
			t.Fatalf("ID register %d = %#x, want %#x", i, got, want)
		}
	}
	u.Write(line, 4, 0x10)
	u.Write(fifoLevels, 4, 0)
	u.Write(control, 4, 0x301)
	u.Write(mask, 4, rxIRQ)
	if n := u.Receive([]byte("ab")); n != 2 || u.Read(flags, 4) != 0x80 || u.Read(masked, 4) != rxIRQ {
		t.Fatal("RX FIFO did not reach its interrupt threshold")
	}
	if u.Read(data, 4) != 'a' || u.Read(data, 4) != 'b' || u.Read(flags, 4) != 0x90 || !slices.Equal(levels, []bool{true, false}) {
		t.Fatalf("unexpected RX FIFO state or SPI transitions %v", levels)
	}
	const message = "0123456789abcdef"
	for _, value := range message {
		u.Write(data, 4, uint64(value))
	}
	if u.Read(flags, 4) != 0x38 {
		t.Fatal("TX FIFO did not report full and busy")
	}
	u.Write(mask, 4, txIRQ)
	var out [16]byte
	if u.DrainTX(out[:]) != len(out) || string(out[:]) != message || u.Read(flags, 4) != 0x90 || u.Read(masked, 4) != txIRQ {
		t.Fatal("TX FIFO did not drain to empty and assert its interrupt")
	}
	u.Write(clearIRQ, 4, txIRQ)
	if !slices.Equal(levels, []bool{true, false, true, false}) {
		t.Fatalf("SPI transitions = %v", levels)
	}
}
