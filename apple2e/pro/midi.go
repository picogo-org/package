package pro

var midiPresent bool
var midiOffset uint16
var midiDelay uint8

// InitSound initializes a Mockingboard in slot 4 and rewinds the score player.
func InitSound() {
	midiPresent = MockingboardInit(4)
	midiOffset, midiDelay = 0, 0
}

// RestartMidi silences the current notes and rewinds for the next TickMidi.
func RestartMidi() {
	if midiPresent {
		MockingboardSilence()
	}
	midiOffset, midiDelay = 0, 0
}

// TickMidi advances a looping midi2score apple2e-mockingboard stream by one
// video frame. Call once per vertical blank with the same embedded score after InitSound.
func TickMidi(score []uint8) {
	if !midiPresent {
		return
	}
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
		for writes != 0 && midiOffset < size {
			command := score[midiOffset]
			midiOffset++
			var value uint8
			if command&0x60 == 0 {
				if midiOffset >= size {
					break
				}
				value = score[midiOffset]
				midiOffset++
			}
			writeMidiCommand(command, value)
			writes--
		}
		if writes != 0 {
			break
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
	MockingboardSilence()
	midiOffset = 0
}

//picogo:asm "midicommand.asm"
func writeMidiCommand(command, value uint8) {}
