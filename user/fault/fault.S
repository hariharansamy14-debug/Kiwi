/*
 * Kiwi Kernel ring-3 isolation fault test.
 * Deliberately reads supervisor-only kernel memory (0x200000).
 * Hardware paging (pdpt[0] U=0) MUST raise #PF and terminate this process
 * without harming the kernel.
 */
.section .text
.global _start
_start:
    mov $0x200000, %rax
    mov (%rax), %rbx
    /* Must never reach exit(99). */
    mov $4, %rax
    mov $99, %rbx
    int $0x80
hang:
    jmp hang
