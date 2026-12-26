    ; Reset the shared address latch, then select nametable zero.
    LDA @{global.raw.PPUSTATUS}
    LDA #$20
    STA @{global.raw.PPUADDR}
    LDA #0
    STA @{global.raw.PPUADDR}
    LDX #4
    LDY #0
toy_nes_clear_nametable:
    STA @{global.raw.PPUDATA}
    INY
    BNE toy_nes_clear_nametable
    DEX
    BNE toy_nes_clear_nametable
    RTS
