; Bresenham with signed 16-bit error and inclusive endpoints.
    LDA @{global.dispmode}
    CMP #1
    BEQ apple2e_line_initialize
    RTS
apple2e_line_initialize:
    LDA @{global.color}
    AND #$0F
    TAY
    LDA apple2e_line_colors,Y
    STA @{global.linePair}

    LDX #1
    SEC
    LDA @{param.x2}
    SBC @{param.x1}
    BCS apple2e_line_dx_ready
    LDX #$FF
    EOR #$FF
    ADC #1
apple2e_line_dx_ready:
    STA @{global.lineDX}
    STX @{global.lineStepX}

    LDX #1
    SEC
    LDA @{param.y2}
    SBC @{param.y1}
    BCS apple2e_line_dy_ready
    LDX #$FF
    EOR #$FF
    ADC #1
apple2e_line_dy_ready:
    STA @{global.lineDY}
    STX @{global.lineStepY}

    SEC
    LDA @{global.lineDX}
    SBC @{global.lineDY}
    STA @{global.lineError}
    LDA #0
    SBC #0
    STA @{global.lineError+1}

apple2e_line_loop:
    LDA @{param.x1}
    CMP #32
    BCS apple2e_line_advance
    LDY @{param.y1}
    CPY #24
    BCS apple2e_line_advance
    LDA @{param.x1}
    CLC
    ADC apple2e_line_row_low,Y
    TAX
    TYA
    AND #6
    TAY
    LDA @{global.linePair}
    CPY #2
    BCC apple2e_line_page0
    BEQ apple2e_line_page1
    CPY #4
    BEQ apple2e_line_page2
    STA @{global.raw.TextPage1+0x300},X
    JMP apple2e_line_plot_done
apple2e_line_page0:
    STA @{global.raw.TextPage1},X
    JMP apple2e_line_plot_done
apple2e_line_page1:
    STA @{global.raw.TextPage1+0x100},X
    JMP apple2e_line_plot_done
apple2e_line_page2:
    STA @{global.raw.TextPage1+0x200},X
apple2e_line_plot_done:
apple2e_line_advance:
    LDA @{param.x1}
    CMP @{param.x2}
    BNE apple2e_line_step
    LDA @{param.y1}
    CMP @{param.y2}
    BNE apple2e_line_step
    RTS
apple2e_line_step:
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
    BMI apple2e_line_check_y
    BNE apple2e_line_step_x
    CPX #0
    BEQ apple2e_line_check_y
apple2e_line_step_x:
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

apple2e_line_check_y:
    ; Step Y when twiceError - dx is strictly negative.
    SEC
    LDA @{global.lineTwice}
    SBC @{global.lineDX}
    LDA @{global.lineTwice+1}
    SBC #0
    BPL apple2e_line_next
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
apple2e_line_next:
    JMP apple2e_line_loop

apple2e_line_row_low:
    DB $04,$84,$04,$84,$04,$84,$04,$84
    DB $2c,$ac,$2c,$ac,$2c,$ac,$2c,$ac
    DB $54,$d4,$54,$d4,$54,$d4,$54,$d4
apple2e_line_colors:
    DB $00,$11,$22,$33,$44,$55,$66,$77,$88,$99,$AA,$BB,$CC,$DD,$EE,$FF
