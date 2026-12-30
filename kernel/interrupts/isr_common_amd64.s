#include "textflag.h"

// isrCommon: entered by every stub with [vector, errcode] already pushed.
//
// Stack layout on entry (low -> high addresses):
//   [vector] [errcode] [RIP] [CS] [RFLAGS] ([RSP] [SS] on ring change)
//
// Saves all 15 GPRs, x87/SSE state (including XMM15 via FXSAVE), and DS/ES.
// Before entering Go trapDispatch, establishes Go ABIInternal & kernel
// invariants: DF=0, DS=ES=0x10 (kernel data), R14=&g0 (if set), X15=0, and
// 16-byte stack alignment. Restores everything and executes IRETQ on return.
// TrapFrame layout (low->high) must match interrupts.TrapFrame.
TEXT ·isrCommon(SB),NOSPLIT|NOFRAME,$0
	PUSHQ	AX
	PUSHQ	CX
	PUSHQ	DX
	PUSHQ	BX
	PUSHQ	BP
	PUSHQ	SI
	PUSHQ	DI
	PUSHQ	R8
	PUSHQ	R9
	PUSHQ	R10
	PUSHQ	R11
	PUSHQ	R12
	PUSHQ	R13
	PUSHQ	R14
	PUSHQ	R15
	CLD
	// Clear RFLAGS.AC when CR4.SMAP is active so user-set AC cannot bypass SMAP.
	MOVQ	·smapOn(SB), AX
	TESTQ	AX, AX
	JZ	skip_clac
	BYTE	$0x0F; BYTE	$0x01; BYTE	$0xCA // CLAC
skip_clac:
	MOVQ	SP, BP                   // BP = &TrapFrame
	ANDQ	$~15, SP                 // FXSAVE needs 16-byte alignment
	SUBQ	$512, SP
	FXSAVE	(SP)
	SUBQ	$32, SP                  // keep 16-byte alignment: arg0, BP, DS, ES
	MOVQ	BP, 0(SP)                // arg0: *TrapFrame
	MOVQ	BP, 8(SP)                // saved TrapFrame pointer
	XORL	AX, AX
	MOVW	DS, AX
	MOVQ	AX, 16(SP)               // saved DS
	XORL	AX, AX
	MOVW	ES, AX
	MOVQ	AX, 24(SP)               // saved ES
	MOVW	$0x10, AX                // cpu.SelKernelData
	MOVW	AX, DS
	MOVW	AX, ES
	MOVQ	·kernelG0(SB), AX
	TESTQ	AX, AX
	JZ	skip_g0
	MOVQ	AX, R14                  // restore Go current g for ABIInternal
skip_g0:
	XORPS	X15, X15                 // Go ABIInternal zero register
	CALL	·trapDispatch(SB)
	MOVQ	24(SP), AX
	MOVW	AX, ES
	MOVQ	16(SP), AX
	MOVW	AX, DS
	MOVQ	8(SP), BP
	ADDQ	$32, SP
	FXRSTOR	(SP)
	MOVQ	BP, SP
	POPQ	R15
	POPQ	R14
	POPQ	R13
	POPQ	R12
	POPQ	R11
	POPQ	R10
	POPQ	R9
	POPQ	R8
	POPQ	DI
	POPQ	SI
	POPQ	BP
	POPQ	BX
	POPQ	DX
	POPQ	CX
	POPQ	AX
	ADDQ	$16, SP                  // drop vector + error code
	IRETQ
