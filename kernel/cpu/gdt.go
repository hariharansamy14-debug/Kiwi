// Package cpu initialises per-CPU architectural state: GDT, TSS and feature
// detection. Phase 2 handles the boot CPU only; per-CPU copies arrive with SMP.
package cpu

import (
	"unsafe"

	arch "kiwi/kernel/arch/x86_64"
)

// Segment selectors (index<<3 | RPL). User segments are added with Phase 5.
const (
	SelKernelCode = 0x08
	SelKernelData = 0x10
	SelTSS        = 0x18 // occupies two GDT slots (16-byte descriptor)
)

const (
	gdtCode64 = 0x00AF9A000000FFFF // present, DPL0, 64-bit code, readable
	gdtData   = 0x00CF92000000FFFF // present, DPL0, data, writable
)

// IST1 index used by the double-fault gate.
const ISTDoubleFault = 1

var (
	gdt [5]uint64 // null, code, data, TSS(lo), TSS(hi)

	// The hardware TSS is 104 bytes with unaligned 64-bit fields, so it is kept
	// as raw 32-bit words rather than a Go struct (Go would insert padding).
	tss [26]uint32

	// Dedicated stack for the double-fault handler. A double fault is often
	// caused by a broken kernel stack, so it must not run on that stack.
	doubleFaultStack [16384]byte
)

func setTSSStack(wordIndex int, top uintptr) {
	tss[wordIndex] = uint32(top)
	tss[wordIndex+1] = uint32(top >> 32)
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

	// TSS: RSP0 (offset 4) is the stack used on ring3->ring0 transitions; unused
	// until Phase 5 but set now so it is never garbage. IST1 (offset 0x24).
	top := uintptr(unsafe.Pointer(&doubleFaultStack)) + uintptr(len(doubleFaultStack))
	setTSSStack(1, top)  // RSP0 (placeholder: same stack until user mode exists)
	setTSSStack(9, top)  // IST1
	tss[25] = 104 << 16 // IOPB offset = size of TSS => no I/O permission bitmap

	base := uint64(uintptr(unsafe.Pointer(&tss)))
	limit := uint64(len(tss)*4 - 1)
	gdt[3] = (limit & 0xFFFF) | ((base & 0xFFFFFF) << 16) | (0x89 << 40) |
		(((limit >> 16) & 0xF) << 48) | (((base >> 24) & 0xFF) << 56)
	gdt[4] = base >> 32

	arch.Lgdt(uintptr(unsafe.Pointer(&gdt)), uint16(len(gdt)*8-1))
	arch.ReloadSegments(SelKernelCode, SelKernelData)
	arch.Ltr(SelTSS)
}
