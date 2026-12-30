package sync

// SpinLock implements a non-recursive test-and-set spin lock for single-CPU
// kernel code. For locks that may be contended with interrupt handlers on the
// same CPU, use AcquireIRQSave / ReleaseIRQRestore so the prior RFLAGS.IF
// state is preserved and restored (never blindly re-enabled).
//
// SMP note: atomicity and memory ordering for multiprocessor contention will
// require full verification before SMP is claimed.
type SpinLock struct {
	locked uint32
}

//go:noescape
func compareAndSwapUint32(address *uint32, old, new uint32) bool

//go:noescape
func storeUint32(address *uint32, value uint32)
func saveAndDisableIRQ() uint64
func restoreIRQ(flags uint64)
func pause()

// Acquire takes the lock in non-interrupt-contended context.
func (l *SpinLock) Acquire() {
	for !compareAndSwapUint32(&l.locked, 0, 1) {
		pause()
	}
}

// Release releases a lock acquired with Acquire.
func (l *SpinLock) Release() {
	storeUint32(&l.locked, 0)
}

// AcquireIRQSave saves RFLAGS, disables interrupts on the current CPU, and
// acquires the lock. Pass the returned flags value to ReleaseIRQRestore.
func (l *SpinLock) AcquireIRQSave() uint64 {
	flags := saveAndDisableIRQ()
	l.Acquire()
	return flags
}

// ReleaseIRQRestore releases the lock and restores the saved RFLAGS.IF state.
func (l *SpinLock) ReleaseIRQRestore(flags uint64) {
	l.Release()
	restoreIRQ(flags)
}
