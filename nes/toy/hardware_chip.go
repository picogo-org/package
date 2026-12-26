// Hardware implementation: implements NES PPU operations. hwWrite VRAM during vertical blank or with rendering off.
package toy

// Text glyphs come from demo/nes/press_start_2p.chr (Press Start 2P font, license: png2chr/OFL.txt); this package only writes tile numbers, the font asset is linked by the demo.

import "github.com/picogo-org/package/nes/raw"

func hwWaitVBlank() {
	for {
		if raw.PPUSTATUS&0x80 != 0 {
			return
		}
	}
}

// hwInit disables rendering and interrupts, then waits for PPU startup.
func hwInit() {
	raw.PPUCTRL = 0
	raw.PPUMASK = 0
	raw.APU_FRAME = 0x40
	raw.APU_STATUS = 0
	raw.DMC_FREQ = 0
	hwWaitVBlank()
	hwWaitVBlank()
}

// hwAddress resets the shared scroll/address latch before selecting VRAM.
func hwAddress(hi uint8, lo uint8) {
	// Read PPUSTATUS to reset the address latch.
	_ = raw.PPUSTATUS
	raw.PPUADDR = hi
	raw.PPUADDR = lo
}

func hwWrite(value uint8) {
	if value > 127 {
		return
	}
	raw.PPUDATA = value
}

func hwShow() { hwShowBackground(0) }

func hwShowGraphics() { hwShowBackground(0x10) }

func hwHideBackground() { raw.PPUMASK = 0 }

func hwShowBackground(control uint8) {
	// Read PPUSTATUS to reset the address latch.
	_ = raw.PPUSTATUS
	raw.PPUSCROLL = 0
	raw.PPUSCROLL = 0
	raw.PPUCTRL = control
	raw.PPUMASK = 0x0A
}
