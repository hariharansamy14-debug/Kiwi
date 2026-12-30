// Package runtime is the Kiwi Kernel runtime.
//
// IMPORTANT: this is NOT the Go runtime. It is compiled under the import path
// "runtime" so that the Go compiler's built-in references (runtime.memmove,
// runtime.panicIndex, ...) resolve to Kiwi code instead of the OS-dependent Go
// runtime. It deliberately provides NO garbage collector, NO goroutine
// scheduler, NO heap, NO maps/channels/interfaces, and NO panic/recover.
// Kernel code must be written in the allocation-free subset of Go.
//
// Boot contract: boot.S -> _rt0_kiwi (rt0.s) -> kiwiStart -> main.main.
package runtime

import "unsafe"

// Declared in rt0.s (GLOBL). Sizes there must match.
var (
	bootMagic uint64
	bootInfo  uint64
)

// BootMagic returns the Multiboot magic value handed over by the bootloader.
func BootMagic() uint64 { return bootMagic }

// BootInfo returns the physical address of the Multiboot info structure.
func BootInfo() uintptr { return uintptr(bootInfo) }

// G0Addr returns the address of the static fake g0 used for Go ABIInternal.
// Interrupt entry restores R14 to this value before entering Go code.
func G0Addr() uintptr { return g0Addr() }

func g0Addr() uintptr

//go:linkname main_main main.main
func main_main()

// kiwiStart is called once by _rt0_kiwi on the boot stack.
func kiwiStart() {
	main_main()
	Fatal("main.main returned")
}

func rtOutb(port uint16, val uint8)
func rtHalt()

const com1 = 0x3F8

func rtPuts(s string) {
	for i := 0; i < len(s); i++ {
		rtOutb(com1, s[i])
	}
}

// Fatal prints a message directly to COM1 and halts the CPU forever.
// It uses no kernel services so it is safe even if everything else is broken.
func Fatal(msg string) {
	rtPuts("\n*** KIWI RUNTIME FATAL: ")
	rtPuts(msg)
	rtPuts(" ***\n")
	rtHalt()
}

// ---- compiler-required hooks -------------------------------------------------
//
// The compiler emits calls to these for bounds checks, divides, etc. Each is a
// kernel bug, never a recoverable condition: there is no recover() in Kiwi.

func panicIndex(x int, y int)          { Fatal("index out of range") }
func panicIndexU(x uint, y int)        { Fatal("index out of range") }
func panicSliceAlen(x int, y int)      { Fatal("slice bounds out of range (len)") }
func panicSliceAlenU(x uint, y int)    { Fatal("slice bounds out of range (len)") }
func panicSliceAcap(x int, y int)      { Fatal("slice bounds out of range (cap)") }
func panicSliceAcapU(x uint, y int)    { Fatal("slice bounds out of range (cap)") }
func panicSliceB(x int, y int)         { Fatal("slice bounds out of range") }
func panicSliceBU(x uint, y int)       { Fatal("slice bounds out of range") }
func panicdivide()                     { Fatal("integer divide by zero") }
func panicshift()                      { Fatal("negative shift amount") }
func panicnil()                        { Fatal("nil dereference") }
func panicmakeslicelen()               { Fatal("makeslice: len out of range") }
func panicunsafeslicelen()             { Fatal("unsafe.Slice: len out of range") }
func panicBoundsFatal()                { Fatal("bounds check out of range") }

// writeBarrier must exist because compiled code tests writeBarrier.enabled
// before storing pointers. It stays zero forever: Kiwi has no GC.
var writeBarrier struct {
	enabled bool
	pad     [3]byte
	needed  bool
	cgo     bool
	alignme uint64
}

// wbZero and wbMove are only emitted behind writeBarrier.enabled checks.
// Because Kiwi has no GC, they are unreachable; trap loudly if ever entered.
func wbZero(typ unsafe.Pointer, dst unsafe.Pointer) { Fatal("wbZero unreachable (no GC)") }
func wbMove(typ unsafe.Pointer, dst, src unsafe.Pointer) {
	Fatal("wbMove unreachable (no GC)")
}

// memequal backs string and array comparison.
func memequal(a, b unsafe.Pointer, size uintptr) bool {
	for i := uintptr(0); i < size; i++ {
		if *(*byte)(unsafe.Add(a, i)) != *(*byte)(unsafe.Add(b, i)) {
			return false
		}
	}
	return true
}

func memequal0(p, q unsafe.Pointer) bool  { return true }
func memequal8(p, q unsafe.Pointer) bool  { return *(*uint8)(p) == *(*uint8)(q) }
func memequal16(p, q unsafe.Pointer) bool { return *(*uint16)(p) == *(*uint16)(q) }
func memequal32(p, q unsafe.Pointer) bool { return *(*uint32)(p) == *(*uint32)(q) }
func memequal64(p, q unsafe.Pointer) bool { return *(*uint64)(p) == *(*uint64)(q) }
func memequal128(p, q unsafe.Pointer) bool {
	return *(*uint64)(p) == *(*uint64)(q) &&
		*(*uint64)(unsafe.Add(p, 8)) == *(*uint64)(unsafe.Add(q, 8))
}
func strequal(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// mapinitnoop is looked up by the linker's dead-code pass. Kiwi has no maps
// (they need an allocator + GC-aware runtime); this exists only so the link
// succeeds. Kernel code that uses a map will fail to link on missing symbols.
func mapinitnoop() {}
