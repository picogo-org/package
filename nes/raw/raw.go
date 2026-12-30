// Package raw provides NES PPU and APU register definitions.
//
// PPU registers are mapped at $2000-$2007 and mirrored every 8 bytes.
// APU registers are mapped at $4000-$4017.
//
// # Hardware references
//
//   - [NESdev PPU registers] for PPU ports, their side effects, and OAM DMA.
//   - [NESdev APU registers] for audio channels, status, and frame control.
//   - [NESdev controller reading] for the controller ports and strobe.
//
// [NESdev PPU registers]: https://www.nesdev.org/wiki/PPU_registers
// [NESdev APU registers]: https://www.nesdev.org/wiki/APU_registers
// [NESdev controller reading]: https://www.nesdev.org/wiki/Controller_Reading
package raw

// --- PPU Registers ---

var PPUCTRL uint8   //picogo:sfr 0x2000 // VPHB SINN: NMI enable, sprite height, bg/sprite tile select, increment, nametable
var PPUMASK uint8   //picogo:sfr 0x2001 // BGRs bMmG: color emphasis, sprite/bg enable, left column enable, grayscale
var PPUSTATUS uint8 //picogo:sfr 0x2002 // VSO- ----: vertical blank, sprite 0 hit, sprite overflow (read only)
var OAMADDR uint8   //picogo:sfr 0x2003 // AAAA AAAA: OAM read/write address
var OAMDATA uint8   //picogo:sfr 0x2004 // DDDD DDDD: OAM data read/write
var PPUSCROLL uint8 //picogo:sfr 0x2005 // scroll position (write twice: X, then Y)
var PPUADDR uint8   //picogo:sfr 0x2006 // ..AAAAAAAAAAAA: VRAM address (write twice: high, then low)
var PPUDATA uint8   //picogo:sfr 0x2007 // DDDD DDDD: VRAM data read/write
var OAMDMA uint8    //picogo:sfr 0x4014 // AAAA AAAA: OAM DMA high address (write)

// --- APU Pulse 1 ($4000-$4003) ---

var SQ1_VOL uint8   //picogo:sfr 0x4000 // DDLC VVVV: duty, length counter halt, volume envelope
var SQ1_SWEEP uint8 //picogo:sfr 0x4001 // EPPN SSSS: enable, period, negate, shift
var SQ1_LO uint8    //picogo:sfr 0x4002 // TTTT TTTT: timer low 8 bits
var SQ1_HI uint8    //picogo:sfr 0x4003 // LLLL LTTT: length counter load, timer high 3 bits

// --- APU Pulse 2 ($4004-$4007) ---

var SQ2_VOL uint8   //picogo:sfr 0x4004 // DDLC VVVV: duty, length counter halt, volume envelope
var SQ2_SWEEP uint8 //picogo:sfr 0x4005 // EPPN SSSS: enable, period, negate, shift
var SQ2_LO uint8    //picogo:sfr 0x4006 // TTTT TTTT: timer low 8 bits
var SQ2_HI uint8    //picogo:sfr 0x4007 // LLLL LTTT: length counter load, timer high 3 bits

// --- APU Triangle ($4008-$400B) ---

var TRI_LINEAR uint8 //picogo:sfr 0x4008 // CRRR RRRR: length counter halt, linear counter reload
var TRI_UNUSED uint8 //picogo:sfr 0x4009 // ---- ----: unused
var TRI_LO uint8     //picogo:sfr 0x400A // TTTT TTTT: timer low 8 bits
var TRI_HI uint8     //picogo:sfr 0x400B // LLLL LTTT: length counter load, timer high 3 bits

// --- APU Noise ($400C-$400F) ---

var NOISE_VOL uint8    //picogo:sfr 0x400C // --LC VVVV: length counter halt, volume envelope
var NOISE_UNUSED uint8 //picogo:sfr 0x400D // ---- ----: unused
var NOISE_LO uint8     //picogo:sfr 0x400E // M--- PPPP: mode, period
var NOISE_HI uint8     //picogo:sfr 0x400F // LLLL L---: length counter load

// --- APU DMC ($4010-$4013) ---

var DMC_FREQ uint8 //picogo:sfr 0x4010 // IL-- RRRF: IRQ enable, loop, rate
var DMC_RAW uint8  //picogo:sfr 0x4011 // -DDD DDDD: delta modulator output level
var DMC_ADDR uint8 //picogo:sfr 0x4012 // AAAA AAAA: sample address = $C000 + (A * 64)
var DMC_SIZE uint8 //picogo:sfr 0x4013 // LLLL LLLL: sample length = (L * 16) + 1

// --- APU Control ---

var APU_STATUS uint8 //picogo:sfr 0x4015 // ---D N210: DMC, noise, triangle, pulse 2, pulse 1 enable
var APU_FRAME uint8  //picogo:sfr 0x4017 // MI-- ----: mode, IRQ inhibit

// Controller ports; JOY2 shares its address with the APU frame counter.
var JOY1 uint8 //picogo:sfr 0x4016
var JOY2 uint8 //picogo:sfr 0x4017
