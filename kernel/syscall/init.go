package syscall

import (
	"kiwi/kernel/klog"
)

// registerCore populates the syscall table without invoking serial I/O so it
// can be verified directly by host unit tests.
func registerCore() {
	Register(SysWrite, func(a0, a1, a2, a3, a4, a5 uint64) uint64 {
		return Write(a0, uintptr(a1), a2)
	})
	Register(SysExit, func(a0, a1, a2, a3, a4, a5 uint64) uint64 {
		Exit(a0, a1, a2, a3, a4, a5)
		return 0
	})
	Register(SysGetPID, func(a0, a1, a2, a3, a4, a5 uint64) uint64 {
		return GetPID()
	})
	Register(SysOpen, func(a0, a1, a2, a3, a4, a5 uint64) uint64 {
		return Open(uintptr(a0), a1)
	})
	Register(SysRead, func(a0, a1, a2, a3, a4, a5 uint64) uint64 {
		return Read(a0, uintptr(a1), a2)
	})
	Register(SysClose, func(a0, a1, a2, a3, a4, a5 uint64) uint64 {
		return Close(a0)
	})
	Register(SysSocket, func(a0, a1, a2, a3, a4, a5 uint64) uint64 {
		return Socket(a0, a1, a2)
	})
	Register(SysConnect, func(a0, a1, a2, a3, a4, a5 uint64) uint64 {
		return Connect(a0, uintptr(a1), a2)
	})
}

// Init registers the core syscalls for the early kernel.
// It is called from kernel/main after scheduler initialization.
//
// Security note: raw physical frame allocator syscalls (SysAlloc, SysFree) are
// deliberately NOT registered on the DPL3 syscall table. Kernel memory
// management must remain internal until a validated userspace memory API exists.
func Init() {
	registerCore()
	klog.Println("syscall: core syscalls registered (SysAlloc/SysFree disabled)")
}
