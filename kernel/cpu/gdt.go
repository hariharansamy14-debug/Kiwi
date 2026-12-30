// Package cpu initialises per-CPU architectural state: GDT, TSS and feature
// detection. Phase 2 handles the boot CPU only; per-CPU copies arrive with SMP.
package cpu

import (
	"unsafe"

	arch "kiwi/kernel/arch/x86_64"
)

// Segment selectors (index<<3 | RPL).
// Note: the 64-bit TSS descriptor occupies TWO 8-byte slots (0x18 and 0x20).
const (
	SelKernelCode = 0x08
	SelKernelData = 0x10
	SelTSS        = 0x18 // occupies GDT slots 3 and 4 (0x18..0x27)
	SelUserData   = 0x28 // GDT slot 5 (with RPL3 => 0x2B)
	SelUserCode   = 0x30 // GDT slot 6 (with RPL3 => 0x33)
)

const (
	gdtCode64   = 0x00AF9A000000FFFF // present, DPL0, 64-bit code, readable
	gdtData     = 0x00CF92000000FFFF // present, DPL0, data, writable
	gdtUserCode = 0x00AFFA000000FFFF // present, DPL3, 64-bit code, readable
	gdtUserData = 0x00CFF2000000FFFF // present, DPL3, data, writable
)

// IST1 index used by the double-fault gate.
const ISTDoubleFault = 1

var (
	gdt [7]uint64 // null, code, data, TSS(lo), TSS(hi), user data, user code

	// The hardware TSS is 104 bytes with unaligned 64-bit fields, so it is kept
	// as raw 32-bit words rather than a Go struct (Go would insert padding).
	tss [26]uint32

	// Dedicated stack for ring3->ring0 kernel transitions (TSS.RSP0).
	// Kept strictly separate from doubleFaultStack so a normal syscall or
	// interrupt cannot corrupt the emergency #DF stack.
	kernelTrapStack [16384]byte

	// Dedicated stack for the double-fault handler. A double fault is often
	// caused by a broken kernel stack, so it must not run on that stack.
	doubleFaultStack [16384]byte
)

func setTSSStack(wordIndex int, top uintptr) {
	tss[wordIndex] = uint32(top)
	tss[wordIndex+1] = uint32(top >> 32)
}

func getTSSStack(wordIndex int) uintptr {
	return uintptr(uint64(tss[wordIndex]) | uint64(tss[wordIndex+1])<<32)
}

// InitGDT builds and loads the GDT and TSS, then reloads the segment registers.
//
// unsafe: takes the addresses of gdt/tss for the CPU's descriptor registers.
// Invariant: both arrays live in static BSS for the whole kernel lifetime and
// are never moved. Guarantor: Go linker + Kiwi (no GC, no moving). If violated:
// the CPU would read freed/moved memory as descriptors => #GP/triple fault.
func InitGDT() {
	gdt[0] = 0
	gdt[1] = gdtCode64
	gdt[2] = gdtData

	// TSS: RSP0 (offset 4) is the stack used on ring3->ring0 transitions.
	// IST1 (offset 0x24) is strictly for #DF emergency handling.
	// x86-64 ABI requires 16-byte aligned stack tops.
	trapTop := (uintptr(unsafe.Pointer(&kernelTrapStack)) + uintptr(len(kernelTrapStack))) &^ 0xF
	dfTop := (uintptr(unsafe.Pointer(&doubleFaultStack)) + uintptr(len(doubleFaultStack))) &^ 0xF
	setTSSStack(1, trapTop) // RSP0
	setTSSStack(9, dfTop)   // IST1
	tss[25] = 104 << 16     // IOPB offset = size of TSS => no I/O permission bitmap

	base := uint64(uintptr(unsafe.Pointer(&tss)))
	limit := uint64(len(tss)*4 - 1)
	gdt[3] = (limit & 0xFFFF) | ((base & 0xFFFFFF) << 16) | (0x89 << 40) |
		(((limit >> 16) & 0xF) << 48) | (((base >> 24) & 0xFF) << 56)
	gdt[4] = base >> 32
	gdt[5] = gdtUserData
	gdt[6] = gdtUserCode

	arch.Lgdt(uintptr(unsafe.Pointer(&gdt)), uint16(len(gdt)*8-1))
	arch.ReloadSegments(SelKernelCode, SelKernelData)
	arch.Ltr(SelTSS)
}

// SetKernelStack updates TSS.RSP0 for ring3-to-ring0 privilege transitions.
func SetKernelStack(top uintptr) {
	setTSSStack(1, top&^0xF)
}

// TSSStacks returns the configured RSP0 and IST1 stack-top addresses.
func TSSStacks() (rsp0, ist1 uintptr) {
	return getTSSStack(1), getTSSStack(9)
}

// KernelTrapStackBounds returns the base address and byte size of kernelTrapStack.
func KernelTrapStackBounds() (base, size uintptr) {
	return uintptr(unsafe.Pointer(&kernelTrapStack)), uintptr(len(kernelTrapStack))
}

// DoubleFaultStackBounds returns the base address and byte size of doubleFaultStack.
func DoubleFaultStackBounds() (base, size uintptr) {
	return uintptr(unsafe.Pointer(&doubleFaultStack)), uintptr(len(doubleFaultStack))
}
