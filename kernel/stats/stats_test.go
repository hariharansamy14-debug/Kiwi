package stats

import "testing"

func resetStats() {
	TickCount = 0
	ProcessCount = 0
	SyscallCount = 0
	PageFaultCount = 0
	BytesAllocated = 0
	BytesFreed = 0
	PacketReceived = 0
	PacketSent = 0
}

func TestStatsSnapshot(t *testing.T) {
	resetStats()
	RecordTick()
	RecordSyscall()
	RecordAllocation(4096)
	RecordPacketReceive()
	got := Snapshot()
	if got[0] != 1 || got[2] != 1 || got[4] != 4096 || got[6] != 1 {
		t.Fatalf("unexpected snapshot: %v", got)
	}
}
