package toy

// Melody holds a tinyscore as note and duration pairs.
type Melody = []uint8

// PlayOnce plays a terminated tinyscore on the pulse channel and mutes it
// before returning. Note zero is a rest, and duration units are about 0.125 s.
func PlayOnce(score Melody) {
	if len(score) == 0 {
		return
	}
	hwInitSound()
	var i uint16 //picogo:fast
	for {
		if int(i)+1 >= len(score) {
			break
		} else {
			note := score[i]
			duration := score[i+1]
			if note == 0 && duration == 0 {
				break
			} else {
				if duration != 0 {
					hwPlayTone(note, duration)
				}
				i += 2
			}
		}
	}
	hwStopSound()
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
