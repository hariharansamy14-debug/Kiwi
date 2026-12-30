package scheduler

import (
	arch "kiwi/kernel/arch/x86_64"
	"kiwi/kernel/klog"
	"kiwi/kernel/task"
	"unsafe"
)

var (
	nextIndex     int
	schedSP       uintptr
	currentTaskID int
	currentRunFn  func()
	switchCount   uint64
)

func taskTrampolineAddr() uintptr

// Init initializes the cooperative scheduler. It registers no fake tasks.
func Init() {
	nextIndex = 0
	schedSP = 0
	currentTaskID = 0
	currentRunFn = nil
	switchCount = 0
	klog.Println("scheduler: initialized")
}

// SwitchCount returns how many context switches RunAll has performed.
func SwitchCount() uint64 { return switchCount }

// CurrentTaskID returns the ID of the task executing inside RunAll, or 0.
func CurrentTaskID() int { return currentTaskID }

// InitTaskFrame prepares a fresh 16-byte-aligned stack frame matching
// arch.SwitchContext's pop order: [R15, R14=g0, R13, R12, BP, BX, RIP=trampoline].
func InitTaskFrame(stackBase, stackSize, g0 uintptr) uintptr {
	if stackBase == 0 || stackSize < 256 {
		return 0
	}
	top := (stackBase + stackSize) &^ 0xF
	sp := top - 56 // 7 * 8 bytes
	frame := (*[7]uintptr)(unsafe.Pointer(sp))
	frame[0] = 0                    // R15
	frame[1] = g0                   // R14 (Go g0)
	frame[2] = 0                    // R13
	frame[3] = 0                    // R12
	frame[4] = 0                    // BP
	frame[5] = 0                    // BX
	frame[6] = taskTrampolineAddr() // RIP
	return sp
}

// runCurrentTask is invoked once per task by taskTrampoline.
func runCurrentTask() {
	fn := currentRunFn
	if fn != nil {
		fn()
	}
	ExitCurrent()
}

var activeYieldSlot uintptr

// Yield suspends the currently running task, persisting its exact resumed
// stack pointer into the task table before switching back to schedSP.
func Yield() {
	if currentTaskID == 0 || schedSP == 0 {
		return
	}
	id := currentTaskID
	task.SetState(id, task.StateReady)
	switchCount++
	arch.SwitchContext(&activeYieldSlot, schedSP)
}

// ExitCurrent marks the active task StateDone and switches back to schedSP.
func ExitCurrent() {
	if currentTaskID == 0 || schedSP == 0 {
		return
	}
	id := currentTaskID
	task.SetState(id, task.StateDone)
	currentTaskID = 0
	currentRunFn = nil
	activeYieldSlot = 0
	switchCount++
	var discard uintptr
	arch.SwitchContext(&discard, schedSP)
}

// RunAll executes all registered StateReady tasks that have a non-zero SavedRSP
// using genuine arch.SwitchContext switches until none remain runnable.
func RunAll() {
	for {
		n := task.Count()
		if n == 0 {
			return
		}
		found := false
		for checked := 0; checked < n; checked++ {
			if nextIndex >= n {
				nextIndex = 0
			}
			idx := nextIndex
			nextIndex++
			if nextIndex >= n {
				nextIndex = 0
			}
			t, ok := task.TaskAt(idx)
			if !ok || t.State != task.StateReady || !t.Runnable || t.SavedRSP == 0 || t.Run == nil {
				continue
			}
			found = true
			if !task.SetState(t.ID, task.StateRunning) {
				continue
			}
			currentTaskID = t.ID
			currentRunFn = t.Run
			activeYieldSlot = 0
			switchCount++
			arch.SwitchContext(&schedSP, t.SavedRSP)
			// Back in scheduler context after Yield or ExitCurrent.
			if activeYieldSlot != 0 {
				task.SetSavedRSP(t.ID, activeYieldSlot)
				activeYieldSlot = 0
			}
			currentTaskID = 0
			currentRunFn = nil
			break
		}
		if !found {
			return
		}
	}
}

// Tick runs one runnable inline task (legacy compatibility path when no
// dedicated context stack was supplied).
func Tick() {
	count := task.Count()
	if count == 0 {
		return
	}
	for checked := 0; checked < count; checked++ {
		if nextIndex >= count {
			nextIndex = 0
		}
		current := nextIndex
		nextIndex++
		if nextIndex >= count {
			nextIndex = 0
		}
		t, ok := task.TaskAt(current)
		if !ok || t.State != task.StateReady || !t.Runnable || t.Run == nil {
			continue
		}
		if t.SavedRSP != 0 {
			continue // context-switched tasks run through RunAll
		}
		t.Run()
		return
	}
}
