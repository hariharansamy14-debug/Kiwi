/* Static W^X ELF64 layout for ring-3 isolation fault test (code only). */
ENTRY(_start)
PHDRS
{
    text PT_LOAD FLAGS(5); /* PF_R | PF_X */
}
SECTIONS
{
    . = 0x40000000;
    .text : { *(.text*) } :text
    /DISCARD/ : { *(.eh_frame*) *(.comment*) *(.note*) }
}
