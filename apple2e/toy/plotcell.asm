; The caller supplies a cell in the 40 by 24 display.
    LDA @{param.color}
    AND #$0F
    TAY
    LDA apple2e_toy_cell_colors,Y
    PHA
    LDY @{param.y}
    LDA @{param.x}
    CLC
    ADC apple2e_toy_cell_row_low,Y
    TAX
    TYA
    AND #6
    TAY
    PLA
    CPY #2
    BCC apple2e_toy_cell_page0
    BEQ apple2e_toy_cell_page1
    CPY #4
    BEQ apple2e_toy_cell_page2
    STA @{global.raw.TextPage1+0x300},X
    JMP apple2e_toy_cell_plot_done
apple2e_toy_cell_page0:
    STA @{global.raw.TextPage1},X
    JMP apple2e_toy_cell_plot_done
apple2e_toy_cell_page1:
    STA @{global.raw.TextPage1+0x100},X
    JMP apple2e_toy_cell_plot_done
apple2e_toy_cell_page2:
    STA @{global.raw.TextPage1+0x200},X
apple2e_toy_cell_plot_done:
    RTS
apple2e_toy_cell_row_low:
    DB $00,$80,$00,$80,$00,$80,$00,$80
    DB $28,$a8,$28,$a8,$28,$a8,$28,$a8
    DB $50,$d0,$50,$d0,$50,$d0,$50,$d0
apple2e_toy_cell_colors:
    DB $00,$11,$22,$33,$44,$55,$66,$77,$88,$99,$AA,$BB,$CC,$DD,$EE,$FF
