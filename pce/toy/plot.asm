    LDA @{global.graphics}
    BEQ pce_plot_done
    LDA @{param.x}
    CMP #32
    BCS pce_plot_done
    LDA @{param.y}
    CMP #24
    BCS pce_plot_done
    STZ @{global.raw.VDC_SELECT}
    LDA @{param.y}
    CLC
    ADC #2
    TAY
    ASL A
    ASL A
    ASL A
    ASL A
    ASL A
    ORA @{param.x}
    STA @{global.raw.VDC_DATA_LO}
    TYA
    LSR A
    LSR A
    LSR A
    STA @{global.raw.VDC_DATA_HI}
    LDA #2
    STA @{global.raw.VDC_SELECT}
    LDA @{global.color}
    ORA #$F0
    STA @{global.raw.VDC_DATA_LO}
    LDA #1
    STA @{global.raw.VDC_DATA_HI}
pce_plot_done:
    RTS
