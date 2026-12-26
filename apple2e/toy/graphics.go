package toy

import "github.com/picogo-org/package/apple2e/raw"

const grCenterOffset = 4 // (40-32)/2: center 32-wide GR viewport

const (
	spriteSlotCount  = 8
	spriteEmptyColor = 0
)

// Clear fills the current screen with spaces in text mode or black in GR mode.
func Clear() {
	if dispmode == 0 {
		clearScreen(0xA0)
	} else {
		clearScreen(0)
	}
}

// Gr selects a centered 32 by 24 drawing area with black side margins.
func Gr() {
	raw.Store80Off = 0
	raw.RAMReadMain = 0
	raw.RAMWriteMain = 0
	raw.Columns40 = 0
	raw.MixedOff = 0
	raw.Page1 = 0
	raw.LoRes = 0
	raw.TextOff = 0
	dispmode = 1
	Clear()
}

// Color selects the palette index for subsequent drawing. GR uses the low four bits.
func Color(c uint8) { color = c & 0x0F }

// Plot draws a logical GR cell as two vertically adjacent pixels.
// Valid coordinates are x=0..31 and y=0..23.
func Plot(x, y uint8) {
	if dispmode == 1 && x < 32 && y < 24 {
		plotCell(x+grCenterOffset, y, color)
	}
}

// Hline draws a horizontal line including both endpoints.
func Hline(x1, x2, y uint8) { Line(x1, y, x2, y) }

// Vline draws a vertical line including both endpoints.
func Vline(x, y1, y2 uint8) { Line(x, y1, x, y2) }

// Line draws a line including both endpoints and skips cells outside the drawing area.
//
//picogo:asm "line.asm"
func Line(x1, y1, x2, y2 uint8) {}

var lineDX, lineDY, lineStepX, lineStepY, linePair uint8
var lineError, lineTwice [2]uint8

//picogo:asm "plotcell.asm"
func plotCell(x, y, color uint8) {}

// sprite stores eight consecutive (x, y, color) entries. An all-zero entry is reserved as empty;
// to draw at the origin use a nonzero color. UpdateSprite clears the table.
var sprite [24]uint8

// SetSpritePixel queues a GR cell for the next update.
// Note: an all-zero slot reads as empty, so SetSpritePixel(slot, 0, 0, 0)
// is a silent no-op by design (no error return per canonical API). It queues a tile write in slot 0 through 7 using the passed color argument.
func SetSpritePixel(slot, x, y, color uint8) {
	if slot >= spriteSlotCount {
		return
	}
	offset := slot + slot + slot
	sprite[offset] = x
	sprite[offset+1] = y
	sprite[offset+2] = color & 0x0F
}

// UpdateSprite writes the queued tiles after an approximately 16 ms delay and clears the table.
// Coordinates outside the drawing area are skipped.
func UpdateSprite() { hwUpdateSprite(dispmode) }

//picogo:asm "sprite.asm"
func hwUpdateSprite(mode uint8) {}
