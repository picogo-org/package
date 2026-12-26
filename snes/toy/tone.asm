; Tiny SNES SPC700 driver. ARAM $0200..$0618; DP $00..$04.
; CPU ports: F4 request/completion token, F5 packed note, F6 duration.
; F7 becomes $5A after initialization. Timer 0 supplies 64 Hz ticks;
; eight ticks per duration unit = 0.125 seconds. One voice, centered mono.
; BRR sample: one looping 16-sample square wave (2000 Hz at pitch $1000).
; IPL/control/timer reference: Anomie's SPC700 Doc,
; https://raw.githubusercontent.com/gilligan/snesdev/master/docs/spc700.txt
    ORG $0200
    CLRP
    DI
    MOV X,#$EF
    MOV SP,X
    MOV $F1,#$30
    MOV X,#0
    MOV A,#0
snes_toy_clear_dsp:
    MOV $F2,X
    MOV $F3,A
    INC X
    CMP X,#$80
    BNE snes_toy_clear_dsp
    MOV $F2,#$6C ; DSP ECHO register: feedback/volume
    MOV $F3,#$E0
    MOV $F2,#$5C ; DSP KON (key-on) mask
    MOV $F3,#$FF
    MOV $F2,#$0C ; DSP MVOLL (main volume left)
    MOV $F3,#$7F
    MOV $F2,#$1C ; DSP MVOLR (main volume right)
    MOV $F3,#$7F
    MOV $F2,#$00 ; DSP VxVOLL (voice 0 volume left)
    MOV $F3,#$40
    MOV $F2,#$01 ; DSP VxVOLR (voice 0 volume right)
    MOV $F3,#$40
    MOV $F2,#$07 ; DSP VxGAIN (voice 0 gain)
    MOV $F3,#$7F
    MOV $F2,#$5D ; DSP DIR (sample directory page $0600>>8)
    MOV $F3,#$06
    MOV $F2,#$6C
    MOV $F3,#$20
    MOV $FA,#125
    MOV $00,#0
    MOV $F4,#0
    MOV $F7,#$5A
snes_toy_wait_command:
    MOV A,$F4
    CMP A,$00
    BEQ snes_toy_wait_command
    MOV $03,A
    MOV A,$F5
    AND A,#$7F
    MOV $01,A
    MOV X,A
    MOV A,$F6
    MOV $02,A
    MOV $F2,#$4C
    MOV $F3,#0
    MOV $F2,#$5C
    MOV $F3,#1
    MOV A,$02
    BNE snes_toy_check_note
    JMP !snes_toy_complete
snes_toy_check_note:
    MOV A,$01
    AND A,#7
    BEQ snes_toy_duration
    MOV $F2,#$02
    MOV A,!snes_toy_pitch_lo+X
    MOV $F3,A
    MOV $F2,#$03
    MOV A,!snes_toy_pitch_hi+X
    MOV $F3,A
    MOV $F2,#$5C
    MOV $F3,#0
    MOV $F2,#$4C
    MOV $F3,#1
    ; Allow at least five DSP sample clocks for key-on before clearing KON.
    MOV X,#64
snes_toy_keyon_delay:
    DEC X
    BNE snes_toy_keyon_delay
    MOV $F2,#$4C
    MOV $F3,#0
snes_toy_duration:
    MOV $F1,#0
    MOV A,$FD
    MOV $04,#8
    MOV $F1,#1
snes_toy_wait_timer:
    MOV A,$FD
    BEQ snes_toy_wait_timer
    MOV X,A
snes_toy_consume_tick:
    DEC $04
    BNE snes_toy_next_tick
    DEC $02
    BEQ snes_toy_complete
    MOV $04,#8
snes_toy_next_tick:
    DEC X
    BNE snes_toy_consume_tick
    BRA snes_toy_wait_timer
snes_toy_complete:
    MOV $F1,#0
    MOV $F2,#$5C
    MOV $F3,#1
    MOV A,$03
    MOV $00,A
    MOV $F4,A
    JMP !snes_toy_wait_command
snes_toy_pitch_lo:
    DB 0,33,38,42,45,50,56,63,0,35,40,45,47,53,60,67
    DB 0,67,75,84,89,100,113,126,0,71,80,89,95,106,119,134
    DB 0,134,150,169,179,201,225,253,0,142,159,179,189,213,239,12
    DB 0,12,45,82,102,145,195,250,0,28,63,102,123,169,221,24
    DB 0,24,89,163,203,35,133,243,0,56,125,203,246,83,187,48
    DB 0,48,179,70,150,70,10,231,0,111,250,150,235,165,117,95
    DB 0,95,102,140,45,139,20,206,0,223,245,45,215,74,235,190
    DB 0,190,203,25,90,22,41,156,0,189,234,90,174,148,214,125
snes_toy_pitch_hi:
    DB 0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0
    DB 0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0
    DB 0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,1
    DB 0,1,1,1,1,1,1,1,0,1,1,1,1,1,1,2
    DB 0,2,2,2,2,3,3,3,0,2,2,2,2,3,3,4
    DB 0,4,4,5,5,6,7,7,0,4,4,5,5,6,7,8
    DB 0,8,9,10,11,12,14,15,0,8,9,11,11,13,14,16
    DB 0,16,18,21,22,25,28,31,0,17,19,22,23,26,29,33
; Sample directory entry: start and loop addresses, little endian.
    ORG $0600
    DB $10,$06,$10,$06
    ORG $0610
snes_toy_brr_sample:
    DB $B3,$77,$77,$77,$77,$99,$99,$99,$99
