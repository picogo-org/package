package pro

var mockingboardPage uint8

// MockingboardInit probes the two VIA data-direction registers on the selected
// external slot and initializes both AY chips. Callers must select a slot
// assigned to a Mockingboard. This probe does not identify expansion cards.
//
//picogo:asm "mockingboard.asm"
func MockingboardInit(slot uint8) (found bool) { return }

// MockingboardWrite writes an AY register after successful initialization.
// Chip 0 is left and chip 1 is right.
//
//picogo:asm "mockingboardwrite.asm"
func MockingboardWrite(chip, register, value uint8) {}

// MockingboardSilence sets all three channel volumes on each AY to zero.
func MockingboardSilence() {
	var chip, register uint8
	for chip = 0; chip < 2; chip++ {
		for register = 8; register < 11; register++ {
			MockingboardWrite(chip, register, 0)
		}
	}
}
