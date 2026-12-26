    PHP
    REP #$30

    ; Each 4bpp tile occupies 16 VRAM words and 32 font bytes.
    LDA @{param.tile}
    ASL A
    ASL A
    ASL A
    ASL A
    PHA
    ASL A
    TAX
    PLA
    CLC
    ADC #$1000
    SEP #$20
    STA @{global.raw.VMADDL}
    XBA
    STA @{global.raw.VMADDH}

    LDY #8
snes_load_glyph_plane0:
    LDA @{global.font},X
    STA @{global.raw.VMDATAL}
    STZ @{global.raw.VMDATAH}
    INX
    INX
    DEY
    BNE snes_load_glyph_plane0

    LDY #8
snes_load_glyph_planes23:
    STZ @{global.raw.VMDATAL}
    STZ @{global.raw.VMDATAH}
    DEY
    BNE snes_load_glyph_planes23

    REP #$20
    PLP
    RTS
