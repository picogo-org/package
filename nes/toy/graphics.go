package toy

var graphics bool

const (
	spriteSlotCount  = 8
	spriteEmptyColor = 0
)

var color uint8

// Gr selects a centered 32 by 24 tile drawing area.
func Gr() {
	hwInit()
	hwAddress(0x3F, 0)
	hwWrite(0x0F)
	hwWrite(0x3C)
	hwWrite(0x24)
	hwWrite(0x20)
	graphics = true
	Clear()
}

// Clear fills the current screen with spaces in text mode or black in GR mode.
func Clear() {
	hwHideBackground()
	textClearScreen()
	if graphics {
		hwWaitVBlank()
		hwShowGraphics()
	} else {
		SetCursor(2, 2)
	}
}

//picogo:readonly
var palette = []uint8{0, 2, 1, 2, 2, 3, 1, 1, 2, 3, 3, 2, 3, 2, 1, 3}

// Color selects one of the 16 solid tiles, which share four palette entries.
func Color(c uint8) { color = palette[c&0x0F] }

// Plot draws one tile at x=0..31, y=0..23 during vertical blank.
//
//picogo:asm "plot.asm"
func Plot(x, y uint8) {}

// Hline draws a horizontal line including both endpoints.
func Hline(x1, x2, y uint8) { Line(x1, y, x2, y) }

// Vline draws a vertical line including both endpoints.
func Vline(x, y1, y2 uint8) { Line(x, y1, x, y2) }

// Line draws a line including both endpoints and skips cells outside the drawing area.
//
//picogo:asm "line.asm"
func Line(x1, y1, x2, y2 uint8) {}

var (
	lineDX, lineDY, lineStepX, lineStepY uint8
	lineError, lineTwice                 [2]uint8
)

// A line can hit at most 32 visible cells, one per major-axis step.
var lineAddrHigh, lineAddrLow [32]uint8
var lineCount uint8

// sprite stores eight consecutive (x, y, color) entries. An all-zero entry is reserved as empty;
// to draw at the origin use a nonzero color. UpdateSprite clears the table.
var sprite [24]uint8

// SetSpritePixel queues a GR cell for the next update.
// Note: an all-zero slot reads as empty, so SetSpritePixel(slot, 0, 0, 0)
// is a silent no-op by design (no error return per canonical API). It queues a tile write in slot 0 through 7 using the passed color argument.
// The raw 4-bit index is stored here; sprite.asm maps it through palette at
// draw time, matching Plot/Color.
func SetSpritePixel(slot, x, y, color uint8) {
	if slot >= spriteSlotCount {
		return
	}
	offset := slot + slot + slot
	sprite[offset] = x
	sprite[offset+1] = y
	sprite[offset+2] = color & 0x0F
}

// UpdateSprite writes the queued tiles in one VBlank and clears the table.
// Coordinates outside the drawing area are skipped.
func UpdateSprite() { hwUpdateSprite(graphics) }

//picogo:asm "sprite.asm"
func hwUpdateSprite(enabled bool) {}
