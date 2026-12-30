package runtime

import "unsafe"

// moduledata mirrors the head of the Go 1.22 linker's module descriptor.
//
// The Go linker unconditionally emits a module table into the symbol
// runtime.firstmoduledata and sizes it from type:runtime.moduledata, so the
// toolchain requires this type to exist. Kiwi never reads it (no GC, no
// reflection, no stack unwinding by the runtime), but the layout must be at
// least as large as what the linker writes. Slice and pointer-ish fields are
// represented structurally with the same sizes as the originals.
//
// If the Go toolchain version changes, re-check this against
// $GOROOT/src/runtime/symtab.go (see docs/GO-KERNEL.md).
type moduledata struct {
	pcHeader     unsafe.Pointer
	funcnametab  []byte
	cutab        []uint32
	filetab      []byte
	pctab        []byte
	pclntable    []byte
	ftab         []uintptr // real type: []functab (2 words); size patched below
	findfunctab  uintptr
	minpc, maxpc uintptr

	text, etext           uintptr
	noptrdata, enoptrdata uintptr
	data, edata           uintptr
	bss, ebss             uintptr
	noptrbss, enoptrbss   uintptr
	covctrs, ecovctrs     uintptr
	end, gcdata, gcbss    uintptr
	types, etypes         uintptr
	rodata                uintptr
	gofunc                uintptr
	epclntab              uintptr // added in newer Go toolchains (present in 1.26.3)

	textsectmap  []uintptr
	typelinks    []int32
	itablinks    []unsafe.Pointer
	ptab         []uintptr
	pluginpath   string
	pkghashes    []uintptr
	inittasks    []unsafe.Pointer
	modulename   string
	modulehashes []uintptr

	hasmain uint8

	gcdatamask, gcbssmask [2]uintptr // real type: bitvector {n int32; bytedata *uint8}
	typemap               unsafe.Pointer
	bad                   bool
	next                  *moduledata
}

// firstmoduledata is filled in by the linker at link time.
var firstmoduledata moduledata

// keepModuledataType forces the compiler to emit type:runtime.moduledata,
// which the linker reads to learn the table's size. Pointer-to-struct stored
// in an interface is a static initialiser: no code runs and nothing allocates.
var keepModuledataType any = &firstmoduledata
