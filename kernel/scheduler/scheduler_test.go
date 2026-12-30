package scheduler

import (
	"kiwi/kernel/task"
	"testing"
)

func TestTaskStateTransitions(t *testing.T) {
	if !task.LegalTransition(task.StateUnused, task.StateReady) {
		t.Fatal("Unused -> Ready should be legal")
	}
	if !task.LegalTransition(task.StateReady, task.StateRunning) {
		t.Fatal("Ready -> Running should be legal")
	}
	if !task.LegalTransition(task.StateRunning, task.StateReady) {
		t.Fatal("Running -> Ready (yield) should be legal")
	}
	if !task.LegalTransition(task.StateRunning, task.StateDone) {
		t.Fatal("Running -> Done should be legal")
	}
	if task.LegalTransition(task.StateDone, task.StateReady) || task.LegalTransition(task.StateDone, task.StateRunning) {
		t.Fatal("Done must be terminal")
	}
}

func TestInitTaskFrameRejectsTinyStack(t *testing.T) {
	if sp := InitTaskFrame(0, 4096, 0); sp != 0 {
		t.Fatalf("accepted zero stack base: %#x", sp)
	}
	if sp := InitTaskFrame(0x400000, 64, 0); sp != 0 {
		t.Fatalf("accepted undersized stack: %#x", sp)
	}
}
