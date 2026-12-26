package toy

// hwReadController reads controller 1. Bits 7 through 0 are A, B, Select,
// Start, Up, Down, Left, and Right, respectively.
func hwReadController() uint8 {
	first, _ := hwReadControllers()
	return first
}

// hwReadControllers latches both controllers together and reads their reports.
// Each report uses the same bit order as hwReadController.
//
//picogo:asm "controller.asm"
func hwReadControllers() (first, second uint8) { return }
