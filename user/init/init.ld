/* Static W^X ELF64 layout for ring-3 user programs (above 1 GiB kernel map). */
ENTRY(_start)
PHDRS
{
    text PT_LOAD FLAGS(5);   /* PF_R | PF_X */
    rodata PT_LOAD FLAGS(4); /* PF_R */
}
SECTIONS
{
    . = 0x40000000;
    .text : { *(.text*) } :text
    . = ALIGN(4096);
    .rodata : { *(.rodata*) } :rodata
    /DISCARD/ : { *(.eh_frame*) *(.comment*) *(.note*) }
}
