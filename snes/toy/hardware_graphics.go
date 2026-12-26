package toy

import "github.com/picogo-org/package/snes/raw"

func hwHideBackground() { raw.INIDISP = 0x80 }

//picogo:readonly
var palette = []uint16{0x0000, 0x3C32, 0x68C3, 0x7CD7,
	0x05C0, 0x3DEF, 0x72A0, 0x7EB3,
	0x012C, 0x0D5F, 0x3DEF, 0x761F,
	0x0328, 0x0B3B, 0x43CB, 0x7FFF}

// hwInitGraphics uses the text tile layout: 4bpp tiles $F0..$FF are solid pens 0..15.
func hwInitGraphics() {
	hwInit()
	// Each 4bpp tile has eight words for planes 0/1, then eight for planes 2/3.
	hwAddress(0x1000 + 0xF0*16)
	var index uint16
	for index = range 16 {
		var plane0, plane1, plane2, plane3 uint8
		if index&1 != 0 {
			plane0 = 0xFF
		}
		if index&2 != 0 {
			plane1 = 0xFF
		}
		if index&4 != 0 {
			plane2 = 0xFF
		}
		if index&8 != 0 {
			plane3 = 0xFF
		}
		for range 8 {
			raw.VMDATAL = plane0
			raw.VMDATAH = plane1
		}
		for range 8 {
			raw.VMDATAL = plane2
			raw.VMDATAH = plane3
		}
	}

	// Match Genesis's 16-color GR ramp, expressed as SNES BGR555.
	raw.CGADD = 0
	for index = range 16 {
		color := palette[index] //(index&1)<<14 | (index&2)<<8 | (index&12)<<1
		raw.CGDATA = uint8(color)
		raw.CGDATA = uint8(color >> 8)
	}
	// Mode 1 keeps BG1 at 4bpp; -1 scroll aligns tile row zero to the screen.
	hwSetupBackground(1, 0xFF)
}

// hwWaitVBlank waits for the start of the next vertical blank.
func hwWaitVBlank() {
	for hwHvbjoy()&0x80 != 0 {
	}
	for hwHvbjoy()&0x80 == 0 {
	}
}

func hwHvbjoy() uint8 { return raw.HVBJOY }
