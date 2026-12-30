    LDA @{param.enabled}
    BEQ nes_sprite_clear
    ; Discard any pending vertical blank flag so a late call waits for the next one.
    BIT @{global.raw.PPUSTATUS}
nes_sprite_vblank:
    BIT @{global.raw.PPUSTATUS}
    BPL nes_sprite_vblank

    LDX #0
nes_sprite_next:
    LDA @{global.sprite},X
    INX
    ORA @{global.sprite},X
    INX
    ORA @{global.sprite},X
    BEQ nes_sprite_advance
    DEX
    DEX
    LDA @{global.sprite},X
    CMP #32
    BCS nes_sprite_skip
    INX
    LDA @{global.sprite},X
    DEX
    CMP #24
    BCS nes_sprite_skip
    CLC
    ADC #3
    TAY
    LSR A
    LSR A
    LSR A
    ORA #$20
    STA @{global.raw.PPUADDR}
    TYA
    ASL A
    ASL A
    ASL A
    ASL A
    ASL A
    ORA @{global.sprite},X
    STA @{global.raw.PPUADDR}
    INX
    INX
    LDA @{global.sprite},X
    AND #$0F
    TAY
    LDA @{global.palette},Y
    ORA #$F0
    STA @{global.raw.PPUDATA}
    JMP nes_sprite_advance
nes_sprite_skip:
    INX
    INX
nes_sprite_advance:
    INX
    CPX #24
    BNE nes_sprite_next

    ; Restore the drawing nametable, scroll and mask after the VRAM writes.
    LDA #0
    STA @{global.raw.PPUSCROLL}
    STA @{global.raw.PPUSCROLL}
    LDA #$10
    STA @{global.raw.PPUCTRL}
    LDA #$0A
    STA @{global.raw.PPUMASK}

nes_sprite_clear:
    LDX #23
    LDA #0
nes_sprite_clear_next:
    STA @{global.sprite},X
    DEX
    BPL nes_sprite_clear_next
    RTS
