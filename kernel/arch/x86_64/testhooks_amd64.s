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
