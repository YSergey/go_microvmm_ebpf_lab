package hypervisor

import "testing"

func TestDecodeESRDataAbort(t *testing.T) {
	const ipa = 0x1234567890
	tests := []struct {
		name string
		esr  uint64
		want MMIOExit
	}{
		{
			name: "byte read",
			esr:  0x93010004,
			want: MMIOExit{Address: ipa, Size: 1, Register: 1},
		},
		{
			name: "signed halfword read",
			esr:  0x93630004,
			want: MMIOExit{Address: ipa, Size: 2, Register: 3, SignExtend: true},
		},
		{
			name: "word write",
			esr:  0x93850044,
			want: MMIOExit{Address: ipa, Size: 4, Register: 5, Write: true},
		},
		{
			name: "doubleword write from zero register",
			esr:  0x93df8044,
			want: MMIOExit{Address: ipa, Size: 8, Register: 31, Write: true, Register64: true},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DecodeESR(tt.esr, ipa); got != tt.want {
				t.Fatalf("DecodeESR(%#x, %#x) = %#v, want %#v", tt.esr, ipa, got, tt.want)
			}
		})
	}
}

func TestDecodeESRHVC(t *testing.T) {
	const esr = 0x5a00abcd
	want := HVCExit{Immediate: 0xabcd}
	if got := DecodeESR(esr, 0); got != want {
		t.Fatalf("DecodeESR(%#x, 0) = %#v, want %#v", esr, got, want)
	}
}

func TestDecodeESRUnknown(t *testing.T) {
	tests := []struct {
		name string
		esr  uint64
	}{
		{name: "invalid instruction syndrome", esr: 0x92850044},
		{name: "stage-1 table walk", esr: 0x938500c4},
		{name: "same-level data abort", esr: 0x97850044},
		{name: "unrecognized exception class", esr: 0xfc000001},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := UnknownExit{ESR: tt.esr}
			if got := DecodeESR(tt.esr, 0); got != want {
				t.Fatalf("DecodeESR(%#x, 0) = %#v, want %#v", tt.esr, got, want)
			}
		})
	}
}
