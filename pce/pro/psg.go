package pro

import "github.com/picogo-org/package/pce/raw"

// PSGInit configures the master balance, disables LFO and silences all six channels.
func PSGInit(balance uint8) {
	raw.PSG_MASTER = balance
	raw.PSG_LFO_CONTROL = 0
	var channel uint8
	for channel = range 6 {
		raw.PSG_SELECT = channel
		raw.PSG_CONTROL = 0
	}
}

// PSGLoadWave loads one 32-sample, unsigned 5-bit waveform into a channel.
// It leaves the channel muted. Balance packs left and right into two nibbles.
func PSGLoadWave(channel uint8, wave []uint8, balance uint8) {
	if channel >= 6 || len(wave) != 32 {
		return
	}
	raw.PSG_SELECT = channel
	raw.PSG_CONTROL = 0x40
	raw.PSG_CONTROL = 0
	raw.PSG_BALANCE = balance
	var sample uint8
	for sample = range 32 {
		raw.PSG_WAVE = wave[sample] & 31
	}
}

// PSGTone sets a waveform period (1–4095) and volume (0–31).
// A zero period mutes the channel.
func PSGTone(channel uint8, period uint16, volume uint8) {
	if channel >= 6 {
		return
	}
	raw.PSG_SELECT = channel
	if period == 0 {
		raw.PSG_CONTROL = 0
		return
	}
	raw.PSG_FREQ_LO = uint8(period)
	raw.PSG_FREQ_HI = uint8(period>>8) & 15
	raw.PSG_CONTROL = 0x80 | volume&31
}
