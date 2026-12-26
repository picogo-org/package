// Package raw maps Apple IIe text memory and display soft switches. This is a minimal subset covering only what chip/toy need.
//
// # Hardware references
//
//   - Memory and display soft switches ([Apple IIe Reference Manual]).
//
// [Apple IIe Reference Manual]: https://applelogic.org/files/AIIEREF.pdf#page=45
package raw

// TextPage1 contains the interleaved 40-column text screen, including holes.
var TextPage1 [1024]uint8 //picogo:sfr 0x0400

// Write any value to these soft switches to select the indicated mode.
var Store80Off uint8    //picogo:sfr 0xC000
var Store80On uint8     //picogo:sfr 0xC001
var RAMReadMain uint8   //picogo:sfr 0xC002
var RAMReadAux uint8    //picogo:sfr 0xC003
var RAMWriteMain uint8  //picogo:sfr 0xC004
var RAMWriteAux uint8   //picogo:sfr 0xC005
var Columns40 uint8     //picogo:sfr 0xC00C
var Columns80 uint8     //picogo:sfr 0xC00D
var AltCharsetOff uint8 //picogo:sfr 0xC00E
var AltCharsetOn uint8  //picogo:sfr 0xC00F
var TextOff uint8       //picogo:sfr 0xC050
var TextOn uint8        //picogo:sfr 0xC051
var MixedOff uint8      //picogo:sfr 0xC052
var MixedOn uint8       //picogo:sfr 0xC053
var Page1 uint8         //picogo:sfr 0xC054
var Page2 uint8         //picogo:sfr 0xC055
var LoRes uint8         //picogo:sfr 0xC056
var HiRes uint8         //picogo:sfr 0xC057

// KeyboardData returns a seven-bit key code with bit 7 set when a key is pending.
// Intentional address alias: reads at $C000 access the keyboard, while
// writes select Store80Off. SFR accesses are volatile address accesses and
// must not be coalesced by the backend.
var KeyboardData uint8 //picogo:sfr 0xC000

// Writing any value to KeyboardStrobe acknowledges the pending key.
var KeyboardStrobe uint8 //picogo:sfr 0xC010

// Reading Speaker toggles the speaker output.
var Speaker uint8 //picogo:sfr 0xC030
