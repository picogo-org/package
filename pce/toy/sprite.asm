    PHP
    SEI
    LDA @{param.enabled}
    BEQ pce_sprite_clear

    ; CR bit 3 enables the vertical blank status flag. Keep CPU IRQs masked.
    LDA #5
    STA @{global.raw.VDC_SELECT}
    LDA #$88
    STA @{global.raw.VDC_DATA_LO}
    STZ @{global.raw.VDC_DATA_HI}
    ; Reading the select port returns and clears any pending status.
    LDA @{global.raw.VDC_SELECT}
    LDA #$20
pce_sprite_vblank:
    BIT @{global.raw.VDC_SELECT}
    BEQ pce_sprite_vblank
    ; The selected register is still CR. Restore the normal display setting.
    LDA #$80
    STA @{global.raw.VDC_DATA_LO}
    STZ @{global.raw.VDC_DATA_HI}

    LDX #0
pce_sprite_next:
    LDA @{global.sprite},X
    ORA @{global.sprite+1},X
    ORA @{global.sprite+2},X
    BEQ pce_sprite_advance
    LDA @{global.sprite},X
    CMP #32
    BCS pce_sprite_advance
    LDA @{global.sprite+1},X
    CMP #24
    BCS pce_sprite_advance

    ; BAT word address = (y + 2) * 32 + x.
    STZ @{global.raw.VDC_SELECT}
    CLC
    ADC #2
    TAY
    ASL A
    ASL A
    ASL A
    ASL A
    ASL A
    ORA @{global.sprite},X
    STA @{global.raw.VDC_DATA_LO}
    TYA
    LSR A
    LSR A
    LSR A
    STA @{global.raw.VDC_DATA_HI}
    LDA #2
    STA @{global.raw.VDC_SELECT}
    LDA @{global.sprite+2},X
    AND #$0F
    ORA #$F0
    STA @{global.raw.VDC_DATA_LO}
    LDA #1
    STA @{global.raw.VDC_DATA_HI}
pce_sprite_advance:
    INX
    INX
    INX
    CPX #24
    BNE pce_sprite_next

pce_sprite_clear:
    LDX #23
pce_sprite_clear_next:
    STZ @{global.sprite},X
    DEX
    BPL pce_sprite_clear_next
    PLP
    RTS
