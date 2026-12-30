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

// func EnterUserMode(entry, userStack uintptr)
// func SwitchContext(oldRSP *uintptr, newRSP uintptr)
// Cooperative kernel context switch preserving System V / Go callee-saved
// integer registers (RBX, RBP, R12, R13, R14, R15).
// Contract: newRSP must point to a frame previously saved by SwitchContext
// (or identically initialized with [R15, R14, R13, R12, RBP, RBX, RIP]).
TEXT ·SwitchContext(SB),NOSPLIT|NOFRAME,$0-16
	MOVQ	oldRSP+0(FP), AX
	MOVQ	newRSP+8(FP), CX
	PUSHQ	BX
	PUSHQ	BP
	PUSHQ	R12
	PUSHQ	R13
	PUSHQ	R14
	PUSHQ	R15
	MOVQ	SP, 0(AX)
	MOVQ	CX, SP
	POPQ	R15
	POPQ	R14
	POPQ	R13
	POPQ	R12
	POPQ	BP
	POPQ	BX
	RET

TEXT ·EnterUserMode(SB),NOSPLIT|NOFRAME,$0-16
	MOVQ	entry+0(FP), AX
	MOVQ	userStack+8(FP), CX
	MOVW	$0x2B, DX                // SelUserData (0x28) | RPL3
	MOVW	DX, DS
	MOVW	DX, ES
	PUSHQ	DX                       // user SS
	PUSHQ	CX                       // user RSP
	PUSHQ	$0x202                   // user RFLAGS (IF=1)
	MOVW	$0x33, DX                // SelUserCode (0x30) | RPL3
	PUSHQ	DX                       // user CS
	PUSHQ	AX                       // user RIP
	IRETQ

// func EnterUserCall(entry, userStack uintptr) (exitCode uint64, faultVec uint64, faulted bool)
TEXT ·EnterUserCall(SB),NOSPLIT|NOFRAME,$0-33
	MOVQ	entry+0(FP), AX
	MOVQ	userStack+8(FP), CX
	PUSHQ	BX
	PUSHQ	BP
	PUSHQ	R12
	PUSHQ	R13
	PUSHQ	R14
	PUSHQ	R15
	PUSHFQ
	MOVQ	SP, userRetSP<>(SB)
	MOVQ	$1, userActive<>(SB)
	MOVW	$0x2B, DX                // SelUserData (0x28) | RPL3
	MOVW	DX, DS
	MOVW	DX, ES
	PUSHQ	DX                       // user SS
	PUSHQ	CX                       // user RSP
	PUSHQ	$0x202                   // user RFLAGS (IF=1)
	MOVW	$0x33, DX                // SelUserCode (0x30) | RPL3
	PUSHQ	DX                       // user CS
	PUSHQ	AX                       // user RIP
	IRETQ

// func ReturnFromUser(exitCode uint64, faultVec uint64, faulted bool)
TEXT ·ReturnFromUser(SB),NOSPLIT|NOFRAME,$0-17
	MOVQ	userActive<>(SB), AX
	TESTQ	AX, AX
	JZ	rfuHalt
	MOVQ	exitCode+0(FP), R8
	MOVQ	faultVec+8(FP), R9
	MOVB	faulted+16(FP), R10
	MOVQ	$0, userActive<>(SB)
	MOVW	$0x10, AX                // cpu.SelKernelData
	MOVW	AX, DS
	MOVW	AX, ES
	MOVQ	userRetSP<>(SB), SP
	MOVQ	0(SP), AX                // saved RFLAGS (restore IF only)
	TESTQ	$0x200, AX
	JZ	rfuNoIF
	STI
	JMP	rfuRest
rfuNoIF:
	CLI
rfuRest:
	MOVQ	8(SP), R15
	MOVQ	16(SP), R14
	MOVQ	24(SP), R13
	MOVQ	32(SP), R12
	MOVQ	40(SP), BP
	MOVQ	48(SP), BX
	ADDQ	$56, SP
	XORPS	X15, X15                 // Go ABIInternal zero register
	MOVQ	R8, 24(SP)               // EnterUserCall return: exitCode
	MOVQ	R9, 32(SP)               // EnterUserCall return: faultVec
	MOVB	R10, 40(SP)              // EnterUserCall return: faulted
	RET
rfuHalt:
	CLI
	HLT
	JMP	rfuHalt

// func UserActive() bool
TEXT ·UserActive(SB),NOSPLIT,$0-1
	MOVQ	userActive<>(SB), AX
	TESTQ	AX, AX
	SETNE	ret+0(FP)
	RET

GLOBL userRetSP<>(SB), NOPTR, $8
GLOBL userActive<>(SB), NOPTR, $8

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

// func WriteCR4(val uint64)
TEXT ·WriteCR4(SB),NOSPLIT,$0-8
	MOVQ	val+0(FP), AX
	MOVQ	AX, CR4
	RET

// func Stac() / Clac()  -- caller must ensure CPUID SMAP support first.
TEXT ·Stac(SB),NOSPLIT,$0-0
	BYTE	$0x0F; BYTE	$0x01; BYTE	$0xCB
	RET
TEXT ·Clac(SB),NOSPLIT,$0-0
	BYTE	$0x0F; BYTE	$0x01; BYTE	$0xCA
	RET

// func ReadMSR(msr uint32) uint64
TEXT ·ReadMSR(SB),NOSPLIT,$0-16
	MOVL	msr+0(FP), CX
	RDMSR
	SHLQ	$32, DX
	ORQ	DX, AX
	MOVQ	AX, ret+8(FP)
	RET

// func WriteMSR(msr uint32, val uint64)
TEXT ·WriteMSR(SB),NOSPLIT,$0-16
	MOVL	msr+0(FP), CX
	MOVQ	val+8(FP), AX
	MOVQ	AX, DX
	SHRQ	$32, DX
	WRMSR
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
