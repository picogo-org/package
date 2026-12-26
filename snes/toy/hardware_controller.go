package toy

// hwReadControllers latches both pads and reads the first nine serial bits.
// Each result packs B, A, Up, Down, Left, and Right into bits 7, 6, 3, 2, 1, and 0.
//
//picogo:asm "controller.asm"
func hwReadControllers() (first, second uint8) { return }
