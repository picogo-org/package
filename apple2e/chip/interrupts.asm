    PHP
    LDA @{param.enabled}
    BEQ chip_disable_irq
    PLP
    CLI
    RTS
chip_disable_irq:
    PLP
    SEI
    RTS
