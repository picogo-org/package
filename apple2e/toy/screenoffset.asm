; Offset = (y / 8) * 40 + (y & 7) * 128 + x.
    LDA @{param.y}
    LSR A
    LSR A
    LSR A
    TAX

    ; Form the high and low bytes of (y & 7) * 128.
    LDA @{param.y}
    AND #7
    LSR A
    STA @{ret.offset+1}
    LDA #0
    ROR A

    CLC
    ADC apple2e_toy_screen_band_low,X
    STA @{ret.offset}
    LDA @{ret.offset+1}
    ADC apple2e_toy_screen_band_high,X
    STA @{ret.offset+1}

    CLC
    LDA @{ret.offset}
    ADC @{param.x}
    STA @{ret.offset}
    BCC apple2e_toy_screen_offset_done
    INC @{ret.offset+1}
apple2e_toy_screen_offset_done:
    RTS

; Low and high bytes of 40 * band for each possible y / 8.
apple2e_toy_screen_band_low:
    DB $00,$28,$50,$78,$A0,$C8,$F0,$18,$40,$68,$90,$B8,$E0,$08,$30,$58
    DB $80,$A8,$D0,$F8,$20,$48,$70,$98,$C0,$E8,$10,$38,$60,$88,$B0,$D8
apple2e_toy_screen_band_high:
    DB $00,$00,$00,$00,$00,$00,$00,$01,$01,$01,$01,$01,$01,$02,$02,$02
    DB $02,$02,$02,$02,$03,$03,$03,$03,$03,$03,$04,$04,$04,$04,$04,$04
