package toy

// InKey returns a key for a held button, or zero. Controller 1 takes
// priority, then buttons are checked in A, B, Up, Down, Left, Right order.
func InKey() uint8 {
	first, second := hwReadControllers()
	if first&0x80 != 0 {
		return 'z'
	}
	if first&0x40 != 0 {
		return 'c'
	}
	if first&0x08 != 0 {
		return 'w'
	}
	if first&0x04 != 0 {
		return 's'
	}
	if first&0x02 != 0 {
		return 'a'
	}
	if first&0x01 != 0 {
		return 'd'
	}
	if second&0x80 != 0 {
		return 'm'
	}
	if second&0x40 != 0 {
		return '.'
	}
	if second&0x08 != 0 {
		return 'i'
	}
	if second&0x04 != 0 {
		return 'k'
	}
	if second&0x02 != 0 {
		return 'j'
	}
	if second&0x01 != 0 {
		return 'l'
	}
	return 0
}

// Key waits until InKey returns a nonzero key.
func Key() uint8 {
	for {
		key := InKey()
		if key != 0 {
			return key
		}
	}
}

// WaitVBlank waits for a safe display update interval.
func WaitVBlank() { hwWaitVBlank() }
