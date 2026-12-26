    LDX @{param.register}
    LDA @{param.value}

; Assembly entry: X = offset from $4000, A = value. Preserves A/X/Y.
pro_apuWriteFast:
    CPX #$14
    BCC pro_apu_write
    CPX #$15
    BEQ pro_apu_write
    CPX #$17
    BNE pro_apu_done
pro_apu_write:
    STA $4000,X
pro_apu_done:
    RTS
