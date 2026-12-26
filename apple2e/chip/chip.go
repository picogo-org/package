// Package chip exposes Apple IIe soft switches as Go functions.
//
// # Hardware references
//
//   - Memory and display soft switches ([Apple IIe Reference Manual]).
//
// [Apple IIe Reference Manual]: https://applelogic.org/files/AIIEREF.pdf#page=45
package chip

import "github.com/picogo-org/package/apple2e/raw"

// ReadKeyboardData returns the seven-bit key code with the strobe in bit 7.
func ReadKeyboardData() uint8 { return raw.KeyboardData }

// ClearKeyboardStrobe acknowledges a pending key.
func ClearKeyboardStrobe() { raw.KeyboardStrobe = 0 }

// ToggleSpeaker flips the speaker output with one bus read.
func ToggleSpeaker() { _ = raw.Speaker }

func Disable80Store() { raw.Store80Off = 0 }

func Enable80Store() { raw.Store80On = 0 }

func SelectMainRAMForReads() { raw.RAMReadMain = 0 }

// SelectAuxRAMForReads switches reads to auxiliary RAM.
// Run this from unaffected memory or ensure code is mirrored in both banks.
func SelectAuxRAMForReads() { raw.RAMReadAux = 0 }

func SelectMainRAMForWrites() { raw.RAMWriteMain = 0 }

func SelectAuxRAMForWrites() { raw.RAMWriteAux = 0 }

func Select40Columns() { raw.Columns40 = 0 }

func Select80Columns() { raw.Columns80 = 0 }

func SelectPrimaryCharset() { raw.AltCharsetOff = 0 }

func SelectAlternateCharset() { raw.AltCharsetOn = 0 }

func DisableText() { raw.TextOff = 0 }

func EnableText() { raw.TextOn = 0 }

func DisableMixedMode() { raw.MixedOff = 0 }

func EnableMixedMode() { raw.MixedOn = 0 }

func SelectPage1() { raw.Page1 = 0 }

func SelectPage2() { raw.Page2 = 0 }

func SelectLoRes() { raw.LoRes = 0 }

func SelectHiRes() { raw.HiRes = 0 }
