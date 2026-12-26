package chip

// EnableInterrupts clears the CPU's mask for maskable interrupts.
func EnableInterrupts() { setInterrupts(true) }

// DisableInterrupts sets the CPU's mask for maskable interrupts.
func DisableInterrupts() { setInterrupts(false) }

//picogo:asm "interrupts.asm"
func setInterrupts(enabled bool) {}
