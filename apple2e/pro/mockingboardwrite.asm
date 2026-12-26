    LDA @{global.mockingboardPage}
    BEQ pro_mb_write_done
    LDA @{param.chip}
    CMP #2
    BCS pro_mb_write_done
    LSR A
    LDX #0
    BCC pro_mb_write_left
    LDX #$80
pro_mb_write_left:
    LDA @{param.register}
    CMP #16
    BCS pro_mb_write_done
    LDY @{param.value}
    JMP pro_mockingboardWriteFast
pro_mb_write_done:
    RTS
