package toy

var seed uint16 = 54321

// Rand advances the seed and returns a value in [0, n). For n == 0 it returns 0.
func Rand(n uint8) uint8 {
	seed ^= seed << 7
	// Work around SDCC 4.6.0 MOS65C02 clobbering the saved seed during
	// the wide right shift in seed ^= seed >> 9. Shift the high byte instead.
	// The native HuC6280 target in SDCC 4.6.7 #17462 also fails the minimal case.
	high := uint8(seed >> 8)
	seed ^= uint16(high >> 1)
	seed ^= seed << 8
	if n == 0 {
		return 0
	}
	// SDCC 4.6.0 passes the modulo divisor using absolute bank-zero stores,
	// but its runtime reads it from direct page. On HuC6280 those addresses differ.
	// SDCC 4.6.7 #17462 with -mhuc6280 still has this mismatch.
	divisor := uint16(n)
	var remainder uint16
	for mask := uint16(0x8000); mask != 0; mask >>= 1 {
		remainder <<= 1
		if seed&mask != 0 {
			remainder++
		}
		if remainder >= divisor {
			remainder -= divisor
		}
	}
	return uint8(remainder)
}
