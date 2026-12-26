; Native startup, then initialize the SPC700 before entering main.
    SEI
    CLD
    CLC
    XCE
    REP #$30
    LDA #$0000
    SEP #$20
    PHA
    REP #$20
    PLB
    TCD
    LDX #$01FF
    TXS
    SEP #$20
    STZ $4200
    STZ $420B
    STZ $420C
    LDA #$80
    STA $2100
    REP #$20
    JSR toy_hwInitSPC700
    JMP main
