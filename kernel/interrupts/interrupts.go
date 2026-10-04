// Package interrupts owns the IDT, exception reporting and IRQ dispatch.
//
// Context rules (enforced by convention, checked by InInterrupt):
//   - Handlers run with interrupts disabled (interrupt gates clear IF).
//   - Handlers must not block, sleep, or take a lock that normal-context code
//     can hold with interrupts enabled. They may use klog.
//   - Exceptions (vectors 0..31) other than #BP are fatal in Phase 2: there is
//     no recover(); the kernel reports the full register state and halts.
package interrupts

import (
	"unsafe"

	"kiwi/drivers/pic"
	arch "kiwi/kernel/arch/x86_64"
	"kiwi/kernel/cpu"
	"kiwi/kernel/klog"
	"kiwi/kernel/timer"
)

// TrapFrame is the register state saved by isrCommon. Field order = memory
// order from low to high addresses; the last five are pushed by the CPU.
type TrapFrame struct {
	R15, R14, R13, R12, R11, R10, R9, R8 uint64
	RDI, RSI, RBP, RBX, RDX, RCX, RAX    uint64
	Vector, ErrCode                      uint64
	RIP, CS, RFLAGS, RSP, SS             uint64
}

type idtEntry struct {
	offsetLow  uint16
	selector   uint16
	ist        uint8
	typeAttr   uint8
	offsetMid  uint16
	offsetHigh uint32
	reserved   uint32
}

const (
	numVectors   = 256
	gateInterrupt = 0x8E // present, DPL0, 64-bit interrupt gate (clears IF)
	irqBase      = 32
	stubCount    = 48 // vectors with a stub: 0..31 exceptions, 32..47 PIC IRQs
)

var (
	idt   [numVectors]idtEntry
	depth uint64 // >0 while executing inside a handler (single CPU for now)
)

// ISRAddr returns the entry address of the assembly stub for a vector.
func ISRAddr(vec uint64) uintptr

func setGate(vec uint64, ist uint8) {
	addr := uint64(ISRAddr(vec))
	idt[vec] = idtEntry{
		offsetLow:  uint16(addr),
		selector:   cpu.SelKernelCode,
		ist:        ist,
		typeAttr:   gateInterrupt,
		offsetMid:  uint16(addr >> 16),
		offsetHigh: uint32(addr >> 32),
	}
}

// Init installs gates for vectors 0..47 and loads the IDT. Interrupts stay
// disabled; the caller enables them (arch.Sti) once all handlers are ready.
//
// Vector 8 (#DF) uses IST1 so it runs on a known-good stack even when the
// kernel stack is the thing that broke.
func Init() {
	for v := uint64(0); v < stubCount; v++ {
		var ist uint8
		if v == 8 {
			ist = cpu.ISTDoubleFault
		}
		setGate(v, ist)
	}
	arch.Lidt(uintptr(unsafe.Pointer(&idt)), uint16(numVectors*16-1))
}

// TestBreakGate marks a vector's gate not-present. Self-test only: a #GP with
// its gate removed raises #NP, and two contributory exceptions in a row escalate
// to #DF, which exercises the IST-stack double-fault path.
func TestBreakGate(vec uint64) { idt[vec].typeAttr &^= 0x80 }

// InInterrupt reports whether the CPU is currently inside an interrupt handler.
func InInterrupt() bool { return depth > 0 }

var exceptionNames = [32]string{
	"#DE Divide Error", "#DB Debug", "NMI", "#BP Breakpoint",
	"#OF Overflow", "#BR Bound Range", "#UD Invalid Opcode", "#NM Device Not Available",
	"#DF Double Fault", "Coprocessor Overrun", "#TS Invalid TSS", "#NP Segment Not Present",
	"#SS Stack Fault", "#GP General Protection", "#PF Page Fault", "Reserved",
	"#MF x87 FP", "#AC Alignment Check", "#MC Machine Check", "#XM SIMD FP",
	"#VE Virtualization", "#CP Control Protection", "Reserved", "Reserved",
	"Reserved", "Reserved", "Reserved", "Reserved",
	"#HV Hypervisor Injection", "#VC VMM Communication", "#SX Security", "Reserved",
}

// trapDispatch is called from isrCommon on the kernel stack (or IST stack).
func trapDispatch(f *TrapFrame) {
	depth++
	if f.Vector >= irqBase {
		handleIRQ(f)
	} else if f.Vector == 3 {
		klog.Print("exception: #BP breakpoint at rip=")
		klog.Hex64(f.RIP)
		klog.Print(" (resuming)\n")
	} else {
		fatalException(f)
	}
	depth--
}

func handleIRQ(f *TrapFrame) {
	irq := uint8(f.Vector - irqBase)
	if irq == 0 {
		timer.Tick()
	}
	pic.EOI(irq)
}

func reg(name string, v uint64) {
	klog.Print(name)
	klog.Hex64(v)
}

func fatalException(f *TrapFrame) {
	klog.Print("\n*** KIWI EXCEPTION vec=")
	klog.Dec(f.Vector)
	klog.Print(" ")
	klog.Print(exceptionNames[f.Vector&31])
	klog.Print(" ***\n")
	reg("  err=", f.ErrCode)
	reg("  rip=", f.RIP)
	reg("  cs=", f.CS)
	reg("  rflags=", f.RFLAGS)
	klog.Print("\n")
	reg("  rsp=", f.RSP)
	reg("  ss=", f.SS)
	// Where the handler's own frame lives: proves which stack the CPU used
	// (for #DF this must be inside cpu.doubleFaultStack, not the kernel stack).
	reg("  frame=", uint64(uintptr(unsafe.Pointer(f))))
	if f.Vector == 14 {
		reg("  cr2=", arch.ReadCR2())
	}
	klog.Print("\n")
	reg("  rax=", f.RAX)
	reg("  rbx=", f.RBX)
	reg("  rcx=", f.RCX)
	reg("  rdx=", f.RDX)
	klog.Print("\n")
	reg("  rsi=", f.RSI)
	reg("  rdi=", f.RDI)
	reg("  rbp=", f.RBP)
	klog.Print("\n")
	reg("  r8 =", f.R8)
	reg("  r9 =", f.R9)
	reg("  r10=", f.R10)
	reg("  r11=", f.R11)
	klog.Print("\n")
	reg("  r12=", f.R12)
	reg("  r13=", f.R13)
	reg("  r14=", f.R14)
	reg("  r15=", f.R15)
	klog.Print("\n")
	reg("  cr0=", arch.ReadCR0())
	reg("  cr3=", arch.ReadCR3())
	reg("  cr4=", arch.ReadCR4())
	klog.Print("\nKIWI: fatal exception, halting\n")
	arch.Halt()
}
