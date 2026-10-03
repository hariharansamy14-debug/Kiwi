/*
 * Kiwi Kernel - boot stub (x86_64, Multiboot v1)
 *
 * The bootloader (QEMU's -kernel loader, GRUB, ...) enters here in 32-bit
 * protected mode, paging off, with EAX = 0x2BADB002 and EBX = pointer to the
 * Multiboot information structure.
 *
 * This stub does the minimum needed to run Go code:
 *   1. build identity-mapped page tables for the first 1 GiB (2 MiB pages)
 *   2. enable PAE, SSE, long mode, paging
 *   3. load a 64-bit GDT and far-jump into 64-bit code
 *   4. zero the Go image's BSS
 *   5. jump to the Go entry point with RDI=magic, RSI=multiboot info
 *
 * Build-time symbols supplied by the linker (--defsym):
 *   GO_ENTRY     address of the Go entry point (_rt0_kiwi)
 *   GO_BSS_START first byte of Go image zero-initialised data
 *   GO_BSS_END   one past the last byte of Go image zero-initialised data
 */

.set MB_MAGIC,    0x1BADB002
.set MB_FLAGS,    0x00010003            /* bit0 page-align, bit1 meminfo, bit16 address fields */
.set MB_CHECKSUM, -(MB_MAGIC + MB_FLAGS)
.set KERNEL_LOAD, 0x100000

.section .multiboot, "a"
.align 4
mb_header:
    .long MB_MAGIC
    .long MB_FLAGS
    .long MB_CHECKSUM
    .long mb_header          /* header_addr   */
    .long KERNEL_LOAD        /* load_addr     (file offset 0 == KERNEL_LOAD) */
    .long 0                  /* load_end_addr (0 = load the whole file)      */
    .long GO_BSS_END         /* bss_end_addr  */
    .long _start             /* entry_addr    */

.section .boot.text, "ax"
.code32
.global _start
_start:
    cli
    cld
    mov  %eax, %edi                 /* keep magic in EDI, info pointer in ESI */
    mov  %ebx, %esi
    mov  $boot_stack_top, %esp

    /* Debug breadcrumb: 'K' on COM1. QEMU's UART accepts this uninitialised. */
    mov  $0x3F8, %dx
    mov  $'K', %al
    out  %al, %dx

    cmp  $0x2BADB002, %edi
    jne  bad_magic

    /* ---- page tables: zero them, then fill ---- */
    push %edi
    mov  $pml4, %edi
    xor  %eax, %eax
    mov  $(3 * 4096 / 4), %ecx
    rep  stosl
    pop  %edi

    movl $pdpt, %eax
    orl  $0x3, %eax                 /* present | writable */
    movl %eax, pml4
    movl $pd, %eax
    orl  $0x3, %eax
    movl %eax, pdpt

    xor  %ecx, %ecx
1:  mov  %ecx, %eax
    shl  $21, %eax
    or   $0x83, %eax                /* present | writable | 2MiB page */
    mov  %eax, pd(,%ecx,8)
    inc  %ecx
    cmp  $512, %ecx
    jb   1b

    /* ---- enter long mode ---- */
    lgdt gdt_ptr

    mov  %cr4, %eax
    or   $0x620, %eax               /* PAE | OSFXSR | OSXMMEXCPT */
    mov  %eax, %cr4

    mov  $pml4, %eax
    mov  %eax, %cr3

    mov  $0xC0000080, %ecx          /* IA32_EFER */
    rdmsr
    or   $0x100, %eax               /* LME */
    wrmsr

    mov  %cr0, %eax
    or   $0x80000023, %eax          /* PG | NE | MP | PE */
    and  $0xFFFFFFFB, %eax          /* clear EM so SSE is usable */
    mov  %eax, %cr0

    ljmp $0x08, $long_mode

bad_magic:
    mov  $0x3F8, %dx
    mov  $'M', %al
    out  %al, %dx
2:  hlt
    jmp  2b

.code64
long_mode:
    mov  $0x10, %ax
    mov  %ax, %ds
    mov  %ax, %es
    mov  %ax, %ss
    xor  %eax, %eax
    mov  %ax, %fs
    mov  %ax, %gs

    mov  $boot_stack_top, %rsp
    mov  %edi, %r8d                 /* preserve magic / info across rep stosb */
    mov  %esi, %r9d

    mov  $GO_BSS_START, %rdi
    mov  $GO_BSS_END, %rcx
    sub  %rdi, %rcx
    xor  %eax, %eax
    rep  stosb

    mov  %r8, %rdi                  /* arg0: multiboot magic */
    mov  %r9, %rsi                  /* arg1: multiboot info pointer */
    mov  $GO_ENTRY, %rax
    jmp  *%rax

.section .boot.data, "a"
.align 16
gdt:
    .quad 0x0000000000000000        /* 0x00 null            */
    .quad 0x00AF9A000000FFFF        /* 0x08 64-bit code     */
    .quad 0x00CF92000000FFFF        /* 0x10 data            */
gdt_end:
gdt_ptr:
    .word gdt_end - gdt - 1
    .long gdt

.section .boot.bss, "aw"
.align 4096
pml4: .skip 4096
pdpt: .skip 4096
pd:   .skip 4096
.align 16
boot_stack:     .skip 16384
boot_stack_top:
