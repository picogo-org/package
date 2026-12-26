; Bresenham with signed 16-bit error and inclusive endpoints.
    LDA @{global.graphics}
    BNE pce_line_initialize
    RTS
pce_line_initialize:
    LDX #1
    SEC
    LDA @{param.x2}
    SBC @{param.x1}
    BCS pce_line_dx_ready
    LDX #$FF
    EOR #$FF
    ADC #1
pce_line_dx_ready:
    STA @{global.lineDX}
    STX @{global.lineStepX}

    LDX #1
    SEC
    LDA @{param.y2}
    SBC @{param.y1}
    BCS pce_line_dy_ready
    LDX #$FF
    EOR #$FF
    ADC #1
pce_line_dy_ready:
    STA @{global.lineDY}
    STX @{global.lineStepY}

    SEC
    LDA @{global.lineDX}
    SBC @{global.lineDY}
    STA @{global.lineError}
    LDA #0
    SBC #0
    STA @{global.lineError+1}

pce_line_loop:
    LDA @{param.x1}
    CMP #32
    BCS pce_line_advance
    LDY @{param.y1}
    CPY #24
    BCS pce_line_advance
    STZ @{global.raw.VDC_SELECT}
    LDA @{param.y1}
    CLC
    ADC #2
    TAY
    ASL A
    ASL A
    ASL A
    ASL A
    ASL A
    ORA @{param.x1}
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
pce_line_advance:
    LDA @{param.x1}
    CMP @{param.x2}
    BNE pce_line_step
    LDA @{param.y1}
    CMP @{param.y2}
    BNE pce_line_step
    RTS
pce_line_step:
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
    BMI pce_line_check_y
    BNE pce_line_step_x
    CPX #0
    BEQ pce_line_check_y
pce_line_step_x:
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

pce_line_check_y:
    ; Step Y when twiceError - dx is strictly negative.
    SEC
    LDA @{global.lineTwice}
    SBC @{global.lineDX}
    LDA @{global.lineTwice+1}
    SBC #0
    BPL pce_line_next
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
pce_line_next:
    JMP pce_line_loop
