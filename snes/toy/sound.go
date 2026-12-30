package toy

// Melody holds a tinyscore as note and duration pairs.
type Melody = []uint8

// PlayOnce plays a terminated tinyscore once using one SPC700 voice.
// Playback blocks until each note or rest finishes. The (0, 0) pair ends playback.
// Note 0 with a nonzero duration is a rest. Other zero-duration notes are skipped. Each duration unit is about 0.125 s.
// The caller must supply a complete score. The driver is loaded before main.
func PlayOnce(score Melody) {
	if len(score) == 0 {
		return
	}
	var i uint16 //picogo:fast
	for {
		if int(i)+1 >= len(score) {
			return
		} else {
			note := score[i]
			duration := score[i+1]
			if note == 0 && duration == 0 {
				return
			} else {
				if duration != 0 {
					hwPlayTone(note, duration)
				}
				i += 2
			}
		}
	}
}

// Play repeats the terminated tinyscore forever by calling PlayOnce in an infinite loop.
func Play(score Melody) {
	for {
		PlayOnce(score)
	}
}

//picogo:tinyscore "1231 1231 3450 3450 5~6~5~4~310~~ 5~6~5~4~310~~ 1'51'0 1'51'0"
var demoscore Melody //picogo:readonly

// PlayDemo repeats the built-in Two Tigers melody.
func PlayDemo() { Play(demoscore) }
