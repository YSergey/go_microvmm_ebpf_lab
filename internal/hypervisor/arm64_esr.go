package hypervisor

const (
	esrECHVC64     = 0x16
	esrECDataAbort = 0x24 // Data Abort from a lower Exception level.

	dataAbortWnR   = 1 << 6
	dataAbortS1PTW = 1 << 7
	dataAbortSF    = 1 << 15
	dataAbortSSE   = 1 << 21
	dataAbortISV   = 1 << 24
)

// DecodeESR decodes an AArch64 guest exception reported in ESR_EL2. For a
// Data Abort, ipa is the faulting guest physical address supplied by the
// backend. The backend must establish that the address belongs to an
// emulated device before handling the result as MMIO.
func DecodeESR(esr, ipa uint64) ExitEvent {
	switch (esr >> 26) & 0x3f {
	case esrECHVC64:
		return HVCExit{Immediate: uint16(esr & 0xffff)}
	case esrECDataAbort:
		// A stage-1 table walk is not an explicit guest load or store.
		if esr&dataAbortISV == 0 || esr&dataAbortS1PTW != 0 {
			return UnknownExit{ESR: esr}
		}
		return MMIOExit{
			Address:    ipa,
			Size:       uint8(1 << ((esr >> 22) & 3)),
			Register:   uint32((esr >> 16) & 0x1f),
			Write:      esr&dataAbortWnR != 0,
			SignExtend: esr&dataAbortSSE != 0,
			Register64: esr&dataAbortSF != 0,
		}
	default:
		return UnknownExit{ESR: esr}
	}
}
