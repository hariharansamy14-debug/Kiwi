package syscall

import (
	arch "kiwi/kernel/arch/x86_64"
	"kiwi/kernel/klog"
)

// OnExit is installed by the kernel process runner to terminate the active
// user process and return cleanly to ring 0. When nil, Exit logs and halts.
var OnExit func(status uint64)

// Exit terminates the active user process if OnExit is installed; otherwise
// logs the status and halts the CPU.
func Exit(status uint64, a1, a2, a3, a4, a5 uint64) uint64 {
	klog.Print("syscall: exit status ")
	klog.Dec(status)
	klog.Print("\n")
	if OnExit != nil {
		OnExit(status)
	}
	arch.Hlt()
	return 0 // unreachable
}
