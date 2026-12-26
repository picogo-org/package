package toy

// Sound driver for pulse channel 1. Text glyphs note in hardware_chip.go (Press Start
// 2P font, license: png2chr/OFL.txt) also apply here:
// this package only writes timer values; the font/CHR asset is linked by the
// demo via the packer --chr flag.

import "github.com/picogo-org/package/nes/raw"

// NTSC pulse timer = round(1789772.727 / (16 * frequency)) - 1.
// Index: octave in bits 4..6, sharp in bit 3, C..B in bits 0..2 (1..7).
// Zero entries are rests or pitches outside the pulse channel's timer range.
var pulsePeriods = [128]uint16{ //picogo:readonly
	0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 2033, 1811,
	0, 0, 0, 0, 0, 0, 1919, 1709,
	0, 1709, 1523, 1356, 1280, 1140, 1016, 905,
	0, 1613, 1437, 1280, 1208, 1076, 959, 854,
	0, 854, 761, 678, 640, 570, 507, 452,
	0, 806, 718, 640, 604, 538, 479, 427,
	0, 427, 380, 338, 319, 284, 253, 225,
	0, 403, 359, 319, 301, 268, 239, 213,
	0, 213, 189, 169, 159, 142, 126, 112,
	0, 201, 179, 159, 150, 134, 119, 106,
	0, 106, 94, 84, 79, 70, 63, 56,
	0, 100, 89, 79, 75, 66, 59, 52,
	0, 52, 47, 41, 39, 35, 31, 27,
	0, 49, 44, 39, 37, 33, 29, 26,
}

// hwInitSound enables only pulse 1 with sweep disabled and silent volume.
func hwInitSound() {
	raw.APU_FRAME = 0x40
	raw.SQ1_VOL = 0xB0
	raw.SQ1_SWEEP = 0x08
	raw.APU_STATUS = 1
}

func hwStopSound() {
	raw.SQ1_VOL = 0xB0
	raw.APU_STATUS = 0
}

var halfFrame uint8

// hwPlayTone plays one (note, duration) pair; duration alternates 7/8 frames.
func hwPlayTone(note uint8, duration uint8) {
	period := pulsePeriods[note&0x7F]
	if period == 0 {
		raw.SQ1_VOL = 0xB0
	} else {
		raw.SQ1_LO = uint8(period)
		raw.SQ1_HI = uint8(period >> 8)
		raw.SQ1_VOL = 0xB8
	}
	for range duration {
		frames := uint8(7) + halfFrame
		halfFrame = halfFrame ^ 1
		for range frames {
			hwWaitVBlank()
		}
	}
}
