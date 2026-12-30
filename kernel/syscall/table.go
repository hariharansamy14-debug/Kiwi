package syscall

import "kiwi/kernel/klog"

// SyscallHandler is the signature for a syscall implementation.
// The first six arguments correspond to registers a0-a5 passed from user space.
type SyscallHandler func(a0, a1, a2, a3, a4, a5 uint64) uint64

const maxSyscall = 64

var (
	table [maxSyscall + 1]SyscallHandler
)

// Register adds a handler for a syscall number. It panics if the number is
// already registered – this helps catch duplicate registrations during init.
func Register(num uint64, h SyscallHandler) {
	if num > maxSyscall {
		klog.Panic("syscall: number out of range")
	}
	if table[num] != nil {
		klog.Panic("syscall: duplicate registration")
	}
	table[num] = h
}

// Dispatch looks up the handler for a given syscall number and invokes it.
// If the number is not known it returns ^uint64(0) as an error sentinel.
func Dispatch(num uint64, a0, a1, a2, a3, a4, a5 uint64) uint64 {
	if num <= maxSyscall && table[num] != nil {
		return table[num](a0, a1, a2, a3, a4, a5)
	}
	klog.Print("syscall: unknown number ")
	klog.Dec(num)
	klog.Print("\n")
	return ^uint64(0)
}
