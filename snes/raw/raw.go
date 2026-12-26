// Package raw maps snes hardware registers.
//
// Aliased widths share one address on purpose: use the width matching
// the hardware access size; do not merge the aliases.
//
// # Hardware references
//
//   - [SNESdev MMIO register table] for addresses and access widths.
//   - [SNESdev MMIO registers] for PPU, CPU I/O, APU ports, joypads, and DMA.
//
// [SNESdev MMIO register table]: https://snes.nesdev.org/wiki/MMIO_register_table
// [SNESdev MMIO registers]: https://snes.nesdev.org/wiki/MMIO_registers
package raw

// --- PPU Display Control (Write-Only) ---

var INIDISP uint8 //picogo:sfr 0x2100
var OBSEL uint8   //picogo:sfr 0x2101
var OAMADDL uint8 //picogo:sfr 0x2102
var OAMADDH uint8 //picogo:sfr 0x2103
var OAMDATA uint8 //picogo:sfr 0x2104
var BGMODE uint8  //picogo:sfr 0x2105
var MOSAIC uint8  //picogo:sfr 0x2106

// --- PPU BG Screen Base ---

var BG1SC uint8 //picogo:sfr 0x2107
var BG2SC uint8 //picogo:sfr 0x2108
var BG3SC uint8 //picogo:sfr 0x2109
var BG4SC uint8 //picogo:sfr 0x210A

// --- PPU BG Character Data Area ---

var BG12NBA uint8 //picogo:sfr 0x210B
var BG34NBA uint8 //picogo:sfr 0x210C

// --- PPU BG Scroll ---

var BG1HOFS uint8 //picogo:sfr 0x210D
var BG1VOFS uint8 //picogo:sfr 0x210E
var BG2HOFS uint8 //picogo:sfr 0x210F
var BG2VOFS uint8 //picogo:sfr 0x2110
var BG3HOFS uint8 //picogo:sfr 0x2111
var BG3VOFS uint8 //picogo:sfr 0x2112
var BG4HOFS uint8 //picogo:sfr 0x2113
var BG4VOFS uint8 //picogo:sfr 0x2114

// --- PPU VRAM Access ---

var VMAIN uint8   //picogo:sfr 0x2115
var VMADDL uint8  //picogo:sfr 0x2116
var VMADDH uint8  //picogo:sfr 0x2117
var VMDATAL uint8 //picogo:sfr 0x2118
var VMDATAH uint8 //picogo:sfr 0x2119

// --- PPU Mode 7 Rotation/Scaling ---

var M7SEL uint8 //picogo:sfr 0x211A
var M7A uint8   //picogo:sfr 0x211B
var M7B uint8   //picogo:sfr 0x211C
var M7C uint8   //picogo:sfr 0x211D
var M7D uint8   //picogo:sfr 0x211E
var M7X uint8   //picogo:sfr 0x211F
var M7Y uint8   //picogo:sfr 0x2120

// --- PPU Palette ---

var CGADD uint8  //picogo:sfr 0x2121
var CGDATA uint8 //picogo:sfr 0x2122

// --- PPU Window ---

var W12SEL uint8  //picogo:sfr 0x2123
var W34SEL uint8  //picogo:sfr 0x2124
var WOBJSEL uint8 //picogo:sfr 0x2125
var WH0 uint8     //picogo:sfr 0x2126
var WH1 uint8     //picogo:sfr 0x2127
var WH2 uint8     //picogo:sfr 0x2128
var WH3 uint8     //picogo:sfr 0x2129
var WBGLOG uint8  //picogo:sfr 0x212A
var WOBJLOG uint8 //picogo:sfr 0x212B

// --- PPU Screen Designation ---

var TM uint8  //picogo:sfr 0x212C
var TS uint8  //picogo:sfr 0x212D
var TMW uint8 //picogo:sfr 0x212E
var TSW uint8 //picogo:sfr 0x212F

// --- PPU Color Math ---

var CGWSEL uint8  //picogo:sfr 0x2130
var CGADSUB uint8 //picogo:sfr 0x2131
var COLDATA uint8 //picogo:sfr 0x2132

// --- PPU Display Control 2 ---

var SETINI uint8 //picogo:sfr 0x2133

// --- PPU Status (Read-Only) ---

