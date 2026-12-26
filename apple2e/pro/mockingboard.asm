    LDA #0
    STA @{ret.found}
    STA @{global.mockingboardPage}
    LDA @{param.slot}
    BEQ pro_mb_missing
    CMP #8
    BCS pro_mb_missing
    CMP #3
    BNE pro_mb_external
    STA $C00A                  ; Select external slot 3 ROM.
pro_mb_external:
    STA $C006                  ; Select external slot ROM/I/O.
    ORA #$C0
    STA @{global.mockingboardPage}
    STA $F9
    LDA #0
    STA $F8
    LDY #3
    JSR pro_mb_probe
    BCC pro_mb_invalid
    LDY #$83
    JSR pro_mb_probe
    BCC pro_mb_invalid
    LDX #0
    JSR pro_mb_init_chip
    LDX #$80
    JSR pro_mb_init_chip
    LDA #1
    STA @{ret.found}
    RTS
pro_mb_invalid:
    LDA #0
    STA @{global.mockingboardPage}
pro_mb_missing:
    RTS

; Probe and restore the VIA register. Carry set means both patterns matched.
pro_mb_probe:
    LDA ($F8),Y
    PHA
    LDA #$55
    STA ($F8),Y
    CMP ($F8),Y
    BNE pro_mb_probe_failed
    LDA #$AA
    STA ($F8),Y
    CMP ($F8),Y
    BNE pro_mb_probe_failed
    SEC
    BCS pro_mb_probe_done
pro_mb_probe_failed:
    CLC
pro_mb_probe_done:
    PLA
    STA ($F8),Y
    RTS

pro_mb_init_chip:
    STX $F8
    LDY #3
    LDA #$FF
    STA ($F8),Y                ; VIA port A is the AY data bus.
    LDY #0
    LDA #0
    STA ($F8),Y                ; Assert reset before enabling control outputs.
    LDY #2
    LDA #7
    STA ($F8),Y
    LDY #0
    LDA #4
    STA ($F8),Y
    LDA #8
    JSR pro_mockingboardWriteFast
    LDA #9
    JSR pro_mockingboardWriteFast
    LDA #10
    JSR pro_mockingboardWriteFast
    LDA #7
    LDY #$38                   ; Enable tones A/B/C and disable noise.
    JMP pro_mockingboardWriteFast

; Assembly entry after successful init: A=register, X=$00/$80, Y=value.
; Preserves X/Y. Uses $F8-$FA as scratch and is not reentrant.
pro_mockingboardWriteFast:
    STY $FA
    PHA
    LDA @{global.mockingboardPage}
    STA $F9
    STX $F8
    LDY #1
    PLA
    STA ($F8),Y
    DEY
    LDA #7
    STA ($F8),Y
    LDA #4
    STA ($F8),Y
    INY
    LDA $FA
    STA ($F8),Y
    DEY
    LDA #6
    STA ($F8),Y
    LDA #4
    STA ($F8),Y
    LDY $FA
    RTS
