/*
 * Kiwi Kernel minimal static ELF64 ring-3 init program.
 * Exercises real INT 0x80 syscalls: getpid, rejected SysAlloc, rejected
 * kernel-pointer write, rejected socket, valid write, and exit(0).
 */
.section .text
.global _start
_start:
    /* 1. getpid() -> must be non-zero */
    mov $5, %rax
    int $0x80
    test %rax, %rax
    jz fail_getpid

    /* 2. prohibited SysAlloc (1) -> must return -1 */
    mov $1, %rax
    xor %rbx, %rbx
    int $0x80
    cmp $-1, %rax
    jne fail_alloc

    /* 3. write(1, kernel_addr 0x200000, 4) -> must return -1 */
    mov $3, %rax
    mov $1, %rbx
    mov $0x200000, %rcx
    mov $4, %rdx
    int $0x80
    cmp $-1, %rax
    jne fail_kptr

    /* 4. socket(2, 1, 6) -> must return -1 */
    mov $9, %rax
    mov $2, %rbx
    mov $1, %rcx
    mov $6, %rdx
    int $0x80
    cmp $-1, %rax
    jne fail_socket

    /* 5. write(1, msg, msg_len) -> must return msg_len */
    mov $3, %rax
    mov $1, %rbx
    lea msg(%rip), %rcx
    mov $14, %rdx
    int $0x80
    cmp $14, %rax
    jne fail_write

    /* 6. exit(0) */
    mov $4, %rax
    xor %rbx, %rbx
    int $0x80
    jmp hang

fail_getpid:
    mov $1, %rbx
    jmp exit_fail
fail_alloc:
    mov $2, %rbx
    jmp exit_fail
fail_kptr:
    mov $3, %rbx
    jmp exit_fail
fail_socket:
    mov $4, %rbx
    jmp exit_fail
fail_write:
    mov $5, %rbx
exit_fail:
    mov $4, %rax
    int $0x80
hang:
    jmp hang

.section .rodata
msg:
    .ascii "KIWI: user OK\n"
