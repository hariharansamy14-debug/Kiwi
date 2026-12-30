package syscall

import "testing"

func resetTable() {
	for i := range table {
		table[i] = nil
	}
}

func TestDispatchRegisteredSyscall(t *testing.T) {
	resetTable()
	const testNumber = 63
	Register(testNumber, func(a0, a1, a2, a3, a4, a5 uint64) uint64 {
		return a0 + a1 + a2 + a3 + a4 + a5
	})
	if got := Dispatch(testNumber, 1, 2, 3, 4, 5, 6); got != 21 {
		t.Fatalf("Dispatch returned %d, want 21", got)
	}
}

func TestProhibitedAllocatorSyscallsRejected(t *testing.T) {
	resetTable()
	registerCore()
	if table[SysAlloc] != nil {
		t.Fatal("SysAlloc must not be registered")
	}
	if table[SysFree] != nil {
		t.Fatal("SysFree must not be registered")
	}
	if table[SysWrite] == nil || table[SysExit] == nil || table[SysGetPID] == nil {
		t.Fatal("core syscalls missing from table")
	}
}

func TestUnsupportedNetworkSyscallsReturnError(t *testing.T) {
	resetTable()
	registerCore()
	if got := Dispatch(SysSocket, 2, 1, 6, 0, 0, 0); got != ErrUnsupported {
		t.Fatalf("SysSocket returned %#x, want %#x", got, ErrUnsupported)
	}
	if got := Dispatch(SysConnect, 3, 0x1000, 16, 0, 0, 0); got != ErrUnsupported {
		t.Fatalf("SysConnect returned %#x, want %#x", got, ErrUnsupported)
	}
}
