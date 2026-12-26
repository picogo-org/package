package toy

// hwReadControllers scans the first two ports of a standard two-button multitap.
// Held buttons are set in bits 5–0: II, I, Left, Down, Right, Up.
// A directly connected pad can echo its state in both results.
//
//picogo:asm "controller.asm"
func hwReadControllers() (first, second uint8) { return }

var pceDirections uint8
