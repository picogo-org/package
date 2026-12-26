    LDA #1
    STA @{global.raw.JOY1}
    LDA #0
    STA @{global.raw.JOY1}
    LDX #8
; Eight rotates replace all bits in each return slot.
toy_nes_controller_read:
    LDA @{global.raw.JOY1}
    LSR A
    ROL @{ret.first}
    LDA @{global.raw.JOY2}
    LSR A
    ROL @{ret.second}
    DEX
    BNE toy_nes_controller_read
    RTS
