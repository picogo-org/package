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
	} else if value < 10 { // 10..99 fall through to the tens loop below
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
func PutChar(value uint8) {
	if graphics || value > 127 {
		return // only ASCII 0..127 is displayed; no line wrap, and newline must be done via SetCursor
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
	// Text map base; GR 32x24 area is centered inside it, so the
	// y+2 centering offset lives in plot.asm/line.asm — keep in sync.
	hwAddress(0x0400 + (uint16(y) << 5) + uint16(x))
}

func textPutChar(value uint8) {
	if value > 127 {
		return // static ASCII only; values above 127 are ignored, control bytes <32 write as raw tiles, no wrap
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
