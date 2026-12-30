package toy

// Melody holds a tinyscore as note and duration pairs.
type Melody = []uint8

// PlayOnce plays a tinyscore once through the speaker and returns at the end of the score.
// The score contains (note, duration) pairs ending with (0, 0). Note 0 with
// a nonzero duration is a rest. Other zero-duration notes are skipped. The caller must supply a complete, terminated score.
func PlayOnce(score Melody) {
	if len(score) == 0 {
		return
	}
	var i uint16 //picogo:fast
	for {
		if int(i)+1 >= len(score) {
			return
		}
		note := score[i]
		duration := score[i+1]
		if note == 0 && duration == 0 {
			return
		} else {
			if duration != 0 {
				playTone(note, duration)
			}
			i += 2
		}
	}
}

// Play repeats the terminated tinyscore forever by calling PlayOnce in an infinite loop.
func Play(score Melody) {
	for {
		PlayOnce(score)
	}
}

//picogo:fast
var toneScratch [4]uint8

// playTone plays one note/duration pair using this package's assembly.
//
//picogo:asm "tone.asm"
func playTone(note uint8, duration uint8) {}

//picogo:tinyscore "1231 1231 3450 3450 5~6~5~4~310~~ 5~6~5~4~310~~ 1'51'0 1'51'0"
var demoscore Melody

// PlayDemo repeats the built-in Two Tigers melody.
func PlayDemo() { Play(demoscore) }
