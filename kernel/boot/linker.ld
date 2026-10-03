/* Kiwi boot image layout. GO_LOAD is supplied with --defsym at build time. */
ENTRY(_start)
SECTIONS
{
    . = 0x100000;
    .boot : {
        KEEP(*(.multiboot))
        *(.boot.text)
        *(.boot.data)
        . = ALIGN(4096);
        *(.boot.bss)
    }

    . = GO_LOAD;
    .goimage : { *(.goimage) }

    /DISCARD/ : { *(.note*) *(.comment*) }
}
