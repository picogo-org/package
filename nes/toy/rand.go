package toy

var seed uint16 = 54321

// Rand advances the seed and returns a value in [0, n). For n == 0 it returns 0.
func Rand(n uint8) uint8 {
	seed ^= seed << 7
	// Work around SDCC 4.6.0 MOS6502 clobbering the saved seed during the
	// wide right shift in seed ^= seed >> 9. Shift the high byte instead.
	high := uint8(seed >> 8)
	seed ^= uint16(high >> 1)
	seed ^= seed << 8
	if n == 0 {
		return 0
	}
	return uint8(seed % uint16(n))
}
