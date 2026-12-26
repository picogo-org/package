    LDA @{param.command}
    AND #$60
    BEQ midi_tone
    LDY #0
    CMP #$40
    BCS midi_chip
    LDA @{param.command}
    AND #3
    BIT @{param.command}
    BPL midi_level
    ORA #4
midi_level:
    TAX
    LDY midi_levels,X
    JMP midi_chip
midi_tone:
    LDY @{param.value}
midi_chip:
    LDX #0
    LDA @{param.command}
    BPL midi_register
    LDX #$80
midi_register:
    AND #15
    JMP pro_mockingboardWriteFast

midi_levels:
    DB 11,10,9,9,9,10,10,10
