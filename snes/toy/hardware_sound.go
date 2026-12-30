package toy

import "github.com/picogo-org/package/snes/raw"

//picogo:hetasm "spc700 tone.asm"
var spcDriver []uint8 //picogo:readonly

var spcCommand uint8

// Start's Go call records the dependency used by boot.asm, so lowering retains
// the loader and its read-only image even when main only uses text functions.
//
//
//picogo:asm "boot.asm"
func Start() { hwInitSPC700() }

// hwInitSPC700 uploads the complete driver to ARAM $0200 using the IPL protocol.
// Boot calls this once, with native 16-bit registers, D=DBR=0, and NMI disabled.
// All APU accesses are bytes: word stores can disturb adjacent APU ports.
func hwInitSPC700() {
	raw.NMITIMEN = 0
	for raw.APUI00 != 0xAA { //nolint:staticcheck // hardware register polled until IPL ready
	}
	for raw.APUI01 != 0xBB { //nolint:staticcheck // hardware register polled until IPL ready
	}
	raw.APUI02 = 0
	raw.APUI03 = 2
	raw.APUI01 = 1
	raw.APUI00 = 0xCC
	for raw.APUI00 != 0xCC { //nolint:staticcheck // hardware register polled for echo
	}
	for i := range spcDriver {
		raw.APUI01 = spcDriver[i]
		raw.APUI00 = uint8(i)
		for raw.APUI00 != uint8(i) {
		}
	}
	// Skip the IPL's next expected byte token to end the block and execute it.
	token := uint8(len(spcDriver)) + 2
	if token == 0 {
		token = 1
	}
	raw.APUI02 = 0
	raw.APUI03 = 2
	raw.APUI01 = 0
	raw.APUI00 = token
	// Driver readiness is separate from IPL's transient token echo.
	for raw.APUI03 != 0x5A { //nolint:staticcheck // hardware register polled until driver ready
	}
	spcCommand = 0
}

// hwPlayTone sends one packed tinyscore note and waits for its completion ACK.
// Port 0 is a changing request token, port 1 is the note, and port 2 is the duration.
func hwPlayTone(note uint8, duration uint8) {
	raw.APUI01 = note
	raw.APUI02 = duration
	spcCommand += 1
	if spcCommand == 0 {
		spcCommand = 1
	}
	raw.APUI00 = spcCommand
	for raw.APUI00 != spcCommand { //nolint:staticcheck // hardware register polled for ACK
	}
}
