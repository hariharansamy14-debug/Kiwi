package process

import (
	"kiwi/kernel/klog"
)

// Process represents a minimal user‑space process.
// In this early stage it only holds an ID, a name, and the entry point
// address of the loaded ELF binary.
type Process struct {
	Used         bool
	PID          uint64
	Name         string
	Entry        uintptr
	UserStack    uintptr
	KernelStack  uintptr
	AddressSpace uintptr
	State        uint8
}

const (
	ProcessReady uint8 = iota
	ProcessRunning
	ProcessExited
)

const maxProcesses = 64

var (
	nextPID   uint64 = 1
	procCount int
	procTable [maxProcesses]Process
)

// New creates a Process struct from a loaded ELF entry address.
func New(name string, entry uintptr) *Process {
	if procCount >= maxProcesses-1 {
		return nil
	}
	pid := nextPID
	for pid < maxProcesses && procTable[pid].Used {
		pid++
	}
	if pid == 0 || pid >= maxProcesses {
		return nil
	}
	nextPID = pid + 1
	procTable[pid] = Process{Used: true, PID: pid, Name: name, Entry: entry, State: ProcessReady}
	procCount++
	return &procTable[pid]
}

// Find returns a process by PID or nil if not found.
func Find(pid uint64) *Process {
	if pid == 0 || pid >= maxProcesses {
		return nil
	}
	if !procTable[pid].Used {
		return nil
	}
	return &procTable[pid]
}

// Remove releases a process-table slot and returns whether it existed.
func Remove(pid uint64) bool {
	if pid == 0 || pid >= maxProcesses || !procTable[pid].Used {
		return false
	}
	procTable[pid] = Process{}
	procCount--
	if nextPID > pid {
		nextPID = pid
	}
	return true
}

// Count returns the number of registered processes.
func Count() int { return procCount }

// Simple placeholder for executing a process – in the future this will
// switch to user mode and start the task.
func (p *Process) Run() {
	klog.Print("process: run PID ")
	klog.Dec(p.PID)
	klog.Print(" (")
	klog.Print(p.Name)
	klog.Println(") - not implemented yet")
	// TODO: set up user stack, switch to user mode, jump to p.Entry.
}