package process

import "testing"

func resetProcesses() {
	for i := range procTable {
		procTable[i] = Process{}
	}
	nextPID = 1
	procCount = 0
}

func TestProcessCreateFindAndRemove(t *testing.T) {
	resetProcesses()
	p := New("init", 0x400000)
	if p == nil || p.PID != 1 {
		t.Fatalf("New returned %#v, want PID 1", p)
	}
	if got := Find(p.PID); got != p {
		t.Fatalf("Find returned %#v, want %#v", got, p)
	}
	if !Remove(p.PID) {
		t.Fatal("Remove failed")
	}
	if Find(p.PID) != nil || Count() != 0 {
		t.Fatal("removed process remains in registry")
	}
}

func TestProcessPIDReuse(t *testing.T) {
	resetProcesses()
	first := New("first", 0x400000)
	if first == nil {
		t.Fatal("first process was not created")
	}
	Remove(first.PID)
	second := New("second", 0x401000)
	if second == nil || second.PID != first.PID {
		t.Fatalf("PID reuse returned %#v, want PID %d", second, first.PID)
	}
}

func TestProcessTableCapacity(t *testing.T) {
	resetProcesses()
	for i := 1; i < maxProcesses; i++ {
		if New("process", 0x400000) == nil {
			t.Fatalf("capacity failed at process %d", i)
		}
	}
	if got := New("overflow", 0x400000); got != nil {
		t.Fatalf("overflow process unexpectedly created: %#v", got)
	}
}
