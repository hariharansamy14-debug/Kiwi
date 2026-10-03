#include "textflag.h"

// func Outb(port uint16, val uint8)
TEXT ·Outb(SB),NOSPLIT,$0-3
	MOVW	port+0(FP), DX
	MOVB	val+2(FP), AX
	OUTB
	RET

// func Inb(port uint16) uint8
TEXT ·Inb(SB),NOSPLIT,$0-9
	MOVW	port+0(FP), DX
	INB
	MOVB	AX, ret+8(FP)
	RET

// func Halt()  -- disable interrupts and stop this CPU forever
TEXT ·Halt(SB),NOSPLIT,$0-0
	CLI
loop:
	HLT
	JMP	loop
