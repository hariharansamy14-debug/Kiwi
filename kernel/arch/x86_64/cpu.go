package x86_64

// Descriptor-table and control-register primitives (implemented in cpu_amd64.s).
// All of these require CPL0. They are "unsafe" in the architectural sense:
// a wrong argument can crash the machine. Callers (kernel/cpu, kernel/interrupts)
// guarantee that tables outlive their use and are correctly formed.

func Lgdt(base uintptr, limit uint16)
func Lidt(base uintptr, limit uint16)

// ReloadSegments sets CS=code and DS/ES/SS=data. FS/GS are deliberately untouched.
func ReloadSegments(code, data uint16)
func Ltr(sel uint16)

func ReadCR0() uint64
func ReadCR2() uint64 // faulting linear address after a page fault
func ReadCR3() uint64
func ReadCR4() uint64

// Cpuid executes CPUID with EAX=leaf, ECX=sub.
func Cpuid(leaf, sub uint32) (a, b, c, d uint32)
func Rdtsc() uint64

func Sti()
func Cli()
func Hlt()

// Idle enables interrupts and halts until one arrives (atomic STI;HLT).
func Idle()
func InterruptsEnabled() bool

// Self-test fault triggers (see testhooks_amd64.s).
func TriggerDivideError()
func TriggerInvalidOpcode()
func TriggerGeneralProtection()
func TriggerPageFault()
func TriggerDoubleFault()
func TriggerBreakpoint()
