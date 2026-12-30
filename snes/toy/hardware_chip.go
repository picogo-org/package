// Hardware implementation: implements static SNES BG1 text in Mode 1.
// VRAM and CGRAM are accessed through ports while forced blank is enabled.
package toy

import "github.com/picogo-org/package/snes/raw"

var font = []byte{} //picogo:embed "press_start_2p.chr"

func hwAddress(word uint16) {
	raw.VMADDL = uint8(word)
	raw.VMADDH = uint8(word >> 8)
}

// hwLoadGlyph copies monochrome plane 0 into a 4bpp tile; other planes are zero.
//
//picogo:asm "loadglyph.asm"
func hwLoadGlyph(tile uint16) {}

func hwWrite(value uint8) {
	// Input polling and cursor calculation may outlast the caller's vertical blank.
	// Wait at the actual VRAM write so text also works after Show enables video.
	hwWaitVBlank()
	raw.VMDATAL = value
	raw.VMDATAH = 0
}

func hwInit() {
	raw.NMITIMEN = 0
	raw.MDMAEN = 0
	raw.HDMAEN = 0
	raw.INIDISP = 0x80
	raw.CGADD = 0
	raw.CGDATA = 0
	raw.CGDATA = 0
	raw.CGDATA = 0xFF
	raw.CGDATA = 0x7F
	raw.VMAIN = 0x80
	var tile uint16
	for tile = range 128 {
		hwLoadGlyph(tile)
	}
	hwClearScreen()
	hwSetupBackground(1, 0)
}

// hwClearScreen fills the BG1 map with tile zero while the display is blanked.
//
//picogo:asm "clear.asm"
func hwClearScreen() {}

func hwSetupBackground(mode, verticalScroll uint8) {
	raw.BGMODE = mode
	raw.MOSAIC = 0
	raw.BG1SC = 4
	raw.BG12NBA = 1
	raw.BG1HOFS = 0
	raw.BG1HOFS = 0
	raw.BG1VOFS = verticalScroll
	raw.BG1VOFS = verticalScroll
	raw.TM = 1
	raw.TS = 0
	raw.TMW = 0
	raw.TSW = 0
	raw.CGWSEL = 0
	raw.CGADSUB = 0
	raw.SETINI = 0
}

func hwShow() { raw.INIDISP = 0x0F }
