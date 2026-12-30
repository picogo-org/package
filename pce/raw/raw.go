// Package raw maps PC Engine hardware registers.
//
// Aliased widths share one address on purpose: use the width matching
// the hardware access size; do not merge the aliases.
//
// # Hardware references
//
//   - [MAME PC Engine I/O map] for the VDC, VCE, and controller addresses.
//   - [MAME HuC6280 implementation] for PSG, timer, and interrupt I/O.
//   - [MAME HuC6270 implementation] and [MAME HuC6260 implementation] for VDC and VCE port behavior.
//
// [MAME PC Engine I/O map]: https://github.com/mamedev/mame/blob/master/src/mame/nec/pce.cpp
// [MAME HuC6280 implementation]: https://github.com/mamedev/mame/blob/master/src/devices/cpu/h6280/h6280.cpp
// [MAME HuC6270 implementation]: https://github.com/mamedev/mame/blob/master/src/devices/video/huc6270.cpp
// [MAME HuC6260 implementation]: https://github.com/mamedev/mame/blob/master/src/devices/video/huc6260.cpp
package raw

// Package raw maps PC Engine VDC / VCE registers in I/O bank $FF (MPR0).
// VDC uses its $0100 mirror so dynamic stores use absolute addressing rather
// than HuC6280 zero page ($2000). The VDC decodes the low two address bits.
var VDC_SELECT uint8  //picogo:sfr 0x0100
var VDC_STATUS uint8  //picogo:sfr 0x0100 // Reads share the select port address.
var VDC_DATA_LO uint8 //picogo:sfr 0x0102
var VDC_DATA_HI uint8 //picogo:sfr 0x0103

var VCE_CTRL uint8     //picogo:sfr 0x0400
var VCE_COLOR_LO uint8 //picogo:sfr 0x0402
var VCE_COLOR_HI uint8 //picogo:sfr 0x0403
var VCE_DATA_LO uint8  //picogo:sfr 0x0404
var VCE_DATA_HI uint8  //picogo:sfr 0x0405

// PSG channel registers, selected through PSG_SELECT (0..5).
var PSG_SELECT uint8      //picogo:sfr 0x0800
var PSG_MASTER uint8      //picogo:sfr 0x0801
var PSG_FREQ_LO uint8     //picogo:sfr 0x0802
var PSG_FREQ_HI uint8     //picogo:sfr 0x0803
var PSG_CONTROL uint8     //picogo:sfr 0x0804
var PSG_BALANCE uint8     //picogo:sfr 0x0805
var PSG_WAVE uint8        //picogo:sfr 0x0806
var PSG_LFO_CONTROL uint8 //picogo:sfr 0x0809

// Timer: writes to COUNT set reload, reads return the 7-bit down-counter.
var TIMER_COUNT uint8   //picogo:sfr 0x0C00
var TIMER_CONTROL uint8 //picogo:sfr 0x0C01

// JOYPAD drives SEL/CLR and reads the four active-low controller data lines.
var JOYPAD uint8     //picogo:sfr 0x1000
var IRQ_MASK uint8   //picogo:sfr 0x1402
var IRQ_STATUS uint8 //picogo:sfr 0x1403
