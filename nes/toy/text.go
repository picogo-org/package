package toy

var textColumn uint8

const (
	paletteAddrHi      = 0x3F
	paletteAddrLo      = 0x00
	nametableRowShift  = 3
	nametableRowStride = 32
)

// Text clears the screen and places the cursor at column 2, row 2.
func Text() {
	hwInit()
	hwAddress(paletteAddrHi, paletteAddrLo)
	hwWrite(0x0F)
	hwWrite(0x30)
	hwWrite(0x30)
	hwWrite(0x30)
	for range 28 {
		hwWrite(0x0F)
	}
	textClearScreen()
	graphics = false
	SetCursor(2, 2)
}

func Show() { hwShow() }

// PutStr appends the bytes of an ASCII string.
func PutStr(value []uint8) {
	for i := 0; i < len(value); i++ {
		PutChar(value[i])
	}
}

// PutUint8 appends a decimal number without leading zeros.
func PutUint8(value uint8) {
	if value >= 100 {
		hundreds := uint8('0')
		for value >= 100 {
			value -= 100
			hundreds++
		}
		PutChar(hundreds)
	} else if value < 10 { // 10..99 fall through to the tens loop below.
		PutChar('0' + value)
		return
	}

	tens := uint8('0')
	for value >= 10 {
		value -= 10
		tens++
	}
	PutChar(tens)
	PutChar('0' + value)
}

// PutChar appends an ASCII character. Call before Show.
// Rows 24..29 are valid text rows but lie outside the 32x24 Gr viewport.
func PutChar(value uint8) {
	if graphics || value > 127 {
		return // Only ASCII 0..127 is displayed. There is no line wrapping; a new line must be set with SetCursor.
	}
	textPutChar(value)
	if textColumn < 31 {
		textColumn++
	}
}

func SetCursor(x uint8, y uint8) {
	if x > 31 {
		x = 31
	}
	if y > 29 {
		y = 29
	}
	textColumn = x
	hwAddress(0x20+(y>>3), (y<<5)+x)
}

func textPutChar(value uint8) { hwWrite(value) }

//picogo:asm "clear.asm"
func textClearScreen() {}
