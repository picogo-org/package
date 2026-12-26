// Package chip provides direct SNES hardware register access.
// Each call reads or writes one byte in raw. Register bit fields, access
// timing, and the order of writes are controlled by the caller.
//
// # Hardware references
//
//   - [SNESdev MMIO register table] for addresses and access widths.
//   - [SNESdev MMIO registers] for PPU, CPU I/O, APU ports, joypads, and DMA.
//
// [SNESdev MMIO register table]: https://snes.nesdev.org/wiki/MMIO_register_table
// [SNESdev MMIO registers]: https://snes.nesdev.org/wiki/MMIO_registers
package chip

import "github.com/picogo-org/package/snes/raw"

// PPU Display Control (Write-Only)

func WriteINIDISP(value uint8) { raw.INIDISP = value }

func WriteOBSEL(value uint8) { raw.OBSEL = value }

func WriteOAMADDL(value uint8) { raw.OAMADDL = value }

func WriteOAMADDH(value uint8) { raw.OAMADDH = value }

func WriteOAMDATA(value uint8) { raw.OAMDATA = value }

func WriteBGMODE(value uint8) { raw.BGMODE = value }

func WriteMOSAIC(value uint8) { raw.MOSAIC = value }

// PPU BG Screen Base

func WriteBG1SC(value uint8) { raw.BG1SC = value }

func WriteBG2SC(value uint8) { raw.BG2SC = value }

func WriteBG3SC(value uint8) { raw.BG3SC = value }

func WriteBG4SC(value uint8) { raw.BG4SC = value }

// PPU BG Character Data Area

func WriteBG12NBA(value uint8) { raw.BG12NBA = value }

func WriteBG34NBA(value uint8) { raw.BG34NBA = value }

// PPU BG Scroll

func WriteBG1HOFS(value uint8) { raw.BG1HOFS = value }

func WriteBG1VOFS(value uint8) { raw.BG1VOFS = value }

func WriteBG2HOFS(value uint8) { raw.BG2HOFS = value }

func WriteBG2VOFS(value uint8) { raw.BG2VOFS = value }

func WriteBG3HOFS(value uint8) { raw.BG3HOFS = value }

func WriteBG3VOFS(value uint8) { raw.BG3VOFS = value }

func WriteBG4HOFS(value uint8) { raw.BG4HOFS = value }

func WriteBG4VOFS(value uint8) { raw.BG4VOFS = value }

// PPU VRAM Access

func WriteVMAIN(value uint8) { raw.VMAIN = value }

func WriteVMADDL(value uint8) { raw.VMADDL = value }

func WriteVMADDH(value uint8) { raw.VMADDH = value }

func WriteVMDATAL(value uint8) { raw.VMDATAL = value }

func WriteVMDATAH(value uint8) { raw.VMDATAH = value }

// PPU Mode 7 Rotation/Scaling

func WriteM7SEL(value uint8) { raw.M7SEL = value }

func WriteM7A(value uint8) { raw.M7A = value }

func WriteM7B(value uint8) { raw.M7B = value }

func WriteM7C(value uint8) { raw.M7C = value }

func WriteM7D(value uint8) { raw.M7D = value }

func WriteM7X(value uint8) { raw.M7X = value }

func WriteM7Y(value uint8) { raw.M7Y = value }

// PPU Palette

func WriteCGADD(value uint8) { raw.CGADD = value }

func WriteCGDATA(value uint8) { raw.CGDATA = value }

// PPU Window

func WriteW12SEL(value uint8) { raw.W12SEL = value }

func WriteW34SEL(value uint8) { raw.W34SEL = value }

func WriteWOBJSEL(value uint8) { raw.WOBJSEL = value }

func WriteWH0(value uint8) { raw.WH0 = value }

func WriteWH1(value uint8) { raw.WH1 = value }

func WriteWH2(value uint8) { raw.WH2 = value }

func WriteWH3(value uint8) { raw.WH3 = value }

func WriteWBGLOG(value uint8) { raw.WBGLOG = value }

func WriteWOBJLOG(value uint8) { raw.WOBJLOG = value }

// PPU Screen Designation

func WriteTM(value uint8) { raw.TM = value }

func WriteTS(value uint8) { raw.TS = value }

func WriteTMW(value uint8) { raw.TMW = value }

