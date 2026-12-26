package toy

import "github.com/picogo-org/package/apple2e/raw"

// InKey returns the pending seven-bit key code, or zero if no key is pending.
func InKey() uint8 {
	key := raw.KeyboardData
	if key&0x80 == 0 {
		return 0
	}
	raw.KeyboardStrobe = 0
	return key & 0x7F
}

// Key waits until InKey returns a nonzero key code.
func Key() uint8 {
	for {
		key := InKey()
		if key != 0 {
			return key
		}
	}
}
