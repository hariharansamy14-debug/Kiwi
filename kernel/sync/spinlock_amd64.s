#include "textflag.h"

// func compareAndSwapUint32(address *uint32, old, new uint32) bool
TEXT ·compareAndSwapUint32(SB),NOSPLIT,$0-17
	MOVQ address+0(FP), DX
	MOVL old+8(FP), AX
	MOVL new+12(FP), CX
	LOCK
	CMPXCHGL CX, 0(DX)
	SETEQ ret+16(FP)
	RET

// func storeUint32(address *uint32, value uint32)
TEXT ·storeUint32(SB),NOSPLIT,$0-12
	MOVQ address+0(FP), DX
	MOVL value+8(FP), AX
	XCHGL AX, 0(DX)
	RET

// func saveAndDisableIRQ() uint64
TEXT ·saveAndDisableIRQ(SB),NOSPLIT,$0-8
	PUSHFQ
	POPQ AX
	CLI
	MOVQ AX, ret+0(FP)
	RET

// func restoreIRQ(flags uint64)
// Restores only RFLAGS.IF (bit 9) when it was previously set.
TEXT ·restoreIRQ(SB),NOSPLIT,$0-8
	MOVQ flags+0(FP), AX
	TESTQ $0x200, AX
	JZ done
	STI
done:
	RET

// func pause()
TEXT ·pause(SB),NOSPLIT,$0-0
	PAUSE
	RET
