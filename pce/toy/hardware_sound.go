package toy

import "github.com/picogo-org/package/pce/raw"

// PSG waveform frequency = 3579545.4545 / (32 * period).
// Index: octave in bits 4..6, sharp in bit 3, C..B in bits 0..2 (1..7).
// Zero entries are rests or pitches below the 12-bit period range.
//
//picogo:readonly
var pulsePeriods = [128]uint16{
	0, 0, 0, 0, 0, 0, 4068, 3624,
	0, 0, 0, 0, 0, 0, 3839, 3420,
	0, 3420, 3047, 2715, 2562, 2283, 2034, 1812,
	0, 3229, 2876, 2562, 2419, 2155, 1920, 1710,
	0, 1710, 1524, 1357, 1281, 1141, 1017, 906,
	0, 1614, 1438, 1281, 1209, 1077, 960, 855,
	0, 855, 762, 679, 641, 571, 508, 453,
	0, 807, 719, 641, 605, 539, 480, 428,
	0, 428, 381, 339, 320, 285, 254, 226,
	0, 404, 360, 320, 302, 269, 240, 214,
	0, 214, 190, 170, 160, 143, 127, 113,
	0, 202, 180, 160, 151, 135, 120, 107,
	0, 107, 95, 85, 80, 71, 64, 57,
	0, 101, 90, 80, 76, 67, 60, 53,
	0, 53, 48, 42, 40, 36, 32, 28,
	0, 50, 45, 40, 38, 34, 30, 27,
}

// hwInitSound masks IRQs, silences PSG channels, and starts the hardware timer.
func hwInitSound() {
	raw.IRQ_MASK = 7
	raw.TIMER_CONTROL = 0
	var channel uint8
	for channel = range 6 {
		raw.PSG_SELECT = channel
		raw.PSG_CONTROL = 0
	}
	raw.PSG_LFO_CONTROL = 0
	raw.PSG_SELECT = 0
	raw.PSG_MASTER = 0xFF
	raw.PSG_BALANCE = 0xFF
	raw.PSG_CONTROL = 0x40
	raw.PSG_CONTROL = 0
	for range 16 {
		raw.PSG_WAVE = 0
	}
	for range 16 {
		raw.PSG_WAVE = 31
	}
	raw.TIMER_COUNT = 124
	raw.IRQ_STATUS = 0
	raw.TIMER_CONTROL = 1
}

// hwStopSound silences channel 0 and stops the playback timer.
func hwStopSound() {
	raw.PSG_SELECT = 0
	raw.PSG_CONTROL = 0
	raw.TIMER_CONTROL = 0
	raw.IRQ_STATUS = 0
}

// hwPlayTone plays one (note, duration) pair; duration units are ~0.1252 s.
func hwPlayTone(note uint8, duration uint8) {
	period := pulsePeriods[note&0x7F]
	if period == 0 {
		raw.PSG_CONTROL = 0
	} else {
		raw.PSG_FREQ_LO = uint8(period)
		raw.PSG_FREQ_HI = uint8(period >> 8)
		raw.PSG_CONTROL = 0x9B
	}
	for range duration {
		for range 7 {
			for raw.TIMER_COUNT&0x7F >= 62 { //nolint:staticcheck // polls hardware timer
			}
			for raw.TIMER_COUNT&0x7F < 62 { //nolint:staticcheck // polls hardware timer
			}
		}
	}
}
