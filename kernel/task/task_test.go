package task

import "testing"

func resetTasks() {
	lock.Acquire()
	count = 0
	for i := range tasks {
		tasks[i] = Task{}
	}
	lock.Release()
}

func TestAddRemoveAndFindTask(t *testing.T) {
	resetTasks()
	if !AddTask(&Task{ID: 1, Name: "one", Run: func() {}}) {
		t.Fatal("failed to add task")
	}
	if !AddTask(&Task{ID: 2, Name: "two", Run: func() {}}) {
		t.Fatal("failed to add second task")
	}
	if Count() != 2 {
		t.Fatalf("Count=%d, want 2", Count())
	}
	if !RemoveTask(1) {
		t.Fatal("failed to remove task")
	}
	if got, ok := TaskAt(0); !ok || got.ID != 2 {
		t.Fatalf("compaction result=%+v ok=%v, want task ID 2", got, ok)
	}
	if _, ok := TaskAt(99); ok {
		t.Fatal("out-of-range TaskAt unexpectedly succeeded")
	}
}

func TestTaskAtReturnsSnapshotCopy(t *testing.T) {
	resetTasks()
	if !AddTask(&Task{ID: 10, Name: "snap", Run: func() {}}) {
		t.Fatal("failed to add task")
	}
	snap, ok := TaskAt(0)
	if !ok {
		t.Fatal("TaskAt failed")
	}
	snap.ID = 999
	snap.Runnable = false
	fresh, ok := TaskAt(0)
	if !ok || fresh.ID != 10 || !fresh.Runnable {
		t.Fatalf("mutating snapshot altered task table: %+v", fresh)
	}
}

func TestDuplicateTaskAndCapacity(t *testing.T) {
	resetTasks()
	if !AddTask(&Task{ID: 1, Name: "one", Run: func() {}}) {
		t.Fatal("failed to add task")
	}
	if AddTask(&Task{ID: 1, Name: "duplicate", Run: func() {}}) {
		t.Fatal("duplicate task ID was accepted")
	}
	for id := 2; id <= MaxTasks; id++ {
		if !AddTask(&Task{ID: id, Name: "task", Run: func() {}}) {
			t.Fatalf("failed to fill task table at ID %d", id)
		}
	}
	if AddTask(&Task{ID: MaxTasks + 1, Name: "overflow", Run: func() {}}) {
		t.Fatal("task table overflow was accepted")
	}
}

func TestSetRunnable(t *testing.T) {
	resetTasks()
	if !AddTask(&Task{ID: 7, Name: "test", Run: func() {}}) {
		t.Fatal("failed to add task")
	}
	if !SetRunnable(7, false) {
		t.Fatal("failed to disable task")
	}
	if got, ok := TaskAt(0); !ok || got.Runnable {
		t.Fatalf("task Runnable=%v ok=%v, want false", got.Runnable, ok)
	}
	if SetRunnable(999, false) {
		t.Fatal("unknown task ID unexpectedly found")
	}
}
