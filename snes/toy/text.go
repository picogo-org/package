package toy

var cursorX uint8
var cursorY uint8

// Text clears the screen and places the cursor at column 2, row 2.
func Text() {
	hwInit()
	graphics = false
	SetCursor(2, 2)
	hwShow()
}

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

// PutChar appends an ASCII character in text mode.
func PutChar(value uint8) {
	if graphics || value > 127 {
		return // Only ASCII 0..127 is displayed. There is no line wrapping; a new line must be set with SetCursor.
	}
	textPutChar(value)
}

func SetCursor(x uint8, y uint8) {
	if x > 31 {
		x = 31
	}
	if y > 27 {
		y = 27
	}
	cursorX = x
	cursorY = y
	// The 32 by 24 GR area is centered within the text map.
	// Keep the y + 2 offset in plot.asm, line.asm, and sprite.asm in sync.
	hwAddress(0x0400 + (uint16(y) << 5) + uint16(x))
}

func textPutChar(value uint8) {
	if value > 127 {
		return // Static ASCII only: values above 127 are ignored, control bytes <32 are written as raw tiles, and there is no wrapping.
	}
	if cursorX > 31 || cursorY > 27 {
		return
	}
	hwAddress(0x0400 + (uint16(cursorY) << 5) + uint16(cursorX))
	hwWrite(value)
	if cursorX < 31 {
		cursorX++
	}
}
