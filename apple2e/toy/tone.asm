; Callable Apple IIe toy tone routine, adapted from demo/apple2e/So/note.asm.
; Inputs are parameter slots. Picogo allocates the scratch bytes in zero page.
; Jump over the tables on entry; every playback path returns with RTS.
    JMP apple2e_toy_tone_play

; ---------------------------------------------------------------------------
; Pitch table: index = note & 0x7F; T = passes between toggles (half-period).
; T = round(500000/(freq*k)), k = 28. Each row is one octave (16 bytes):
;   bytes 0..7 = sharp=0, degrees 0..7; bytes 8..15 = sharp=1, degrees 0..7.
; Degree 0 entries are $00 (sentinel): apple2e_toy_tone_play() uses BEQ apple2e_toy_tone_play_end to skip them.
apple2e_toy_tone_tbl_pit:
    DB $00,$FF,$FF,$FF,$FF,$FF,$FF,$FF,$00,$FF,$FF,$FF,$FF,$FF,$FF,$FF
    DB $00,$FF,$FF,$FF,$FF,$FF,$FF,$FF,$00,$FF,$FF,$FF,$FF,$FF,$FF,$FF
    DB $00,$FF,$F3,$D9,$CD,$B6,$A2,$91,$00,$FF,$E6,$CD,$C1,$AC,$99,$89
    DB $00,$89,$7A,$6C,$66,$5B,$51,$48,$00,$81,$73,$66,$61,$56,$4D,$44
    DB $00,$44,$3D,$36,$33,$2E,$29,$24,$00,$40,$39,$33,$30,$2B,$26,$22
    DB $00,$22,$1E,$1B,$1A,$17,$14,$12,$00,$20,$1D,$1A,$18,$15,$13,$11
    DB $00,$11,$0F,$0E,$0D,$0B,$0A,$09,$00,$10,$0E,$0D,$0C,$0B,$0A,$09
    DB $00,$09,$08,$07,$06,$06,$05,$05,$00,$08,$07,$06,$06,$05,$05,$04
    DB $00,$FF,$FF,$FF,$FF,$FF,$FF,$FF,$00,$FF,$FF,$FF,$FF,$FF,$FF,$FF ;0
    DB $00,$FF,$FF,$FF,$FF,$FF,$FF,$FF,$00,$FF,$FF,$FF,$FF,$FF,$FF,$FF ;1

; ---------------------------------------------------------------------------
; OUT low byte table (index = note & 0x7F).  OUT = round(125000/(k + x/T)).
; k = per-pass cost (~28 cycles incl. JMP), x = toggle cost, T = half-period above.
apple2e_toy_tone_tbl_out_lo:
    DB $00,$6B,$6A,$6A,$69,$68,$67,$66
    DB $00,$6B,$6A,$69,$69,$68,$67,$66
    DB $00,$66,$65,$63,$62,$61,$5F,$5C
    DB $00,$65,$64,$62,$62,$60,$5E,$5B
    DB $00,$5B,$59,$56,$54,$51,$4E,$49
    DB $00,$5A,$57,$54,$53,$4F,$4B,$46
    DB $00,$46,$41,$3C,$3A,$33,$2A,$22
    DB $00,$44,$3F,$3A,$35,$2D,$26,$1D
    DB $00,$1D,$13,$0C,$05,$F2,$E5,$D6
    DB $00,$18,$0C,$05,$FC,$F2,$E5,$D6
    DB $00,$D6,$C4,$AC,$8D,$8D,$63,$63
    DB $00,$C4,$AC,$8D,$8D,$63,$63,$24
    DB $00,$6B,$6B,$6B,$6B,$6B,$6B,$6B ;0
    DB $00,$6B,$6B,$6B,$6B,$6B,$6B,$6B ;1
    DB $00,$6B,$6B,$6B,$6B,$6B,$6B,$6B ;2
    DB $00,$6B,$6B,$6B,$6B,$6B,$6B,$6B ;3

