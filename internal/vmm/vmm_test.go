package vmm

import "testing"

func TestPSCI(t *testing.T) {
	tests := []struct {
		name     string
		function uint64
		argument uint64
		result   uint64
		action   psciAction
	}{
		{"version", psciVersion, 0, 0x10000, psciContinue},
		{"supported feature", psciFeatures, psciSystemOff, 0, psciContinue},
		{"unsupported feature", psciFeatures, 0x84000003, psciUnsupported, psciContinue},
		{"unsupported function", 0x84000003, 0, psciUnsupported, psciContinue},
		{"power off", psciSystemOff, 0, 0, psciPowerOff},
		{"reset", psciSystemReset, 0, 0, psciReset},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result, action := handlePSCI(test.function, test.argument)
			if result != test.result || action != test.action {
				t.Fatalf("handlePSCI returned (%#x, %d), want (%#x, %d)", result, action, test.result, test.action)
			}
		})
	}
}
