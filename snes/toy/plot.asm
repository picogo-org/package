    PHP
    REP #$20
    LDA @{global.graphics}
    AND #$00FF
    BEQ snes_plot_done
    LDA @{param.x}
    AND #$00FF
    CMP #32
    BCS snes_plot_done
    LDA @{param.y}
    AND #$00FF
    CMP #24
    BCS snes_plot_done
    ; Wait for the start of a new vertical blank, even if already in one.
    SEP #$20
snes_plot_vblank_end:
    BIT @{global.raw.HVBJOY}
    BMI snes_plot_vblank_end
snes_plot_vblank_start:
    BIT @{global.raw.HVBJOY}
    BPL snes_plot_vblank_start
    REP #$20

    ; Tile map word address = $0400 + (y + 2) * 32 + x.
    LDA @{param.y}
    AND #$00FF
    ASL A
    ASL A
    ASL A
    ASL A
    ASL A
    CLC
    ADC #$0440
    SEP #$20
    ORA @{param.x}
    STA @{global.raw.VMADDL}
    XBA
    STA @{global.raw.VMADDH}
    LDA @{global.color}
    ORA #$F0
    STA @{global.raw.VMDATAL}
    STZ @{global.raw.VMDATAH}
    REP #$20
snes_plot_done:
    PLP
    RTS