; ---------------------------------------------------------------------------
; OUT high byte table (index = note & 0x7F); OUT is a 16-bit little-endian pair.
apple2e_toy_tone_tbl_out_hi:
    DB $00,$11,$11,$11,$11,$11,$11,$11
    DB $00,$11,$11,$11,$11,$11,$11,$11
    DB $00,$11,$11,$11,$11,$11,$11,$11
    DB $00,$11,$11,$11,$11,$11,$11,$11
    DB $00,$11,$11,$11,$11,$11,$11,$11
    DB $00,$11,$11,$11,$11,$11,$11,$11
    DB $00,$11,$11,$11,$11,$11,$11,$11
    DB $00,$11,$11,$11,$11,$11,$11,$11
    DB $00,$11,$11,$11,$11,$10,$10,$10
    DB $00,$11,$11,$11,$10,$10,$10,$10
    DB $00,$10,$10,$10,$10,$10,$10,$10
    DB $00,$10,$10,$10,$10,$10,$10,$10
    DB $00,$11,$11,$11,$11,$11,$11,$11 ;0
    DB $00,$11,$11,$11,$11,$11,$11,$11 ;1
    DB $00,$11,$11,$11,$11,$11,$11,$11 ;2
    DB $00,$11,$11,$11,$11,$11,$11,$11 ;3

; ---------------------------------------------------------------------------
; Read the note and duration slots and drive the speaker at $C030.
apple2e_toy_tone_play:
    LDA @{param.note}
    BNE apple2e_toy_tone_have_note
    ; ---- note==0: rest (dur>0) or stop (dur==0) ----
    LDY @{param.duration}
    BEQ apple2e_toy_tone_play_end
apple2e_toy_tone__rest_unit:
    ; Nested countdown: 181 iterations, then 48 blocks of 256 iterations.
    ; Including setup and DEY/BNE: 10*12469 + 6*49 + 14 = 124998 cycles
    ; at 1 MHz (one fewer on the final unit, plus rare page-cross cycles).
    ; Use JMP on the hot path so relocation cannot add a cycle per iteration.
    LDA #$B5
    STA @{global.toneScratch+2}                 ; First inner countdown: 181
    LDA #$31
    STA @{global.toneScratch+3}                 ; Outer countdown: 49 blocks
apple2e_toy_tone__rest_delay:
    DEC @{global.toneScratch+2}
    BEQ apple2e_toy_tone__rest_next_block
    JMP apple2e_toy_tone__rest_delay
apple2e_toy_tone__rest_next_block:
    DEC @{global.toneScratch+3}
    BNE apple2e_toy_tone__rest_delay
    DEY
    BNE apple2e_toy_tone__rest_unit
apple2e_toy_tone_play_end:
    RTS

apple2e_toy_tone_have_note:
    AND #$7F
    TAX
    LDA apple2e_toy_tone_tbl_pit,X
    STA @{global.toneScratch+1}                 ; T = passes between toggles
    BEQ apple2e_toy_tone_play_end            ; (degree 0) degrades to a stop
    LDY @{param.duration}
    BEQ apple2e_toy_tone_play_end

    ; Initialize the half-period once per note; preserve phase across duration units.
    LDA @{global.toneScratch+1}
    STA @{global.toneScratch}                 ; T = passes between toggles

apple2e_toy_tone__play_unit:
    LDA apple2e_toy_tone_tbl_out_lo,X
    STA @{global.toneScratch+2}                 ; OUT lo (per-pitch)
    LDA apple2e_toy_tone_tbl_out_hi,X
    STA @{global.toneScratch+3}                 ; OUT hi

apple2e_toy_tone__outer_loop:
    DEC @{global.toneScratch}                 ; passes until next toggle
    BNE apple2e_toy_tone__no_toggle
    LDA $C030               ; toggle speaker (A is a don't-care)
    LDA @{global.toneScratch+1}
    STA @{global.toneScratch}

apple2e_toy_tone__no_toggle:
    ; unit counter OUT-- (16-bit)
    LDA @{global.toneScratch+2}
    BNE apple2e_toy_tone__out_dec
    DEC @{global.toneScratch+3}
apple2e_toy_tone__out_dec:
    DEC @{global.toneScratch+2}
    LDA @{global.toneScratch+2}
    ORA @{global.toneScratch+3}
    BNE apple2e_toy_tone__outer_loop
    ; unit complete
    DEY
    BNE apple2e_toy_tone__play_unit
    RTS
