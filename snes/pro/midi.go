package pro

//picogo:hetasm "spc700 spc.asm"
var spcDriver []uint8 //picogo:readonly

var midiStarted bool
var midiRestartToken uint8

// InitSound prepares the score player. Call at startup while the SPC700 is
// still in its IPL. The uploaded player configures the DSP.
func InitSound() {
	midiStarted = false
	midiRestartToken = 0
}

// PlayMidi uploads the driver and midi2score snes-spc data once. The SPC700 then
// plays and loops it independently. Subsequent calls are safe and return at once.
func PlayMidi(score []uint8) {
	if midiStarted {
		return
	}
	midiStarted = true
	SPCUpload(spcDriver, score, 0x0200)
}

// RestartMidi requests a rewind of the uploaded player. Playback resumes from
// the start on the SPC700 without uploading the image again.
func RestartMidi() {
	if midiStarted && waitAPUPort(3, 0x5A) {
		midiRestartToken++
		APUWritePort(0, midiRestartToken)
	}
}