func WriteTSW(value uint8) { raw.TSW = value }

// PPU Color Math

func WriteCGWSEL(value uint8) { raw.CGWSEL = value }

func WriteCGADSUB(value uint8) { raw.CGADSUB = value }

func WriteCOLDATA(value uint8) { raw.COLDATA = value }

// PPU Display Control 2

func WriteSETINI(value uint8) { raw.SETINI = value }

// PPU Status (Read-Only)

func ReadMPYL() uint8 { return raw.MPYL }

func ReadMPYM() uint8 { return raw.MPYM }

func ReadMPYH() uint8 { return raw.MPYH }

// ReadSLHV reads SLHV. Reading SLHV can latch the H/V counters. The returned byte is open bus.
func ReadSLHV() uint8 { return raw.SLHV }

func ReadRDOAM() uint8 { return raw.RDOAM }

func ReadRDVRAML() uint8 { return raw.RDVRAML }

func ReadRDVRAMH() uint8 { return raw.RDVRAMH }

func ReadRDCGRAM() uint8 { return raw.RDCGRAM }

func ReadOPHCT() uint8 { return raw.OPHCT }

func ReadOPVCT() uint8 { return raw.OPVCT }

func ReadSTAT77() uint8 { return raw.STAT77 }

func ReadSTAT78() uint8 { return raw.STAT78 }

// APU Communication

func ReadAPUI00() uint8       { return raw.APUI00 }
func WriteAPUI00(value uint8) { raw.APUI00 = value }

func ReadAPUI01() uint8       { return raw.APUI01 }
func WriteAPUI01(value uint8) { raw.APUI01 = value }

func ReadAPUI02() uint8       { return raw.APUI02 }
func WriteAPUI02(value uint8) { raw.APUI02 = value }

func ReadAPUI03() uint8       { return raw.APUI03 }
func WriteAPUI03(value uint8) { raw.APUI03 = value }

// WRAM Access

func ReadWMDATA() uint8       { return raw.WMDATA }
func WriteWMDATA(value uint8) { raw.WMDATA = value }

func WriteWMADDL(value uint8) { raw.WMADDL = value }

func WriteWMADDM(value uint8) { raw.WMADDM = value }

func WriteWMADDH(value uint8) { raw.WMADDH = value }

// CPU Joypad I/O

func WriteJOYWR(value uint8) { raw.JOYWR = value }

func ReadJOYA() uint8 { return raw.JOYA }

func ReadJOYB() uint8 { return raw.JOYB }

// CPU Interrupt/Timing Control

func WriteNMITIMEN(value uint8) { raw.NMITIMEN = value }

func WriteWRIO(value uint8) { raw.WRIO = value }

func WriteWRMPYA(value uint8) { raw.WRMPYA = value }

func WriteWRMPYB(value uint8) { raw.WRMPYB = value }

func WriteWRDIVL(value uint8) { raw.WRDIVL = value }

func WriteWRDIVH(value uint8) { raw.WRDIVH = value }

func WriteWRDIVB(value uint8) { raw.WRDIVB = value }

func WriteHTIMEL(value uint8) { raw.HTIMEL = value }

func WriteHTIMEH(value uint8) { raw.HTIMEH = value }

func WriteVTIMEL(value uint8) { raw.VTIMEL = value }

func WriteVTIMEH(value uint8) { raw.VTIMEH = value }

func WriteMDMAEN(value uint8) { raw.MDMAEN = value }

func WriteHDMAEN(value uint8) { raw.HDMAEN = value }

func WriteMEMSEL(value uint8) { raw.MEMSEL = value }

// CPU Status (Read-Only)

// ReadRDNMI reads RDNMI. Reading RDNMI clears the NMI flag.
func ReadRDNMI() uint8 { return raw.RDNMI }

// ReadTIMEUP reads TIMEUP. Reading TIMEUP clears the IRQ flag.
func ReadTIMEUP() uint8 { return raw.TIMEUP }

func ReadHVBJOY() uint8 { return raw.HVBJOY }

func ReadRDIO() uint8 { return raw.RDIO }

func ReadRDDIVL() uint8 { return raw.RDDIVL }

func ReadRDDIVH() uint8 { return raw.RDDIVH }

func ReadRDMPYL() uint8 { return raw.RDMPYL }

