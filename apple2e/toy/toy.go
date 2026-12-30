// Package toy provides self-contained beginner APIs for Apple IIe.
// It uses raw directly; chip and pro are independent entry packages.
// API map: graphics.go, keyboard.go, rand.go, sound.go, text.go, toy.go (Put* helpers).
package toy

var dispmode uint8
var color uint8

// PutChar appends ASCII without automatic line wrapping.
// Values above 127 are ignored (no draw, no cursor advance).
func PutChar(value uint8) {
	if value > 127 {
		return
	}
	if value < 32 || value == 127 {
		value = ' '
	}
	textPutChar(value)
	if column < 39 {
		column++
	}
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
