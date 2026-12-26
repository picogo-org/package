package pro

import "github.com/picogo-org/package/nes/raw"

// APUInit silences the APU, disables frame and DMC interrupts and pulse
// sweeps, then enables channels selected by bits 0–4 of channelMask.
func APUInit(channelMask uint8) {
	raw.APU_FRAME = 0x40
	raw.APU_STATUS = 0
	raw.DMC_FREQ = 0
	raw.SQ1_SWEEP = 0
	raw.SQ2_SWEEP = 0
	raw.SQ1_VOL = 0xB0
	raw.SQ2_VOL = 0xB0
	APUWrite(0x15, channelMask&0x1F)
}

// APUSilence disables all five APU channels.
func APUSilence() { raw.APU_STATUS = 0 }

// APUWrite writes an APU register by its offset from $4000. Offsets
// outside $00–$13, $15 and $17 are ignored.
//
//picogo:asm "apuwrite.asm"
func APUWrite(register, value uint8) {}