func ReadRDMPYH() uint8 { return raw.RDMPYH }

// Joypad Data

func ReadJOY1L() uint8 { return raw.JOY1L }

func ReadJOY1H() uint8 { return raw.JOY1H }

func ReadJOY2L() uint8 { return raw.JOY2L }

func ReadJOY2H() uint8 { return raw.JOY2H }

func ReadJOY3L() uint8 { return raw.JOY3L }

func ReadJOY3H() uint8 { return raw.JOY3H }

func ReadJOY4L() uint8 { return raw.JOY4L }

func ReadJOY4H() uint8 { return raw.JOY4H }

// DMA Channel 0

func ReadDMAP0() uint8       { return raw.DMAP0 }
func WriteDMAP0(value uint8) { raw.DMAP0 = value }

func ReadBBAD0() uint8       { return raw.BBAD0 }
func WriteBBAD0(value uint8) { raw.BBAD0 = value }

func ReadA1T0L() uint8       { return raw.A1T0L }
func WriteA1T0L(value uint8) { raw.A1T0L = value }

func ReadA1T0H() uint8       { return raw.A1T0H }
func WriteA1T0H(value uint8) { raw.A1T0H = value }

func ReadA1B0() uint8       { return raw.A1B0 }
func WriteA1B0(value uint8) { raw.A1B0 = value }

func ReadDAS0L() uint8       { return raw.DAS0L }
func WriteDAS0L(value uint8) { raw.DAS0L = value }

func ReadDAS0H() uint8       { return raw.DAS0H }
func WriteDAS0H(value uint8) { raw.DAS0H = value }

func ReadDASB0() uint8       { return raw.DASB0 }
func WriteDASB0(value uint8) { raw.DASB0 = value }

func ReadA2A0L() uint8       { return raw.A2A0L }
func WriteA2A0L(value uint8) { raw.A2A0L = value }

func ReadA2A0H() uint8       { return raw.A2A0H }
func WriteA2A0H(value uint8) { raw.A2A0H = value }

func ReadNTRL0() uint8       { return raw.NTRL0 }
func WriteNTRL0(value uint8) { raw.NTRL0 = value }

// DMA Channel 1

func ReadDMAP1() uint8       { return raw.DMAP1 }
func WriteDMAP1(value uint8) { raw.DMAP1 = value }

func ReadBBAD1() uint8       { return raw.BBAD1 }
func WriteBBAD1(value uint8) { raw.BBAD1 = value }

func ReadA1T1L() uint8       { return raw.A1T1L }
func WriteA1T1L(value uint8) { raw.A1T1L = value }

func ReadA1T1H() uint8       { return raw.A1T1H }
func WriteA1T1H(value uint8) { raw.A1T1H = value }

func ReadA1B1() uint8       { return raw.A1B1 }
func WriteA1B1(value uint8) { raw.A1B1 = value }

func ReadDAS1L() uint8       { return raw.DAS1L }
func WriteDAS1L(value uint8) { raw.DAS1L = value }

func ReadDAS1H() uint8       { return raw.DAS1H }
func WriteDAS1H(value uint8) { raw.DAS1H = value }

func ReadDASB1() uint8       { return raw.DASB1 }
func WriteDASB1(value uint8) { raw.DASB1 = value }

func ReadA2A1L() uint8       { return raw.A2A1L }
func WriteA2A1L(value uint8) { raw.A2A1L = value }

func ReadA2A1H() uint8       { return raw.A2A1H }
func WriteA2A1H(value uint8) { raw.A2A1H = value }

func ReadNTRL1() uint8       { return raw.NTRL1 }
func WriteNTRL1(value uint8) { raw.NTRL1 = value }

// DMA Channel 2

func ReadDMAP2() uint8       { return raw.DMAP2 }
func WriteDMAP2(value uint8) { raw.DMAP2 = value }

func ReadBBAD2() uint8       { return raw.BBAD2 }
func WriteBBAD2(value uint8) { raw.BBAD2 = value }

func ReadA1T2L() uint8       { return raw.A1T2L }
func WriteA1T2L(value uint8) { raw.A1T2L = value }

func ReadA1T2H() uint8       { return raw.A1T2H }
func WriteA1T2H(value uint8) { raw.A1T2H = value }

