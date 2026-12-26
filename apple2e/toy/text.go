package toy

import "github.com/picogo-org/package/apple2e/raw"

var column uint8
var row uint8

// Text selects 40-column text mode.
func Text() {
	raw.Store80Off = 0
	raw.RAMReadMain = 0
	raw.RAMWriteMain = 0
	raw.Columns40 = 0
	raw.AltCharsetOff = 0
	raw.TextOn = 0
	raw.MixedOff = 0
	raw.Page1 = 0
	raw.LoRes = 0
	dispmode = 0
	Clear()
	SetCursor(2, 2)
}

func SetCursor(x uint8, y uint8) {
	if x > 39 {
		x = 39
	}
	if y > 23 {
		y = 23
	}
	column = x
	row = y
}

func hwAddress(x, y uint8) uint16 { return screenOffset(x, y) }

func hwWrite(offset uint16, value uint8) {
	if value > 127 {
		return
	}
	if value < 32 || value == 127 {
		value = 32
	}
	raw.TextPage1[offset] = value | 0x80
}

func textPutChar(value uint8) { hwWrite(hwAddress(column, row), value) }

//picogo:asm "clear.asm"
func clearScreen(value uint8) {}

// screenOffset is replaced by the assembler backend (screenoffset.asm);
// the Go body only runs under plain `go test` and returns 0.
// The assembly uses the named result via @{ret.offset}.
//
//picogo:asm "screenoffset.asm"
func screenOffset(x, y uint8) (offset uint16) { return 0 }
