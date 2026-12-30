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

// EnterUserMode performs the initial ring3 IRETQ transition (no return).
func EnterUserMode(entry, userStack uintptr)

// EnterUserCall transitions to ring 3 and returns to the caller when the user
// process invokes ReturnFromUser (via exit syscall or ring-3 fault containment).
func EnterUserCall(entry, userStack uintptr) (exitCode uint64, faultVec uint64, faulted bool)

// ReturnFromUser unwinds back to the active EnterUserCall frame in ring 0.
func ReturnFromUser(exitCode uint64, faultVec uint64, faulted bool)

// UserActive reports whether an EnterUserCall frame is currently active.
func UserActive() bool

// SwitchContext saves the current stack pointer and installs a new stack.
// This primitive requires the new stack to contain a valid interrupted frame.
//
//go:noescape
func SwitchContext(oldRSP *uintptr, newRSP uintptr)

func ReadCR0() uint64
func ReadCR2() uint64 // faulting linear address after a page fault
func ReadCR3() uint64
func ReadCR4() uint64
func WriteCR4(val uint64)
func ReadMSR(msr uint32) uint64
func WriteMSR(msr uint32, val uint64)

// Stac and Clac bracket narrowly scoped kernel accesses to validated user
// memory when CR4.SMAP is enabled. Never call them unless CPUID reports SMAP.
func Stac()
func Clac()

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
func TestSwitchRoundTrip() bool
