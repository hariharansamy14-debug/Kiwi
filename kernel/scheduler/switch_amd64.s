#include "textflag.h"

// func taskTrampolineAddr() uintptr
TEXT ·taskTrampolineAddr(SB),NOSPLIT,$0-8
	LEAQ	·taskTrampoline(SB), AX
	MOVQ	AX, ret+0(FP)
	RET

// taskTrampoline is the initial RIP popped by SwitchContext when a task runs
// for the first time. Establishes 16-byte stack alignment and X15=0 before
// entering Go runCurrentTask.
TEXT ·taskTrampoline(SB),NOSPLIT|NOFRAME,$0
	ANDQ	$~15, SP
	XORPS	X15, X15
	CALL	·runCurrentTask(SB)
	// runCurrentTask terminates via ExitCurrent and never returns.
halt:
	CLI
	HLT
	JMP	halt
