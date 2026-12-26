package pro

import "github.com/picogo-org/package/snes/raw"

// APUReadPort reads one of the four CPU-side APU communication ports.
func APUReadPort(port uint8) uint8 {
	switch port {
	case 0:
		return raw.APUI00
	case 1:
		return raw.APUI01
	case 2:
		return raw.APUI02
	case 3:
		return raw.APUI03
	}
	return 0
}

// APUWritePort writes one of the four CPU-side APU communication ports.
func APUWritePort(port, value uint8) {
	switch port {
	case 0:
		raw.APUI00 = value
	case 1:
		raw.APUI01 = value
	case 2:
		raw.APUI02 = value
	case 3:
		raw.APUI03 = value
	}
}
