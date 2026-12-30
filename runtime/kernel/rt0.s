// Kiwi runtime: entry point and assembly primitives.
// Assembled with -p runtime, so ·name is runtime.name.

#include "textflag.h"

// _rt0_kiwi is the first Go-side instruction executed. The boot stub jumps
// here in 64-bit mode with RDI = multiboot magic, RSI = multiboot info ptr.
//
// Go's compiled code expects (ABIInternal): R14 = current g, X15 = 0, and
// thread-local g reachable at -8(FS). We provide all three by hand because
// there is no OS or Go scheduler to do it.
TEXT _rt0_kiwi(SB),NOSPLIT|NOFRAME,$0
	MOVQ	DI, ·bootMagic(SB)
	MOVQ	SI, ·bootInfo(SB)

	// FS base = &tls0 + 8 so that -8(FS) == tls0 == &g0 (linux/amd64 TLS ABI).
	LEAQ	·tls0(SB), AX
	LEAQ	·g0(SB), BX
	MOVQ	BX, (AX)
	ADDQ	$8, AX
	MOVQ	AX, DX
	SHRQ	$32, DX
	MOVL	$0xC0000100, CX		// IA32_FS_BASE
	WRMSR

	LEAQ	·bootStack(SB), SP
	ADDQ	$65536, SP
	XORQ	BP, BP
	LEAQ	·g0(SB), R14
	XORPS	X15, X15
	CALL	·kiwiStart<ABIInternal>(SB)
	// kiwiStart never returns; if it does, stop.
halt:
	CLI
	HLT
	JMP	halt

// One byte out to an I/O port, used by the runtime's own panic path only.
// func rtOutb(port uint16, val uint8)
TEXT ·rtOutb(SB),NOSPLIT,$0-3
	MOVW	port+0(FP), DX
	MOVB	val+2(FP), AX
	OUTB
	RET

// func g0Addr() uintptr
TEXT ·g0Addr(SB),NOSPLIT,$0-8
	LEAQ	·g0(SB), AX
	MOVQ	AX, ret+0(FP)
	RET

// func rtHalt()
TEXT ·rtHalt(SB),NOSPLIT,$0-0
	CLI
loop:
	HLT
	JMP	loop

// Stack growth must never happen: g0.stackguard0 is 0, so the compiler's
// prologue check never fires. If it does, stop loudly instead of corrupting.
TEXT runtime·morestack(SB),NOSPLIT|NOFRAME,$0
	CALL	·rtHalt(SB)
TEXT runtime·morestack_noctxt(SB),NOSPLIT|NOFRAME,$0
	CALL	·rtHalt(SB)

// memmove(to, from unsafe.Pointer, n uintptr)  -- ABIInternal: AX, BX, CX
TEXT runtime·memmove<ABIInternal>(SB),NOSPLIT|NOFRAME,$0-24
	MOVQ	AX, DI
	MOVQ	BX, SI
	CMPQ	DI, SI
	JBE	fwd
	LEAQ	(SI)(CX*1), DX
	CMPQ	DX, DI
	JBE	fwd
	// overlapping with dst above src: copy backwards
	STD
	LEAQ	-1(SI)(CX*1), SI
	LEAQ	-1(DI)(CX*1), DI
	REP; MOVSB
	CLD
	RET
fwd:
	CLD
	REP; MOVSB
	RET

// memclrNoHeapPointers(ptr unsafe.Pointer, n uintptr) -- ABIInternal: AX, BX
TEXT runtime·memclrNoHeapPointers<ABIInternal>(SB),NOSPLIT|NOFRAME,$0-16
	MOVQ	AX, DI
	MOVQ	BX, CX
	XORL	AX, AX
	CLD
	REP; STOSB
	RET

// Write barriers are never enabled in Kiwi (no GC), so these are unreachable.
TEXT runtime·gcWriteBarrier1<ABIInternal>(SB),NOSPLIT|NOFRAME,$0
	CALL	·rtHalt(SB)
TEXT runtime·gcWriteBarrier2<ABIInternal>(SB),NOSPLIT|NOFRAME,$0
	CALL	·rtHalt(SB)
TEXT runtime·gcWriteBarrier3<ABIInternal>(SB),NOSPLIT|NOFRAME,$0
	CALL	·rtHalt(SB)
TEXT runtime·gcWriteBarrier4<ABIInternal>(SB),NOSPLIT|NOFRAME,$0
	CALL	·rtHalt(SB)

// Go 1.24+ emits calls to runtime.panicBounds on bounds-check failures.
// Kiwi has no recover(), so report immediately on COM1 and halt.
TEXT runtime·panicBounds<ABIInternal>(SB),NOSPLIT|NOFRAME,$0
	CALL	·panicBoundsFatal<ABIInternal>(SB)
	CALL	·rtHalt(SB)

// Boot-time data: a fake "g", its TLS slot, and the initial kernel stack.
GLOBL ·g0(SB), NOPTR, $128
GLOBL ·tls0(SB), NOPTR, $16
GLOBL ·bootStack(SB), NOPTR, $65536
GLOBL ·bootMagic(SB), NOPTR, $8
GLOBL ·bootInfo(SB), NOPTR, $8
