#include "textflag.h"

// func loadCR3(physAddr uintptr)
TEXT ·loadCR3(SB),NOSPLIT,$0-8
	MOVQ	physAddr+0(FP), AX
	MOVQ	AX, CR3
	RET

// func invlpg(virtAddr uintptr)
// Single-CPU TLB invalidation for one 4 KiB page. SMP will require shootdowns.
TEXT ·invlpg(SB),NOSPLIT,$0-8
	MOVQ	virtAddr+0(FP), AX
	INVLPG	(AX)
	RET
