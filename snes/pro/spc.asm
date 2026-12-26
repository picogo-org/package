; Standalone SPC700 player. The CPU uploads the driver and score at $0200.
; The driver ends at $060F. The data block starts at $0610 with the BRR
; sample, followed by the score at $0620.
; Timer 0 ticks at 8000/133 Hz. Each score record contains a delay, write
; count and register/value pairs for five looping BRR voices.
    ORG $0200
    CLRP
    DI
    MOV X,#$EF
    MOV SP,X
    MOV $F1,#$30
    MOV $05,#0
reset_player:
    MOV $F1,#0
    MOV X,#0
    MOV A,#0
clear_dsp:
    MOV $F2,X
    MOV $F3,A
    INC X
    CMP X,#$80
    BNE clear_dsp

    MOV $F2,#$6C
    MOV $F3,#$E0
    MOV $F2,#$0C
    MOV $F3,#$60
    MOV $F2,#$1C
    MOV $F3,#$60
    MOV $F2,#$5D
    MOV $F3,#$06

    MOV $F2,#$6C
    MOV $F3,#$20
    MOV $F2,#$4C
    MOV $F3,#$1F
    MOV X,#64
key_on_delay:
    DEC X
    BNE key_on_delay
    MOV $F2,#$4C
    MOV $F3,#0
    MOV $FA,#133
    MOV $F1,#1
    MOV $F7,#$5A

start_score:
    MOV $00,#$20
    MOV $01,#$06
read_delay:
    MOV Y,#0
    MOV A,[$00]+Y
    CMP A,#$FF
    BEQ start_score
    MOV $02,A
    CMP A,#0
    BEQ read_writes
wait_tick:
    ; CPU port 0 carries a changing restart token. Keep the last one
    ; across a rewind so a single request cannot restart the player twice.
    MOV A,$F4
    CMP A,$05
    BEQ poll_timer
    MOV $05,A
    BRA reset_player
poll_timer:
    MOV A,$FD
    BEQ wait_tick
    DEC $02
    BNE wait_tick
read_writes:
    MOV Y,#1
    MOV A,[$00]+Y
    MOV $03,A
    INC Y
next_write:
    MOV A,$03
    BEQ next_record
    MOV A,[$00]+Y
    MOV $F2,A
    INC Y
    MOV A,[$00]+Y
    MOV $F3,A
    INC Y
    DEC $03
    BRA next_write
next_record:
    MOV $04,Y
    MOV A,$00
    CLRC
    ADC A,$04
    MOV $00,A
    BCC read_delay
    INC $01
    BRA read_delay

; The sample begins at $0610 in the separately uploaded data block.
    ORG $0600
    DB $10,$06,$10,$06
    ORG $060F
    DB 0
