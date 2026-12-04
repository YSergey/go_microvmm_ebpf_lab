package vmm

const (
	psciVersion     = 0x84000000
	psciSystemOff   = 0x84000008
	psciSystemReset = 0x84000009
	psciFeatures    = 0x8400000a
	psciUnsupported = ^uint64(0)
)

type psciAction uint8

const (
	psciContinue psciAction = iota
	psciPowerOff
	psciReset
)

// handlePSCI dispatches the 32-bit SMCCC function ID passed in W0.
func handlePSCI(function, argument uint64) (uint64, psciAction) {
	switch uint32(function) {
	case psciVersion:
		return 0x00010000, psciContinue
	case psciSystemOff:
		return 0, psciPowerOff
	case psciSystemReset:
		return 0, psciReset
	case psciFeatures:
		switch uint32(argument) {
		case psciVersion, psciSystemOff, psciSystemReset, psciFeatures:
			return 0, psciContinue
		}
	}
	return psciUnsupported, psciContinue
}
