// Package chip provides direct PC Engine hardware register access.
// Each call accesses one register at the width defined in raw.
// The caller controls bit fields, timing, and access order.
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
package chip

import "github.com/picogo-org/package/pce/raw"

// VDC ports

func WriteVDC_SELECT(value uint8) { raw.VDC_SELECT = value }

// Reading this port acknowledges the VDC interrupt.
func ReadVDC_STATUS() uint8 { return raw.VDC_STATUS }

func ReadVDC_DATA_LO() uint8       { return raw.VDC_DATA_LO }
func WriteVDC_DATA_LO(value uint8) { raw.VDC_DATA_LO = value }

// High-byte VRAM access can advance the VDC address.
func ReadVDC_DATA_HI() uint8       { return raw.VDC_DATA_HI }
func WriteVDC_DATA_HI(value uint8) { raw.VDC_DATA_HI = value }

// VCE ports

func WriteVCE_CTRL(value uint8) { raw.VCE_CTRL = value }

func WriteVCE_COLOR_LO(value uint8) { raw.VCE_COLOR_LO = value }

func WriteVCE_COLOR_HI(value uint8) { raw.VCE_COLOR_HI = value }

func ReadVCE_DATA_LO() uint8       { return raw.VCE_DATA_LO }
func WriteVCE_DATA_LO(value uint8) { raw.VCE_DATA_LO = value }

// Accessing the high byte advances the VCE color address.
func ReadVCE_DATA_HI() uint8       { return raw.VCE_DATA_HI }
func WriteVCE_DATA_HI(value uint8) { raw.VCE_DATA_HI = value }

// PSG ports

func WritePSG_SELECT(value uint8) { raw.PSG_SELECT = value }

func WritePSG_MASTER(value uint8) { raw.PSG_MASTER = value }

func WritePSG_FREQ_LO(value uint8) { raw.PSG_FREQ_LO = value }

func WritePSG_FREQ_HI(value uint8) { raw.PSG_FREQ_HI = value }

func WritePSG_CONTROL(value uint8) { raw.PSG_CONTROL = value }

func WritePSG_BALANCE(value uint8) { raw.PSG_BALANCE = value }

func WritePSG_WAVE(value uint8) { raw.PSG_WAVE = value }

func WritePSG_LFO_CONTROL(value uint8) { raw.PSG_LFO_CONTROL = value }

// Timer ports

// Reads return the down-counter. Writes set its reload value.
func ReadTIMER_COUNT() uint8       { return raw.TIMER_COUNT }
func WriteTIMER_COUNT(value uint8) { raw.TIMER_COUNT = value }

func WriteTIMER_CONTROL(value uint8) { raw.TIMER_CONTROL = value }

// Controller and IRQ ports

func ReadJOYPAD() uint8       { return raw.JOYPAD }
func WriteJOYPAD(value uint8) { raw.JOYPAD = value }

func ReadIRQ_MASK() uint8       { return raw.IRQ_MASK }
func WriteIRQ_MASK(value uint8) { raw.IRQ_MASK = value }

// Writing to this port acknowledges the timer interrupt.
func ReadIRQ_STATUS() uint8       { return raw.IRQ_STATUS }
func WriteIRQ_STATUS(value uint8) { raw.IRQ_STATUS = value }
