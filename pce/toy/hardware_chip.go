// These helpers provide PC Engine background tiles using the VDC and VCE ports.
package toy

import "github.com/picogo-org/package/pce/raw"

// Native PCE 4bpp tiles: interleaved planes 0/1, then planes 2/3 (32 bytes).
// ASCII glyphs use pen 1; tiles $F0..$FF are solid pens 0..15.
// Generate with png2chr --format pce --solid-tiles. The Press Start 2P font
// license is in pce/OFL.txt.
// NOTE: host builds see an empty slice (length 0); contents exist only after the picogo embed lowering on hardware.
var font = []byte{} //picogo:embed "press_start_2p.chr"

func hwRegister(index uint8, low uint8, high uint8) {
	raw.VDC_SELECT = index
	raw.VDC_DATA_LO = low
	raw.VDC_DATA_HI = high
}

// hwAddress selects the VRAM word address for subsequent hwWrite calls.
func hwAddress(word uint16) {
	hwRegister(0, uint8(word), uint8(word>>8))
	raw.VDC_SELECT = 2
}

// hwLoadGlyph copies a native 4bpp tile, preserving all four bitplanes.
func hwLoadGlyph(tile uint16) {
	hwAddress(0x1000 + (tile << 4))
	offset := tile << 5
	for range 16 {
		raw.VDC_DATA_LO = font[offset]
		offset++
		raw.VDC_DATA_HI = font[offset]
		offset++
	}
}

// hwWrite appends a logical tile in palette 0, starting at tile index $0100.
func hwWrite(value uint8) {
	raw.VDC_DATA_LO = value
	raw.VDC_DATA_HI = 1
}

func hwInit() {
	hwHideBackground()
	raw.VCE_CTRL = 0
	raw.VCE_COLOR_LO = 0
	raw.VCE_COLOR_HI = 0
	raw.VCE_DATA_LO = 0
	raw.VCE_DATA_HI = 0
	raw.VCE_DATA_LO = 0xFF
	raw.VCE_DATA_HI = 1
	for range 14 {
		raw.VCE_DATA_LO = 0
		raw.VCE_DATA_HI = 0
	}
	// 32x32 BAT, 256x224 display timing, no scrolling or VDC interrupts.
	hwRegister(9, 0, 0)
	hwRegister(0x0A, 2, 2)
	hwRegister(0x0B, 0x1F, 3)
	hwRegister(0x0C, 2, 0x0F)
	hwRegister(0x0D, 0xDF, 0)
	hwRegister(0x0E, 3, 0)
	hwRegister(7, 0, 0)
	hwRegister(8, 0, 0)
	// Stream all 256 native tiles without repeated per-row multiplication.
	hwAddress(0x1000)
	var offset uint16
	// Host builds see an empty font slice; skip the copy until hardware embed populates it.
	if len(font) >= 8192 {
		for offset = 0; offset < 8192; offset += 2 {
			raw.VDC_DATA_LO = font[offset]
			raw.VDC_DATA_HI = font[offset+1]
		}
	}
	hwClearScreen()
}

// hwClearScreen fills the BAT with blank tile zero.
//
//picogo:asm "clear.asm"
func hwClearScreen() {}

func hwShow() { hwRegister(5, 0x80, 0) }
