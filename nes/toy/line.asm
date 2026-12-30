; Bresenham with signed 16-bit error and inclusive endpoints.
    LDA @{global.graphics}
    BNE nes_line_initialize
    RTS
nes_line_initialize:
    LDA #0
    STA @{global.lineCount}
    LDX #1
    SEC
    LDA @{param.x2}
    SBC @{param.x1}
    BCS nes_line_dx_ready
    LDX #$FF
    EOR #$FF
    ADC #1
nes_line_dx_ready:
    STA @{global.lineDX}
    STX @{global.lineStepX}

    LDX #1
    SEC
    LDA @{param.y2}
    SBC @{param.y1}
    BCS nes_line_dy_ready
    LDX #$FF
    EOR #$FF
    ADC #1
nes_line_dy_ready:
    STA @{global.lineDY}
    STX @{global.lineStepY}

    SEC
    LDA @{global.lineDX}
    SBC @{global.lineDY}
    STA @{global.lineError}
    LDA #0
    SBC #0
    STA @{global.lineError+1}

nes_line_loop:
    LDA @{param.x1}
    CMP #32
    BCS nes_line_advance
    LDY @{param.y1}
    CPY #24
    BCS nes_line_advance
    LDX @{global.lineCount}
    LDA @{param.y1}
    CLC
    ADC #3
    TAY
    LSR A
    LSR A
    LSR A
    ORA #$20
    STA @{global.lineAddrHigh},X
    TYA
    ASL A
    ASL A
    ASL A
    ASL A
    ASL A
    ORA @{param.x1}
    STA @{global.lineAddrLow},X
    INC @{global.lineCount}
nes_line_advance:
    LDA @{param.x1}
    CMP @{param.x2}
    BNE nes_line_step
    LDA @{param.y1}
    CMP @{param.y2}
    BNE nes_line_step
    JMP nes_line_flush
nes_line_step:
    LDA @{global.lineError}
    ASL A
    STA @{global.lineTwice}
    LDA @{global.lineError+1}
    ROL A
    STA @{global.lineTwice+1}

    ; Step X when twiceError + dy is strictly positive.
    CLC
    LDA @{global.lineTwice}
    ADC @{global.lineDY}
    TAX
    LDA @{global.lineTwice+1}
    ADC #0
    BMI nes_line_check_y
    BNE nes_line_step_x
    CPX #0
    BEQ nes_line_check_y
nes_line_step_x:
    SEC
    LDA @{global.lineError}
    SBC @{global.lineDY}
    STA @{global.lineError}
    LDA @{global.lineError+1}
    SBC #0
    STA @{global.lineError+1}
    CLC
    LDA @{param.x1}
    ADC @{global.lineStepX}
    STA @{param.x1}

nes_line_check_y:
    ; Step Y when twiceError - dx is strictly negative.
    SEC
    LDA @{global.lineTwice}
    SBC @{global.lineDX}
    LDA @{global.lineTwice+1}
    SBC #0
    BPL nes_line_next
    CLC
    LDA @{global.lineError}
    ADC @{global.lineDX}
    STA @{global.lineError}
    LDA @{global.lineError+1}
    ADC #0
    STA @{global.lineError+1}
    CLC
    LDA @{param.y1}
    ADC @{global.lineStepY}
    STA @{param.y1}
nes_line_next:
    JMP nes_line_loop

nes_line_flush:
    LDX @{global.lineCount}
    BEQ nes_line_done
    LDA @{global.color}
    ORA #$F0
    TAY
    LDX #0
    ; Discard a pending vertical blank flag so the write starts in the next vertical blank.
    BIT @{global.raw.PPUSTATUS}
nes_line_vblank:
    BIT @{global.raw.PPUSTATUS}
    BPL nes_line_vblank
    ; The status read reset the address latch.
nes_line_write:
    LDA @{global.lineAddrHigh},X
    STA @{global.raw.PPUADDR}
    LDA @{global.lineAddrLow},X
    STA @{global.raw.PPUADDR}
    STY @{global.raw.PPUDATA}
    INX
    CPX @{global.lineCount}
    BNE nes_line_write

    BIT @{global.raw.PPUSTATUS}
    LDA #0
    STA @{global.raw.PPUSCROLL}
    STA @{global.raw.PPUSCROLL}
    LDA #$10
    STA @{global.raw.PPUCTRL}
    LDA #$0A
    STA @{global.raw.PPUMASK}
nes_line_done:
    RTS
