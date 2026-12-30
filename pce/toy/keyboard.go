package toy

// InKey polls once and returns zero if no mapped key is held.
// Port 1 takes priority over port 2. Within each port, button priority is
// I, II, Up, Down, Left, then Right.
func InKey() uint8 {
	first, second := hwReadControllers()
	if first&0x10 != 0 {
		return 'z'
	}
	if first&0x20 != 0 {
		return 'c'
	}
	if first&0x01 != 0 {
		return 'w'
	}
	if first&0x04 != 0 {
		return 's'
	}
	if first&0x08 != 0 {
		return 'a'
	}
	if first&0x02 != 0 {
		return 'd'
	}
	if second&0x10 != 0 {
		return 'm'
	}
	if second&0x20 != 0 {
		return '.'
	}
	if second&0x01 != 0 {
		return 'i'
	}
	if second&0x04 != 0 {
		return 'k'
	}
	if second&0x08 != 0 {
		return 'j'
	}
	if second&0x02 != 0 {
		return 'l'
	}
	return 0
}

// Key waits for a nonzero key to be reported by two consecutive scans.
// A change during a scan can otherwise be reported as input from the second port.
func Key() uint8 {
	key := InKey()
	for {
		next := InKey()
		if key != 0 && key == next {
			return key
		}
		key = next
	}
}
