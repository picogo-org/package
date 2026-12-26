package toy

import "github.com/picogo-org/package/pce/raw"

// hwHideBackground disables background rendering while the tile map is cleared.
func hwHideBackground() { hwRegister(5, 0, 0) }

// hwInitGraphics loads the native solid tiles and the shared GR palette.
func hwInitGraphics() {
	hwInit()
	raw.VCE_COLOR_LO = 0
	raw.VCE_COLOR_HI = 0
	// Map all 16 solid tile pens to black, red, green and white.
	hwWriteColor(0x000)
	hwWriteColor(0x023)
	hwWriteColor(0x046)
	hwWriteColor(0x06F)
	hwWriteColor(0x0C0)
	hwWriteColor(0x0DB)
	hwWriteColor(0x147)
	hwWriteColor(0x167)
	hwWriteColor(0x098)
	hwWriteColor(0x0B8)
	hwWriteColor(0x0DB)
	hwWriteColor(0x13F)
	hwWriteColor(0x190)
	hwWriteColor(0x1B0)
	hwWriteColor(0x1D4)
	hwWriteColor(0x1FF)
}

func hwWriteColor(value uint16) {
	raw.VCE_DATA_LO = uint8(value)
	raw.VCE_DATA_HI = uint8(value >> 8)
}
