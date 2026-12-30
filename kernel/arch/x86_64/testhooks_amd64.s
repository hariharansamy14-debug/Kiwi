#include "textflag.h"

// Deliberate-fault hooks used ONLY by kernel self-tests (selected through the
// boot command line). Each one triggers exactly one CPU exception.

TEXT ·TriggerDivideError(SB),NOSPLIT,$0-0
	XORL	CX, CX
	MOVL	$1, AX
	XORL	DX, DX
	DIVL	CX
	RET

TEXT ·TriggerInvalidOpcode(SB),NOSPLIT,$0-0
	BYTE	$0x0F; BYTE	$0x0B       // UD2
	RET

TEXT ·TriggerGeneralProtection(SB),NOSPLIT,$0-0
	MOVQ	$0x8000000000000000, AX     // non-canonical address
	MOVQ	(AX), BX
	RET

TEXT ·TriggerPageFault(SB),NOSPLIT,$0-0
	MOVQ	$0x40000000, AX             // first byte past the 1 GiB identity map
	MOVQ	(AX), BX
	RET

// Point RSP at unmapped memory and execute UD2: delivering #UD needs to push a
// frame, which faults (#PF), whose delivery faults again => #DF on the IST stack.
TEXT ·TriggerDoubleFault(SB),NOSPLIT,$0-0
	MOVQ	$0x40000000, SP
	BYTE	$0x0F; BYTE	$0x0B       // UD2
	RET

TEXT ·TriggerBreakpoint(SB),NOSPLIT,$0-0
	BYTE	$0xCC                       // INT3
	RET

// TestSwitchRoundTrip exercises SwitchContext on two separate stacks and
// asserts that all callee-saved registers (BX, BP, R12-R15) survive the
// round-trip intact. Returns true (1) only if every register matched.
TEXT ·TestSwitchRoundTrip(SB),NOSPLIT,$0-1
	// Save caller's callee-saved registers (including Go's R14 = g).
	PUSHQ	BX
	PUSHQ	BP
	PUSHQ	R12
	PUSHQ	R13
	PUSHQ	R14
	PUSHQ	R15

	// Build initial frame on workerStack top:
	//   [R15, R14, R13, R12, BP, BX, RIP=worker]
	LEAQ	workerStack<>(SB), AX
	ADDQ	$4096, AX
	SUBQ	$56, AX
	LEAQ	·switchTestWorker(SB), DX
	MOVQ	DX, 48(AX)
	MOVQ	$0x1111111111111111, DX
	MOVQ	DX, 40(AX)                  // BX
	MOVQ	$0x2222222222222222, DX
	MOVQ	DX, 32(AX)                  // BP
	MOVQ	$0x3333333333333333, DX
	MOVQ	DX, 24(AX)                  // R12
	MOVQ	$0x4444444444444444, DX
	MOVQ	DX, 16(AX)                  // R13
	MOVQ	$0x5555555555555555, DX
	MOVQ	DX, 8(AX)                   // R14
	MOVQ	$0x6666666666666666, DX
	MOVQ	DX, 0(AX)                   // R15
	MOVQ	AX, workerSP<>(SB)

	// Load distinct primary-task sentinels before switching away.
	MOVQ	$0xAAAAAAAAAAAAAAAA, BX
	MOVQ	$0xBBBBBBBBBBBBBBBB, BP
	MOVQ	$0xCCCCCCCCCCCCCCCC, R12
	MOVQ	$0xDDDDDDDDDDDDDDDD, R13
	MOVQ	$0xEEEEEEEEEEEEEEEE, R14
	MOVQ	$0xF0F0F0F0F0F0F0F0, R15

	// Switch primary -> worker using SwitchContext's ABI0 calling convention.
	SUBQ	$16, SP
	LEAQ	primarySP<>(SB), DX
	MOVQ	DX, 0(SP)
	MOVQ	workerSP<>(SB), DX
	MOVQ	DX, 8(SP)
	CALL	·SwitchContext(SB)
	ADDQ	$16, SP

	// Verify primary-task sentinels survived the round trip.
	MOVQ	$0, AX
	MOVQ	$0xAAAAAAAAAAAAAAAA, DX
	CMPQ	BX, DX
	JNE	fail
	MOVQ	$0xBBBBBBBBBBBBBBBB, DX
	CMPQ	BP, DX
	JNE	fail
	MOVQ	$0xCCCCCCCCCCCCCCCC, DX
	CMPQ	R12, DX
	JNE	fail
	MOVQ	$0xDDDDDDDDDDDDDDDD, DX
	CMPQ	R13, DX
	JNE	fail
	MOVQ	$0xEEEEEEEEEEEEEEEE, DX
	CMPQ	R14, DX
	JNE	fail
	MOVQ	$0xF0F0F0F0F0F0F0F0, DX
	CMPQ	R15, DX
	JNE	fail
	MOVQ	workerOK<>(SB), AX
fail:
	POPQ	R15
	POPQ	R14
	POPQ	R13
	POPQ	R12
	POPQ	BP
	POPQ	BX
	MOVB	AX, ret+0(FP)
	RET

TEXT ·switchTestWorker(SB),NOSPLIT|NOFRAME,$0
	MOVQ	$0, AX
	MOVQ	$0x1111111111111111, DX
	CMPQ	BX, DX
	JNE	wDone
	MOVQ	$0x2222222222222222, DX
	CMPQ	BP, DX
	JNE	wDone
	MOVQ	$0x3333333333333333, DX
	CMPQ	R12, DX
	JNE	wDone
	MOVQ	$0x4444444444444444, DX
	CMPQ	R13, DX
	JNE	wDone
	MOVQ	$0x5555555555555555, DX
	CMPQ	R14, DX
	JNE	wDone
	MOVQ	$0x6666666666666666, DX
	CMPQ	R15, DX
	JNE	wDone
	MOVQ	$1, AX
wDone:
	MOVQ	AX, workerOK<>(SB)
	// Switch worker -> primary.
	SUBQ	$16, SP
	LEAQ	workerSP<>(SB), DX
	MOVQ	DX, 0(SP)
	MOVQ	primarySP<>(SB), DX
	MOVQ	DX, 8(SP)
	CALL	·SwitchContext(SB)
	// Unreachable.
	CLI
	HLT

GLOBL workerStack<>(SB), NOPTR, $4096
GLOBL primarySP<>(SB), NOPTR, $8
GLOBL workerSP<>(SB), NOPTR, $8
GLOBL workerOK<>(SB), NOPTR, $8
