// Package chip provides direct NES hardware register access.
// Each call reads or writes one byte in raw. Register bit fields, access
// timing, and the order of writes are controlled by the caller.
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
package chip

import "github.com/picogo-org/package/nes/raw"

// PPU Registers

func WritePPUCTRL(value uint8) { raw.PPUCTRL = value }

func WritePPUMASK(value uint8) { raw.PPUMASK = value }

// ReadPPUSTATUS reads PPUSTATUS. Reading PPUSTATUS clears the vertical blank flag and resets the shared PPUSCROLL/PPUADDR write latch.
func ReadPPUSTATUS() uint8 { return raw.PPUSTATUS }

func WriteOAMADDR(value uint8) { raw.OAMADDR = value }

func ReadOAMDATA() uint8       { return raw.OAMDATA }
func WriteOAMDATA(value uint8) { raw.OAMDATA = value }

// WritePPUSCROLL writes PPUSCROLL. Each write supplies one byte to the shared scroll/address latch.
func WritePPUSCROLL(value uint8) { raw.PPUSCROLL = value }

// WritePPUADDR writes PPUADDR. Each write supplies one byte to the shared scroll/address latch.
func WritePPUADDR(value uint8) { raw.PPUADDR = value }

func ReadPPUDATA() uint8       { return raw.PPUDATA }
func WritePPUDATA(value uint8) { raw.PPUDATA = value }

func WriteOAMDMA(value uint8) { raw.OAMDMA = value }

// APU Pulse 1 ($4000-$4003)

func WriteSQ1_VOL(value uint8) { raw.SQ1_VOL = value }

func WriteSQ1_SWEEP(value uint8) { raw.SQ1_SWEEP = value }

func WriteSQ1_LO(value uint8) { raw.SQ1_LO = value }

func WriteSQ1_HI(value uint8) { raw.SQ1_HI = value }

// APU Pulse 2 ($4004-$4007)

func WriteSQ2_VOL(value uint8) { raw.SQ2_VOL = value }

func WriteSQ2_SWEEP(value uint8) { raw.SQ2_SWEEP = value }

func WriteSQ2_LO(value uint8) { raw.SQ2_LO = value }

func WriteSQ2_HI(value uint8) { raw.SQ2_HI = value }

// APU Triangle ($4008-$400B)

func WriteTRI_LINEAR(value uint8) { raw.TRI_LINEAR = value }

func WriteTRI_LO(value uint8) { raw.TRI_LO = value }

func WriteTRI_HI(value uint8) { raw.TRI_HI = value }

// APU Noise ($400C-$400F)

func WriteNOISE_VOL(value uint8) { raw.NOISE_VOL = value }

func WriteNOISE_LO(value uint8) { raw.NOISE_LO = value }

func WriteNOISE_HI(value uint8) { raw.NOISE_HI = value }

// APU DMC ($4010-$4013)

func WriteDMC_FREQ(value uint8) { raw.DMC_FREQ = value }

func WriteDMC_RAW(value uint8) { raw.DMC_RAW = value }

func WriteDMC_ADDR(value uint8) { raw.DMC_ADDR = value }

func WriteDMC_SIZE(value uint8) { raw.DMC_SIZE = value }

// APU Control

// ReadAPU_STATUS reads APU_STATUS. Reading APU_STATUS clears the frame interrupt flag.
func ReadAPU_STATUS() uint8       { return raw.APU_STATUS }
func WriteAPU_STATUS(value uint8) { raw.APU_STATUS = value }

func WriteAPU_FRAME(value uint8) { raw.APU_FRAME = value }

// Controller ports

func ReadJOY1() uint8       { return raw.JOY1 }
func WriteJOY1(value uint8) { raw.JOY1 = value }

// ReadJOY2 reads JOY2. Reads at $4017 access controller 2. Writes use WriteAPU_FRAME.
func ReadJOY2() uint8 { return raw.JOY2 }
