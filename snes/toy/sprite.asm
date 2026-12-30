    PHP
    REP #$10
    SEP #$20
    LDA @{param.enabled}
    BEQ snes_sprite_clear

    ; Start a fresh vertical blank so the full window is available for the batch.
snes_sprite_vblank_end:
    BIT @{global.raw.HVBJOY}
    BMI snes_sprite_vblank_end
snes_sprite_vblank_begin:
    BIT @{global.raw.HVBJOY}
    BPL snes_sprite_vblank_begin

    LDX #0
snes_sprite_next:
    LDA @{global.sprite},X
    ORA @{global.sprite+1},X
    ORA @{global.sprite+2},X
    BEQ snes_sprite_advance
    LDA @{global.sprite},X
    CMP #32
    BCS snes_sprite_advance
    LDA @{global.sprite+1},X
    CMP #24
    BCS snes_sprite_advance

    ; Tile map word address = $0400 + (y + 2) * 32 + x.
    REP #$20
    AND #$00FF
    ASL A
    ASL A
    ASL A
    ASL A
    ASL A
    CLC
    ADC #$0440
    SEP #$20
    ORA @{global.sprite},X
    STA @{global.raw.VMADDL}
    XBA
    STA @{global.raw.VMADDH}
    LDA @{global.sprite+2},X
    AND #$0F
    ORA #$F0
    STA @{global.raw.VMDATAL}
    STZ @{global.raw.VMDATAH}

snes_sprite_advance:
    INX
    INX
    INX
    CPX #24
    BNE snes_sprite_next

snes_sprite_clear:
    LDX #23
snes_sprite_clear_next:
    STZ @{global.sprite},X
    DEX
    BPL snes_sprite_clear_next
    PLP
    RTS