var MPYL uint8    //picogo:sfr 0x2134
var MPYM uint8    //picogo:sfr 0x2135
var MPYH uint8    //picogo:sfr 0x2136
var SLHV uint8    //picogo:sfr 0x2137
var RDOAM uint8   //picogo:sfr 0x2138
var RDVRAML uint8 //picogo:sfr 0x2139
var RDVRAMH uint8 //picogo:sfr 0x213A
var RDCGRAM uint8 //picogo:sfr 0x213B
var OPHCT uint8   //picogo:sfr 0x213C
var OPVCT uint8   //picogo:sfr 0x213D
var STAT77 uint8  //picogo:sfr 0x213E
var STAT78 uint8  //picogo:sfr 0x213F

// --- APU Communication ---

var APUI00 uint8 //picogo:sfr 0x2140
var APUI01 uint8 //picogo:sfr 0x2141
var APUI02 uint8 //picogo:sfr 0x2142
var APUI03 uint8 //picogo:sfr 0x2143

// --- WRAM Access ---

var WMDATA uint8 //picogo:sfr 0x2180
var WMADDL uint8 //picogo:sfr 0x2181
var WMADDM uint8 //picogo:sfr 0x2182
var WMADDH uint8 //picogo:sfr 0x2183

// --- CPU Joypad I/O ---

var JOYWR uint8 //picogo:sfr 0x4016
var JOYA uint8  //picogo:sfr 0x4016
var JOYB uint8  //picogo:sfr 0x4017

// --- CPU Interrupt/Timing Control ---

var NMITIMEN uint8 //picogo:sfr 0x4200
var WRIO uint8     //picogo:sfr 0x4201
var WRMPYA uint8   //picogo:sfr 0x4202
var WRMPYB uint8   //picogo:sfr 0x4203
var WRDIVL uint8   //picogo:sfr 0x4204
var WRDIVH uint8   //picogo:sfr 0x4205
var WRDIVB uint8   //picogo:sfr 0x4206
var HTIMEL uint8   //picogo:sfr 0x4207
var HTIMEH uint8   //picogo:sfr 0x4208
var VTIMEL uint8   //picogo:sfr 0x4209
var VTIMEH uint8   //picogo:sfr 0x420A
var MDMAEN uint8   //picogo:sfr 0x420B
var HDMAEN uint8   //picogo:sfr 0x420C
var MEMSEL uint8   //picogo:sfr 0x420D

// --- CPU Status (Read-Only) ---

var RDNMI uint8  //picogo:sfr 0x4210
var TIMEUP uint8 //picogo:sfr 0x4211
var HVBJOY uint8 //picogo:sfr 0x4212
var RDIO uint8   //picogo:sfr 0x4213
var RDDIVL uint8 //picogo:sfr 0x4214
var RDDIVH uint8 //picogo:sfr 0x4215
var RDMPYL uint8 //picogo:sfr 0x4216
var RDMPYH uint8 //picogo:sfr 0x4217

// --- Joypad Data ---

var JOY1L uint8 //picogo:sfr 0x4218
var JOY1H uint8 //picogo:sfr 0x4219
var JOY2L uint8 //picogo:sfr 0x421A
var JOY2H uint8 //picogo:sfr 0x421B
var JOY3L uint8 //picogo:sfr 0x421C
var JOY3H uint8 //picogo:sfr 0x421D
var JOY4L uint8 //picogo:sfr 0x421E
var JOY4H uint8 //picogo:sfr 0x421F

// --- DMA Channel 0 ---

var DMAP0 uint8 //picogo:sfr 0x4300
var BBAD0 uint8 //picogo:sfr 0x4301
var A1T0L uint8 //picogo:sfr 0x4302
var A1T0H uint8 //picogo:sfr 0x4303
var A1B0 uint8  //picogo:sfr 0x4304
var DAS0L uint8 //picogo:sfr 0x4305
var DAS0H uint8 //picogo:sfr 0x4306
var DASB0 uint8 //picogo:sfr 0x4307
var A2A0L uint8 //picogo:sfr 0x4308
var A2A0H uint8 //picogo:sfr 0x4309
var NTRL0 uint8 //picogo:sfr 0x430A

// --- DMA Channel 1 ---

var DMAP1 uint8 //picogo:sfr 0x4310
var BBAD1 uint8 //picogo:sfr 0x4311
var A1T1L uint8 //picogo:sfr 0x4312
var A1T1H uint8 //picogo:sfr 0x4313
var A1B1 uint8  //picogo:sfr 0x4314
var DAS1L uint8 //picogo:sfr 0x4315
var DAS1H uint8 //picogo:sfr 0x4316
var DASB1 uint8 //picogo:sfr 0x4317
var A2A1L uint8 //picogo:sfr 0x4318
var A2A1H uint8 //picogo:sfr 0x4319
var NTRL1 uint8 //picogo:sfr 0x431A

