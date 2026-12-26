    PHP
    REP #$10
    SEP #$20
    LDA #1
    STA @{global.raw.JOYWR}
    STZ @{global.raw.JOYWR}
    LDX #8
toy_snes_controller_read:
    LDA @{global.raw.JOYA}
    LSR A
    ROL @{ret.first}
    LDA @{global.raw.JOYB}
    LSR A
    ROL @{ret.second}
    DEX
    BNE toy_snes_controller_read

    ; The ninth bit is A. Put it in Y's slot and discard Select/Start.
    LDA @{global.raw.JOYA}
    LSR A
    LDA @{ret.first}
    AND #$8F
    BCC toy_snes_controller_second
    ORA #$40
toy_snes_controller_second:
    STA @{ret.first}
    LDA @{global.raw.JOYB}
    LSR A
    LDA @{ret.second}
    AND #$8F
    BCC toy_snes_controller_done
    ORA #$40
toy_snes_controller_done:
    STA @{ret.second}
    PLP
    RTS
