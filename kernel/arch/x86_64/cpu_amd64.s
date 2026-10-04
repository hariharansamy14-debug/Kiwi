#include "textflag.h"

// func Lgdt(base uintptr, limit uint16)
TEXT ·Lgdt(SB),NOSPLIT,$16-10
	MOVW	limit+8(FP), AX
	MOVW	AX, 0(SP)
	MOVQ	base+0(FP), AX
	MOVQ	AX, 2(SP)
	LGDT	0(SP)
	RET

// func Lidt(base uintptr, limit uint16)
TEXT ·Lidt(SB),NOSPLIT,$16-10
	MOVW	limit+8(FP), AX
	MOVW	AX, 0(SP)
	MOVQ	base+0(FP), AX
	MOVQ	AX, 2(SP)
	LIDT	0(SP)
	RET

// func ReloadSegments(code, data uint16)
// Reloads CS via a far return and DS/ES/SS directly. FS/GS are left alone:
// FS base holds the Go TLS slot (see runtime/kernel/rt0.s).
TEXT ·ReloadSegments(SB),NOSPLIT|NOFRAME,$0-4
	MOVWQZX	code+0(FP), AX
	MOVWQZX	data+2(FP), CX
	MOVW	CX, DS
	MOVW	CX, ES
	MOVW	CX, SS
	PUSHQ	AX                       // new CS
	LEAQ	·reloadTail(SB), BX
	PUSHQ	BX                       // new RIP
	RETFQ                            // pops RIP, CS; original return address stays
TEXT ·reloadTail(SB),NOSPLIT|NOFRAME,$0
	RET

// func Ltr(sel uint16)
TEXT ·Ltr(SB),NOSPLIT,$0-2
	MOVWQZX	sel+0(FP), AX
	LTR	AX
	RET

// func ReadCR0() uint64 / ReadCR2 / ReadCR3 / ReadCR4
TEXT ·ReadCR0(SB),NOSPLIT,$0-8
	MOVQ	CR0, AX
	MOVQ	AX, ret+0(FP)
	RET
TEXT ·ReadCR2(SB),NOSPLIT,$0-8
	MOVQ	CR2, AX
	MOVQ	AX, ret+0(FP)
	RET
TEXT ·ReadCR3(SB),NOSPLIT,$0-8
	MOVQ	CR3, AX
	MOVQ	AX, ret+0(FP)
	RET
TEXT ·ReadCR4(SB),NOSPLIT,$0-8
	MOVQ	CR4, AX
	MOVQ	AX, ret+0(FP)
	RET

// func Cpuid(leaf, sub uint32) (a, b, c, d uint32)
TEXT ·Cpuid(SB),NOSPLIT,$0-24
	MOVL	leaf+0(FP), AX
	MOVL	sub+4(FP), CX
	CPUID
	MOVL	AX, a+8(FP)
	MOVL	BX, b+12(FP)
	MOVL	CX, c+16(FP)
	MOVL	DX, d+20(FP)
	RET

// func Rdtsc() uint64
TEXT ·Rdtsc(SB),NOSPLIT,$0-8
	RDTSC
	SHLQ	$32, DX
	ORQ	DX, AX
	MOVQ	AX, ret+0(FP)
	RET

// func Sti() / Cli() / Hlt()
TEXT ·Sti(SB),NOSPLIT,$0-0
	STI
	RET
TEXT ·Cli(SB),NOSPLIT,$0-0
	CLI
	RET
TEXT ·Hlt(SB),NOSPLIT,$0-0
	HLT
	RET

// func InterruptsEnabled() bool  (RFLAGS.IF)
TEXT ·InterruptsEnabled(SB),NOSPLIT,$0-1
	PUSHFQ
	POPQ	AX
	SHRQ	$9, AX
	ANDQ	$1, AX
	MOVB	AX, ret+0(FP)
	RET

// func Idle()  -- enable interrupts and halt until the next one, atomically:
// the instruction after STI is not interruptible, so a wakeup cannot slip in
// between STI and HLT and be lost.
TEXT ·Idle(SB),NOSPLIT,$0-0
	STI
	HLT
	RET
