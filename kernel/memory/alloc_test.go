package memory

import "testing"

func TestAllocFreeAlignmentAndBounds(t *testing.T) {
	frames := initAllocator(8 * 1024)
	if frames == 0 {
		t.Fatal("expected available frames")
	}

	first := Alloc()
	second := Alloc()
	if first != allocatorStart || second != first+frameSize {
		t.Fatalf("unexpected allocated frames: %#x, %#x", first, second)
	}

	Free(first + 1)
	if got := Alloc(); got != second+frameSize {
		t.Fatalf("unaligned free released a frame: got %#x", got)
	}

	Free(first)
	if got := Alloc(); got != first {
		t.Fatalf("freed frame was not reused: got %#x, want %#x", got, first)
	}
}

func TestAllocatorHonorsMemoryLimits(t *testing.T) {
	if frames := initAllocator(2 * 1024); frames != 0 {
		t.Fatalf("frames below reserved image range: got %d, want 0", frames)
	}
	if got := Alloc(); got != 0 {
		t.Fatalf("allocation without available memory returned %#x", got)
	}

	frames := initAllocator(2 * 1024 * 1024)
	want := (maxPhysicalAddress - allocatorStart) / frameSize
	if frames != want {
		t.Fatalf("allocator exceeded identity map: got %d frames, want %d", frames, want)
	}
}

func TestDoubleFreeAndInvalidFreeDetection(t *testing.T) {
	initAllocator(8 * 1024)
	f := Alloc()
	if f == 0 {
		t.Fatal("Alloc failed")
	}
	if !FreeChecked(f) {
		t.Fatal("first FreeChecked failed")
	}
	if FreeChecked(f) {
		t.Fatal("double FreeChecked unexpectedly succeeded")
	}
	if FreeChecked(f + 1) {
		t.Fatal("unaligned FreeChecked unexpectedly succeeded")
	}
	if FreeChecked(0x1000) {
		t.Fatal("out-of-range FreeChecked unexpectedly succeeded")
	}
	st := AllocatorStats()
	if st.UsedFrames != 0 || st.DoubleFrees != 1 || st.InvalidFrees != 2 {
		t.Fatalf("unexpected stats: %+v", st)
	}
}

func TestAllocatorExhaustion(t *testing.T) {
	// 4 MiB allocator start + 2 frames (8 KiB) above 4 MiB => memUpper = 3*1024 + 8 KiB.
	const memUpper = 3*1024 + 8
	if got := initAllocator(memUpper); got != 2 {
		t.Fatalf("initAllocator=%d frames, want 2", got)
	}
	f1 := Alloc()
	f2 := Alloc()
	if f1 == 0 || f2 == 0 || f1 == f2 {
		t.Fatalf("expected two distinct frames, got %#x, %#x", f1, f2)
	}
	if f3 := Alloc(); f3 != 0 {
		t.Fatalf("Alloc after exhaustion returned %#x, want 0", f3)
	}
	if !FreeChecked(f1) || Alloc() != f1 {
		t.Fatal("failed to reallocate freed frame after exhaustion")
	}
}