func ReadA1B2() uint8       { return raw.A1B2 }
func WriteA1B2(value uint8) { raw.A1B2 = value }

func ReadDAS2L() uint8       { return raw.DAS2L }
func WriteDAS2L(value uint8) { raw.DAS2L = value }

func ReadDAS2H() uint8       { return raw.DAS2H }
func WriteDAS2H(value uint8) { raw.DAS2H = value }

func ReadDASB2() uint8       { return raw.DASB2 }
func WriteDASB2(value uint8) { raw.DASB2 = value }

func ReadA2A2L() uint8       { return raw.A2A2L }
func WriteA2A2L(value uint8) { raw.A2A2L = value }

func ReadA2A2H() uint8       { return raw.A2A2H }
func WriteA2A2H(value uint8) { raw.A2A2H = value }

func ReadNTRL2() uint8       { return raw.NTRL2 }
func WriteNTRL2(value uint8) { raw.NTRL2 = value }

// DMA Channel 3

func ReadDMAP3() uint8       { return raw.DMAP3 }
func WriteDMAP3(value uint8) { raw.DMAP3 = value }

func ReadBBAD3() uint8       { return raw.BBAD3 }
func WriteBBAD3(value uint8) { raw.BBAD3 = value }

func ReadA1T3L() uint8       { return raw.A1T3L }
func WriteA1T3L(value uint8) { raw.A1T3L = value }

func ReadA1T3H() uint8       { return raw.A1T3H }
func WriteA1T3H(value uint8) { raw.A1T3H = value }

func ReadA1B3() uint8       { return raw.A1B3 }
func WriteA1B3(value uint8) { raw.A1B3 = value }

func ReadDAS3L() uint8       { return raw.DAS3L }
func WriteDAS3L(value uint8) { raw.DAS3L = value }

func ReadDAS3H() uint8       { return raw.DAS3H }
func WriteDAS3H(value uint8) { raw.DAS3H = value }

func ReadDASB3() uint8       { return raw.DASB3 }
func WriteDASB3(value uint8) { raw.DASB3 = value }

func ReadA2A3L() uint8       { return raw.A2A3L }
func WriteA2A3L(value uint8) { raw.A2A3L = value }

func ReadA2A3H() uint8       { return raw.A2A3H }
func WriteA2A3H(value uint8) { raw.A2A3H = value }

func ReadNTRL3() uint8       { return raw.NTRL3 }
func WriteNTRL3(value uint8) { raw.NTRL3 = value }

// DMA Channel 4

func ReadDMAP4() uint8       { return raw.DMAP4 }
func WriteDMAP4(value uint8) { raw.DMAP4 = value }

func ReadBBAD4() uint8       { return raw.BBAD4 }
func WriteBBAD4(value uint8) { raw.BBAD4 = value }

func ReadA1T4L() uint8       { return raw.A1T4L }
func WriteA1T4L(value uint8) { raw.A1T4L = value }

func ReadA1T4H() uint8       { return raw.A1T4H }
func WriteA1T4H(value uint8) { raw.A1T4H = value }

func ReadA1B4() uint8       { return raw.A1B4 }
func WriteA1B4(value uint8) { raw.A1B4 = value }

func ReadDAS4L() uint8       { return raw.DAS4L }
func WriteDAS4L(value uint8) { raw.DAS4L = value }

func ReadDAS4H() uint8       { return raw.DAS4H }
func WriteDAS4H(value uint8) { raw.DAS4H = value }

func ReadDASB4() uint8       { return raw.DASB4 }
func WriteDASB4(value uint8) { raw.DASB4 = value }

func ReadA2A4L() uint8       { return raw.A2A4L }
func WriteA2A4L(value uint8) { raw.A2A4L = value }

func ReadA2A4H() uint8       { return raw.A2A4H }
func WriteA2A4H(value uint8) { raw.A2A4H = value }

func ReadNTRL4() uint8       { return raw.NTRL4 }
func WriteNTRL4(value uint8) { raw.NTRL4 = value }

// DMA Channel 5

func ReadDMAP5() uint8       { return raw.DMAP5 }
func WriteDMAP5(value uint8) { raw.DMAP5 = value }

func ReadBBAD5() uint8       { return raw.BBAD5 }
func WriteBBAD5(value uint8) { raw.BBAD5 = value }

