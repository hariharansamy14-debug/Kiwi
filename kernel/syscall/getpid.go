package syscall

import (
	"kiwi/kernel/klog"
	"kiwi/kernel/process"
)

// CurrentPID returns the active user process ID when installed by the kernel
// process runner.
var CurrentPID func() uint64

// GetPID returns the active user process PID if set, or the first registered
// process PID as fallback.
func GetPID() uint64 {
	pid := uint64(0)
	if CurrentPID != nil {
		pid = CurrentPID()
	} else {
		for i := uint64(1); i < 64; i++ {
			if process.Find(i) != nil {
				pid = i
				break
			}
		}
	}
	klog.Print("syscall: getpid -> ")
	klog.Dec(pid)
	klog.Print("\n")
	return pid
}
