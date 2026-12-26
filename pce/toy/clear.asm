    STZ @{global.raw.VDC_SELECT}
    STZ @{global.raw.VDC_DATA_LO}
    STZ @{global.raw.VDC_DATA_HI}
    LDA #2
    STA @{global.raw.VDC_SELECT}

    ; Logical tile zero is stored as hardware tile $0100.
    LDA #1
    LDX #4
    LDY #0
toy_pce_clear_tilemap:
    STZ @{global.raw.VDC_DATA_LO}
    STA @{global.raw.VDC_DATA_HI}
    INY
    BNE toy_pce_clear_tilemap
    DEX
    BNE toy_pce_clear_tilemap
    RTS
