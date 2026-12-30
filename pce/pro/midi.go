package pro

var midiOffset uint16
var midiDelay uint16
var midiFirst bool

// The default waveform matches midi2score pce-psg's bowed wave.
//
//picogo:readonly
var midiWave = []uint8{
	16, 24, 29, 29, 26, 25, 25, 25, 24, 22, 21, 20, 20, 19, 17, 16,
	16, 15, 14, 12, 11, 11, 10, 9, 7, 6, 6, 6, 5, 2, 2, 7,
}

// InitSound initializes the PSG and loads the default MIDI waveform.
func InitSound() {
	PSGInit(0xBB)
	var channel uint8
	for channel = range 6 {
		PSGLoadWave(channel, midiWave, 0xFF)
	}
	midiOffset, midiDelay = 0, 0
	midiFirst = true
}

// RestartMidi silences the current notes and rewinds for the next TickMidi.
func RestartMidi() {
	silenceMidi()
	midiOffset, midiDelay = 0, 0
	midiFirst = true
}

// TickMidi advances a looping midi2score pce-psg stream by one video frame.
// Call once per vertical blank with the same embedded score after InitSound.
func TickMidi(score []uint8) {
	size := uint16(len(score))
	if size == 0 {
		return
	}
	if midiFirst {
		midiDelay = uint16(score[0])
		midiFirst = false
	}
	if midiDelay != 0 {
		midiDelay--
		if midiDelay != 0 {
			return
		}
	}
	for midiOffset < size {
		if score[midiOffset] == 0xFF || size-midiOffset < 3 {
			break
		}
		channelPeriod := score[midiOffset+1]
		period := uint16(channelPeriod&15)<<8 | uint16(score[midiOffset+2])
		PSGTone(channelPeriod>>4, period, 23)
		midiOffset += 3
		if midiOffset < size {
			midiDelay = uint16(score[midiOffset])
			if midiDelay != 0 {
				if midiDelay == 0xFF {
					midiDelay = 1
				}
				return
			}
		}
	}
	silenceMidi()
	midiOffset = 0
	midiDelay = 12 + uint16(score[0])
}

//picogo:asm "silencemidi.asm"
func silenceMidi() {}
