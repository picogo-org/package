package pro

var midiOffset uint16
var midiDelay uint8

// InitSound initializes the NES APU and rewinds the score player.
func InitSound() {
	APUInit(0)
	midiOffset, midiDelay = 0, 0
}

// RestartMidi silences the current notes and rewinds for the next TickMidi.
func RestartMidi() {
	APUSilence()
	midiOffset, midiDelay = 0, 0
}

// TickMidi advances a looping midi2score nes-apu stream by one video frame.
// Call once per vertical blank with the same embedded score after InitSound.
func TickMidi(score []uint8) {
	if midiDelay != 0 {
		midiDelay--
		if midiDelay != 0 {
			return
		}
	}

	size := uint16(len(score))
	if midiOffset != 0 && midiOffset < size && score[midiOffset] == 0xFF {
		midiOffset = 0
	}
	for midiOffset < size && score[midiOffset] != 0xFF {
		midiOffset++
		if midiOffset >= size {
			break
		}
		writes := score[midiOffset]
		midiOffset++
		if uint16(writes)*2 > size-midiOffset {
			break
		}
		for writes != 0 {
			APUWrite(score[midiOffset], score[midiOffset+1])
			midiOffset += 2
			writes--
		}
		if midiOffset < size {
			midiDelay = score[midiOffset]
			if midiDelay != 0 {
				if midiDelay == 0xFF {
					midiDelay = 1
				}
				return
			}
		}
	}
	APUSilence()
	midiOffset = 0
}
