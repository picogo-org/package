    LDA @{param.mode}
    CMP #1
    BNE apple_sprite_clear

    ; 16 * (142 * 7 + 5) + 1 = 15,985 cycles at nominal 1 MHz.
    LDX #16
apple_sprite_delay:
    LDY #142
apple_sprite_delay_inner:
    DEY
    BEQ apple_sprite_delay_next
    JMP apple_sprite_delay_inner
apple_sprite_delay_next:
    DEX
    BNE apple_sprite_delay

    LDX #0
apple_sprite_next:
    LDA @{global.sprite},X
    ORA @{global.sprite+1},X
    ORA @{global.sprite+2},X
    BEQ apple_sprite_advance
    LDA @{global.sprite},X
    CMP #32
    BCS apple_sprite_advance
    LDA @{global.sprite+1},X
    CMP #24
    BCS apple_sprite_advance

    TXA
    PHA
    LDA @{global.sprite+2},X
    AND #$0F
    TAY
    LDA apple_sprite_colors,Y
    PHA
    LDY @{global.sprite+1},X
    LDA @{global.sprite},X
    CLC
    ADC #4
    ADC apple_sprite_rows,Y
    TAX
    TYA
    AND #6
    TAY
    PLA
    CPY #2
    BCC apple_sprite_page0
    BEQ apple_sprite_page1
    CPY #4
    BEQ apple_sprite_page2
    STA @{global.raw.TextPage1+0x300},X
    JMP apple_sprite_restore
apple_sprite_page0:
    STA @{global.raw.TextPage1},X
    JMP apple_sprite_restore
apple_sprite_page1:
    STA @{global.raw.TextPage1+0x100},X
    JMP apple_sprite_restore
apple_sprite_page2:
    STA @{global.raw.TextPage1+0x200},X
apple_sprite_restore:
    PLA
    TAX
apple_sprite_advance:
    INX
    INX
    INX
    CPX #24
    BNE apple_sprite_next

apple_sprite_clear:
    LDX #23
    LDA #0
apple_sprite_clear_next:
    STA @{global.sprite},X
    DEX
    BPL apple_sprite_clear_next
    RTS

apple_sprite_rows:
    DB $00,$80,$00,$80,$00,$80,$00,$80
    DB $28,$A8,$28,$A8,$28,$A8,$28,$A8
    DB $50,$D0,$50,$D0,$50,$D0,$50,$D0
apple_sprite_colors:
    DB $00,$11,$22,$33,$44,$55,$66,$77,$88,$99,$AA,$BB,$CC,$DD,$EE,$FF
