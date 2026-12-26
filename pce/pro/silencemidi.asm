    LDX #5
mute_midi_channel:
    STX @{global.raw.PSG_SELECT}
    STZ @{global.raw.PSG_CONTROL}
    DEX
    BPL mute_midi_channel
    RTS
