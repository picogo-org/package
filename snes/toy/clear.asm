    ; Select VRAM word $0400 and write 1024 zero tiles.
    PHP
    REP #$10
    SEP #$20
    STZ @{global.raw.VMADDL}
    LDA #$04
    STA @{global.raw.VMADDH}
    LDA #$00
    LDX #1024
toy_snes_clear_tilemap:
    STA @{global.raw.VMDATAL}
    STA @{global.raw.VMDATAH}
    DEX
    BNE toy_snes_clear_tilemap
    REP #$20
    PLP
    RTS