func ReadA1T5L() uint8       { return raw.A1T5L }
func WriteA1T5L(value uint8) { raw.A1T5L = value }

func ReadA1T5H() uint8       { return raw.A1T5H }
func WriteA1T5H(value uint8) { raw.A1T5H = value }

func ReadA1B5() uint8       { return raw.A1B5 }
func WriteA1B5(value uint8) { raw.A1B5 = value }

func ReadDAS5L() uint8       { return raw.DAS5L }
func WriteDAS5L(value uint8) { raw.DAS5L = value }

func ReadDAS5H() uint8       { return raw.DAS5H }
func WriteDAS5H(value uint8) { raw.DAS5H = value }

func ReadDASB5() uint8       { return raw.DASB5 }
func WriteDASB5(value uint8) { raw.DASB5 = value }

func ReadA2A5L() uint8       { return raw.A2A5L }
func WriteA2A5L(value uint8) { raw.A2A5L = value }

func ReadA2A5H() uint8       { return raw.A2A5H }
func WriteA2A5H(value uint8) { raw.A2A5H = value }

func ReadNTRL5() uint8       { return raw.NTRL5 }
func WriteNTRL5(value uint8) { raw.NTRL5 = value }

// DMA Channel 6

func ReadDMAP6() uint8       { return raw.DMAP6 }
func WriteDMAP6(value uint8) { raw.DMAP6 = value }

func ReadBBAD6() uint8       { return raw.BBAD6 }
func WriteBBAD6(value uint8) { raw.BBAD6 = value }

func ReadA1T6L() uint8       { return raw.A1T6L }
func WriteA1T6L(value uint8) { raw.A1T6L = value }

func ReadA1T6H() uint8       { return raw.A1T6H }
func WriteA1T6H(value uint8) { raw.A1T6H = value }

func ReadA1B6() uint8       { return raw.A1B6 }
func WriteA1B6(value uint8) { raw.A1B6 = value }

func ReadDAS6L() uint8       { return raw.DAS6L }
func WriteDAS6L(value uint8) { raw.DAS6L = value }

func ReadDAS6H() uint8       { return raw.DAS6H }
func WriteDAS6H(value uint8) { raw.DAS6H = value }

func ReadDASB6() uint8       { return raw.DASB6 }
func WriteDASB6(value uint8) { raw.DASB6 = value }

func ReadA2A6L() uint8       { return raw.A2A6L }
func WriteA2A6L(value uint8) { raw.A2A6L = value }

func ReadA2A6H() uint8       { return raw.A2A6H }
func WriteA2A6H(value uint8) { raw.A2A6H = value }

func ReadNTRL6() uint8       { return raw.NTRL6 }
func WriteNTRL6(value uint8) { raw.NTRL6 = value }

// DMA Channel 7

func ReadDMAP7() uint8       { return raw.DMAP7 }
func WriteDMAP7(value uint8) { raw.DMAP7 = value }

func ReadBBAD7() uint8       { return raw.BBAD7 }
func WriteBBAD7(value uint8) { raw.BBAD7 = value }

func ReadA1T7L() uint8       { return raw.A1T7L }
func WriteA1T7L(value uint8) { raw.A1T7L = value }

func ReadA1T7H() uint8       { return raw.A1T7H }
func WriteA1T7H(value uint8) { raw.A1T7H = value }

func ReadA1B7() uint8       { return raw.A1B7 }
func WriteA1B7(value uint8) { raw.A1B7 = value }

func ReadDAS7L() uint8       { return raw.DAS7L }
func WriteDAS7L(value uint8) { raw.DAS7L = value }

func ReadDAS7H() uint8       { return raw.DAS7H }
func WriteDAS7H(value uint8) { raw.DAS7H = value }

func ReadDASB7() uint8       { return raw.DASB7 }
func WriteDASB7(value uint8) { raw.DASB7 = value }

func ReadA2A7L() uint8       { return raw.A2A7L }
func WriteA2A7L(value uint8) { raw.A2A7L = value }

func ReadA2A7H() uint8       { return raw.A2A7H }
func WriteA2A7H(value uint8) { raw.A2A7H = value }

func ReadNTRL7() uint8       { return raw.NTRL7 }
func WriteNTRL7(value uint8) { raw.NTRL7 = value }
