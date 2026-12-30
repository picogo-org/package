; Bresenham with native 16-bit coordinates and error.
    PHP
    REP #$30
    LDA @{global.graphics}
    AND #$00FF
    BNE snes_line_init
    JMP snes_line_done
snes_line_init:
    STZ @{global.lineCount}
    LDA @{param.x1}
    AND #$00FF
    STA @{global.lineX}
    LDA @{param.y1}
    AND #$00FF
    STA @{global.lineY}
    LDA @{param.x2}
    AND #$00FF
    STA @{global.lineEndX}
    LDA @{param.y2}
    AND #$00FF
    STA @{global.lineEndY}
    LDX #1
    SEC
    LDA @{global.lineEndX}
    SBC @{global.lineX}
    BPL snes_line_dx_ready
    LDX #$FFFF
    EOR #$FFFF
    INC A
snes_line_dx_ready:
    STA @{global.lineDX}
    STX @{global.lineStepX}

    LDX #1
    SEC
    LDA @{global.lineEndY}
    SBC @{global.lineY}
    BPL snes_line_dy_ready
    LDX #$FFFF
    EOR #$FFFF
    INC A
snes_line_dy_ready:
    STA @{global.lineDY}
    STX @{global.lineStepY}
    SEC
    LDA @{global.lineDX}
    SBC @{global.lineDY}
    STA @{global.lineError}

snes_line_loop:
    LDA @{global.lineX}
    CMP #32
    BCS snes_line_advance
    LDA @{global.lineY}
    CMP #24
    BCS snes_line_advance
    ; Tile map word address = $0400 + (y + 2) * 32 + x.
    LDA @{global.lineY}
    AND #$00FF
    ASL A
    ASL A
    ASL A
    ASL A
    ASL A
    CLC
    ADC #$0440
    ORA @{global.lineX}
    LDX @{global.lineCount}
    STA @{global.lineAddresses},X
    INX
    INX
    STX @{global.lineCount}
snes_line_advance:
    LDA @{global.lineX}
    CMP @{global.lineEndX}
    BNE snes_line_step
    LDA @{global.lineY}
    CMP @{global.lineEndY}
    BEQ snes_line_flush

snes_line_step:
    LDA @{global.lineError}
    ASL A
    STA @{global.lineTwice}
    CLC
    ADC @{global.lineDY}
    BMI snes_line_check_y
    BEQ snes_line_check_y
    SEC
    LDA @{global.lineError}
    SBC @{global.lineDY}
    STA @{global.lineError}
    CLC
    LDA @{global.lineX}
    ADC @{global.lineStepX}
    STA @{global.lineX}

snes_line_check_y:
    SEC
    LDA @{global.lineTwice}
    SBC @{global.lineDX}
    BPL snes_line_next
    CLC
    LDA @{global.lineError}
    ADC @{global.lineDX}
    STA @{global.lineError}
    CLC
    LDA @{global.lineY}
    ADC @{global.lineStepY}
    STA @{global.lineY}
snes_line_next:
    JMP snes_line_loop
snes_line_flush:
    LDX @{global.lineCount}
    BEQ snes_line_done
    LDX #0
    SEP #$20
snes_line_vblank_end:
    BIT @{global.raw.HVBJOY}
    BMI snes_line_vblank_end
snes_line_vblank_start:
    BIT @{global.raw.HVBJOY}
    BPL snes_line_vblank_start
snes_line_write:
    LDA @{global.lineAddresses},X
    STA @{global.raw.VMADDL}
    INX
    LDA @{global.lineAddresses},X
    STA @{global.raw.VMADDH}
    LDA @{global.color}
    ORA #$F0
    STA @{global.raw.VMDATAL}
    STZ @{global.raw.VMDATAH}
    INX
    CPX @{global.lineCount}
    BNE snes_line_write
    REP #$20
snes_line_done:
    PLP
    RTS
