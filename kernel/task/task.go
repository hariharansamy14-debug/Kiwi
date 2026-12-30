package task

import "kiwi/kernel/sync"

const MaxTasks = 64

// Explicit task lifecycle states.
const (
	StateUnused uint8 = iota
	StateReady
	StateRunning
	StateDone
)

// Task represents one cooperative kernel task with optional dedicated stack
// and saved SwitchContext stack pointer.
type Task struct {
	ID           int
	Name         string
	Run          func()
	Runnable     bool
	State        uint8
	Stack        uintptr
	KernelStack  uintptr
	AddressSpace uintptr
	SavedRSP     uintptr
}

var (
	tasks [MaxTasks]Task
	count int
	lock  sync.SpinLock
)

// LegalTransition reports whether transitioning from -> to is permitted.
func LegalTransition(from, to uint8) bool {
	switch from {
	case StateUnused:
		return to == StateReady
	case StateReady:
		return to == StateRunning || to == StateDone
	case StateRunning:
		return to == StateReady || to == StateDone
	case StateDone:
		return false // terminal state: never re-run a finished task
	default:
		return false
	}
}

// AddTask registers a task. It returns false if the table is full or the ID
// is duplicate.
func AddTask(t *Task) bool {
	if t == nil || t.ID <= 0 {
		return false
	}
	lock.Acquire()
	for i := 0; i < count; i++ {
		if tasks[i].ID == t.ID {
			lock.Release()
			return false
		}
	}
	if count >= MaxTasks {
		lock.Release()
		return false
	}
	tasks[count] = *t
	tasks[count].Runnable = true
	tasks[count].State = StateReady
	count++
	lock.Release()
	return true
}

// RemoveTask removes a task and compacts the fixed task table.
func RemoveTask(id int) bool {
	lock.Acquire()
	for i := 0; i < count; i++ {
		if tasks[i].ID != id {
			continue
		}
		for j := i + 1; j < count; j++ {
			tasks[j-1] = tasks[j]
		}
		count--
		tasks[count] = Task{}
		lock.Release()
		return true
	}
	lock.Release()
	return false
}

// SetRunnable changes whether a task participates in scheduler progress.
func SetRunnable(id int, runnable bool) bool {
	lock.Acquire()
	for i := 0; i < count; i++ {
		if tasks[i].ID == id {
			if tasks[i].State == StateDone {
				lock.Release()
				return false
			}
			tasks[i].Runnable = runnable
			lock.Release()
			return true
		}
	}
	lock.Release()
	return false
}

// SetState updates a task's lifecycle state if the transition is legal.
func SetState(id int, next uint8) bool {
	lock.Acquire()
	for i := 0; i < count; i++ {
		if tasks[i].ID != id {
			continue
		}
		if !LegalTransition(tasks[i].State, next) {
			lock.Release()
			return false
		}
		tasks[i].State = next
		tasks[i].Runnable = (next == StateReady || next == StateRunning)
		lock.Release()
		return true
	}
	lock.Release()
	return false
}

// SetSavedRSP persists the task's suspended stack pointer.
func SetSavedRSP(id int, rsp uintptr) bool {
	lock.Acquire()
	for i := 0; i < count; i++ {
		if tasks[i].ID == id {
			tasks[i].SavedRSP = rsp
			lock.Release()
			return true
		}
	}
	lock.Release()
	return false
}

// Count returns the number of registered tasks.
func Count() int {
	lock.Acquire()
	n := count
	lock.Release()
	return n
}

// TaskAt returns a value copy of the task at index and true, or a zero Task
// and false if index is invalid. Returning a copy avoids exposing a pointer
// to mutable table storage after releasing the lock.
func TaskAt(index int) (Task, bool) {
	lock.Acquire()
	if index < 0 || index >= count {
		lock.Release()
		return Task{}, false
	}
	result := tasks[index]
	lock.Release()
	return result, true
}