// --- DMA Channel 2 ---

var DMAP2 uint8 //picogo:sfr 0x4320
var BBAD2 uint8 //picogo:sfr 0x4321
var A1T2L uint8 //picogo:sfr 0x4322
var A1T2H uint8 //picogo:sfr 0x4323
var A1B2 uint8  //picogo:sfr 0x4324
var DAS2L uint8 //picogo:sfr 0x4325
var DAS2H uint8 //picogo:sfr 0x4326
var DASB2 uint8 //picogo:sfr 0x4327
var A2A2L uint8 //picogo:sfr 0x4328
var A2A2H uint8 //picogo:sfr 0x4329
var NTRL2 uint8 //picogo:sfr 0x432A

// --- DMA Channel 3 ---

var DMAP3 uint8 //picogo:sfr 0x4330
var BBAD3 uint8 //picogo:sfr 0x4331
var A1T3L uint8 //picogo:sfr 0x4332
var A1T3H uint8 //picogo:sfr 0x4333
var A1B3 uint8  //picogo:sfr 0x4334
var DAS3L uint8 //picogo:sfr 0x4335
var DAS3H uint8 //picogo:sfr 0x4336
var DASB3 uint8 //picogo:sfr 0x4337
var A2A3L uint8 //picogo:sfr 0x4338
var A2A3H uint8 //picogo:sfr 0x4339
var NTRL3 uint8 //picogo:sfr 0x433A

// --- DMA Channel 4 ---

var DMAP4 uint8 //picogo:sfr 0x4340
var BBAD4 uint8 //picogo:sfr 0x4341
var A1T4L uint8 //picogo:sfr 0x4342
var A1T4H uint8 //picogo:sfr 0x4343
var A1B4 uint8  //picogo:sfr 0x4344
var DAS4L uint8 //picogo:sfr 0x4345
var DAS4H uint8 //picogo:sfr 0x4346
var DASB4 uint8 //picogo:sfr 0x4347
var A2A4L uint8 //picogo:sfr 0x4348
var A2A4H uint8 //picogo:sfr 0x4349
var NTRL4 uint8 //picogo:sfr 0x434A

// --- DMA Channel 5 ---

var DMAP5 uint8 //picogo:sfr 0x4350
var BBAD5 uint8 //picogo:sfr 0x4351
var A1T5L uint8 //picogo:sfr 0x4352
var A1T5H uint8 //picogo:sfr 0x4353
var A1B5 uint8  //picogo:sfr 0x4354
var DAS5L uint8 //picogo:sfr 0x4355
var DAS5H uint8 //picogo:sfr 0x4356
var DASB5 uint8 //picogo:sfr 0x4357
var A2A5L uint8 //picogo:sfr 0x4358
var A2A5H uint8 //picogo:sfr 0x4359
var NTRL5 uint8 //picogo:sfr 0x435A

// --- DMA Channel 6 ---

var DMAP6 uint8 //picogo:sfr 0x4360
var BBAD6 uint8 //picogo:sfr 0x4361
var A1T6L uint8 //picogo:sfr 0x4362
var A1T6H uint8 //picogo:sfr 0x4363
var A1B6 uint8  //picogo:sfr 0x4364
var DAS6L uint8 //picogo:sfr 0x4365
var DAS6H uint8 //picogo:sfr 0x4366
var DASB6 uint8 //picogo:sfr 0x4367
var A2A6L uint8 //picogo:sfr 0x4368
var A2A6H uint8 //picogo:sfr 0x4369
var NTRL6 uint8 //picogo:sfr 0x436A

// --- DMA Channel 7 ---

var DMAP7 uint8 //picogo:sfr 0x4370
var BBAD7 uint8 //picogo:sfr 0x4371
var A1T7L uint8 //picogo:sfr 0x4372
var A1T7H uint8 //picogo:sfr 0x4373
var A1B7 uint8  //picogo:sfr 0x4374
var DAS7L uint8 //picogo:sfr 0x4375
var DAS7H uint8 //picogo:sfr 0x4376
var DASB7 uint8 //picogo:sfr 0x4377
var A2A7L uint8 //picogo:sfr 0x4378
var A2A7H uint8 //picogo:sfr 0x4379
var NTRL7 uint8 //picogo:sfr 0x437A
