    LDA #1
    STA @{global.raw.JOYPAD}
    LDA #3                     ; Reset the multitap with SEL held high.
    STA @{global.raw.JOYPAD}
    JSR toy_pce_controller_port
    STA @{ret.first}
    JSR toy_pce_controller_port
    STA @{ret.second}
    RTS

toy_pce_controller_port:
    LDA #1                     ; Read directions and advance if SEL was low.
    STA @{global.raw.JOYPAD}
    NOP
    NOP
    NOP
    NOP
    NOP
    LDA @{global.raw.JOYPAD}
    EOR #$FF
    AND #$0F
    STA @{global.pceDirections}

    STZ @{global.raw.JOYPAD}    ; Read I and II with SEL low.
    NOP
    NOP
    NOP
    NOP
    NOP
    LDA @{global.raw.JOYPAD}
    EOR #$FF
    AND #$03
    ASL A
    ASL A
    ASL A
    ASL A
    ORA @{global.pceDirections}
    RTS
