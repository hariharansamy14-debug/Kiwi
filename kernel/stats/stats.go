package stats

const MaxProcesses = 64

var (
	TickCount      uint64
	ProcessCount   uint64
	SyscallCount   uint64
	PageFaultCount uint64
	BytesAllocated uint64
	BytesFreed     uint64
	PacketReceived uint64
	PacketSent     uint64
)

func RecordTick()                   { TickCount++ }
func RecordSyscall()                { SyscallCount++ }
func RecordPageFault()              { PageFaultCount++ }
func RecordAllocation(bytes uint64) { BytesAllocated += bytes }
func RecordFree(bytes uint64)       { BytesFreed += bytes }
func RecordPacketReceive()          { PacketReceived++ }
func RecordPacketSend()             { PacketSent++ }

func Snapshot() [8]uint64 {
	return [8]uint64{TickCount, ProcessCount, SyscallCount, PageFaultCount,
		BytesAllocated, BytesFreed, PacketReceived, PacketSent}
}
