#include "textflag.h"

// isrCommon: entered by every stub with [vector, errcode] already pushed.
//
// Saves all GPRs and the x87/SSE state (the Go handler may clobber XMM
// registers that the interrupted code was using), calls trapDispatch with a
// pointer to the TrapFrame, restores everything and IRETQ.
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
	MOVQ	SP, BP                   // BP = &TrapFrame
	ANDQ	$~15, SP                 // FXSAVE needs 16-byte alignment
	SUBQ	$512, SP
	FXSAVE	(SP)
	SUBQ	$16, SP                  // outgoing args + saved frame pointer
	MOVQ	BP, 8(SP)
	MOVQ	BP, 0(SP)                // arg0: *TrapFrame
	CALL	·trapDispatch(SB)
	MOVQ	8(SP), BP
	ADDQ	$16, SP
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
