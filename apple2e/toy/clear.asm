; Page 1 has eight 128-byte blocks,
; each with three 40-byte rows followed by eight firmware bytes.
    LDA @{param.value}
    LDX #39
apple2e_toy_clear_screen_column:
    STA @{global.raw.TextPage1},X
    STA @{global.raw.TextPage1+0x28},X
    STA @{global.raw.TextPage1+0x50},X

    STA @{global.raw.TextPage1+0x80},X
    STA @{global.raw.TextPage1+0xA8},X
    STA @{global.raw.TextPage1+0xD0},X

    STA @{global.raw.TextPage1+0x100},X
    STA @{global.raw.TextPage1+0x128},X
    STA @{global.raw.TextPage1+0x150},X

    STA @{global.raw.TextPage1+0x180},X
    STA @{global.raw.TextPage1+0x1A8},X
    STA @{global.raw.TextPage1+0x1D0},X

    STA @{global.raw.TextPage1+0x200},X
    STA @{global.raw.TextPage1+0x228},X
    STA @{global.raw.TextPage1+0x250},X

    STA @{global.raw.TextPage1+0x280},X
    STA @{global.raw.TextPage1+0x2A8},X
    STA @{global.raw.TextPage1+0x2D0},X

    STA @{global.raw.TextPage1+0x300},X
    STA @{global.raw.TextPage1+0x328},X
    STA @{global.raw.TextPage1+0x350},X

    STA @{global.raw.TextPage1+0x380},X
    STA @{global.raw.TextPage1+0x3A8},X
    STA @{global.raw.TextPage1+0x3D0},X
    DEX
    BPL apple2e_toy_clear_screen_column
    RTS
