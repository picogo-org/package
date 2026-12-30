    LDA @{global.graphics}
    BEQ nes_plot_done
    LDA @{param.x}
    CMP #32
    BCS nes_plot_done
    LDA @{param.y}
    CMP #24
    BCS nes_plot_done
    ; Discard a pending vertical blank flag so the write starts in the next vertical blank.
    BIT @{global.raw.PPUSTATUS}
nes_plot_vblank:
    BIT @{global.raw.PPUSTATUS}
    BPL nes_plot_vblank

    LDA @{param.y}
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
    ORA @{param.x}
    STA @{global.raw.PPUADDR}
    LDA @{global.color}
    ORA #$F0
    STA @{global.raw.PPUDATA}

    ; Restore the drawing nametable, scroll and mask after the VRAM write.
    BIT @{global.raw.PPUSTATUS}
    LDA #0
    STA @{global.raw.PPUSCROLL}
    STA @{global.raw.PPUSCROLL}
    LDA #$10
    STA @{global.raw.PPUCTRL}
    LDA #$0A
    STA @{global.raw.PPUMASK}
nes_plot_done:
    RTS
