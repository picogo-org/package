package toy

var seed uint16 = 54321

// Rand advances the seed and returns a value in [0, n). For n == 0 it returns 0.
func Rand(n uint8) uint8 {
	seed ^= seed << 7
	seed ^= seed >> 9
	seed ^= seed << 8
	if n == 0 {
		return 0
	}
	return uint8(seed % uint16(n))
}
