package syscall

import (
	"testing"
	"unsafe"
)

func TestValidateUserRange(t *testing.T) {
	cases := []struct {
		name string
		ptr  uintptr
		len  uint64
		want bool
	}{
		{"zero length allowed", 0, 0, true},
		{"null pointer rejected", 0, 1, false},
		{"low kernel address rejected", 0x1000, 16, false},
		{"inside 1GiB identity map rejected", 0x3fffffff, 1, false},
		{"valid user start", uintptr(UserMinAddr), 64, true},
		{"exceeds MaxIOBytes", uintptr(UserMinAddr), MaxIOBytes + 1, false},
		{"crosses canonical half limit", uintptr(UserMaxAddr - 8), 16, false},
		{"kernel higher-half rejected", uintptr(0xffffffff80000000), 8, false},
		{"uint64 overflow rejected", uintptr(UserMinAddr), ^uint64(0), false},
	}
	for _, tc := range cases {
		if got := ValidateUserRange(tc.ptr, tc.len); got != tc.want {
			t.Fatalf("%s: ValidateUserRange(%#x, %d)=%v, want %v", tc.name, tc.ptr, tc.len, got, tc.want)
		}
	}
}

func TestCopyHelpersFailClosedWithoutValidator(t *testing.T) {
	old := UserRangeValidator
	defer func() { UserRangeValidator = old }()

	UserRangeValidator = nil
	var buf [8]byte
	if copyFromUser(buf[:], uintptr(UserMinAddr)) {
		t.Fatal("copyFromUser succeeded without UserRangeValidator")
	}
	if copyToUser(uintptr(UserMinAddr), buf[:]) {
		t.Fatal("copyToUser succeeded without UserRangeValidator")
	}
	if _, ok := copyUserCString(buf[:], uintptr(UserMinAddr)); ok {
		t.Fatal("copyUserCString succeeded without UserRangeValidator")
	}
}

func TestCopyHelpersRejectPageCrossingDeniedByValidator(t *testing.T) {
	old := UserRangeValidator
	defer func() { UserRangeValidator = old }()

	UserRangeValidator = func(addr uintptr, length uint64, writable bool) bool {
		// Reject any range that crosses page boundary UserMinAddr+0x1000.
		return uint64(addr)+length <= UserMinAddr+0x1000
	}
	var buf [16]byte
	if copyFromUser(buf[:], uintptr(UserMinAddr+0xff8)) {
		t.Fatal("copyFromUser bypassed page-table validator on page crossing")
	}
	if copyToUser(uintptr(UserMinAddr+0xff8), buf[:]) {
		t.Fatal("copyToUser bypassed page-table validator on page crossing")
	}
	// Reject any address during copyUserCString byte-by-byte walk.
	UserRangeValidator = func(addr uintptr, length uint64, writable bool) bool {
		return false
	}
	if _, ok := copyUserCString(buf[:], uintptr(UserMinAddr+0xff8)); ok {
		t.Fatal("copyUserCString bypassed page-table validator")
	}
}

func TestReadAndWriteRejectInvalidPointers(t *testing.T) {
	old := UserRangeValidator
	defer func() { UserRangeValidator = old }()
	UserRangeValidator = nil

	if got := Write(1, 0x1000, 4); got != ErrUnsupported {
		t.Fatalf("Write accepted kernel pointer: %#x", got)
	}
	if got := Write(1, uintptr(UserMinAddr), MaxIOBytes+1); got != ErrUnsupported {
		t.Fatalf("Write accepted oversized count: %#x", got)
	}
	if got := Write(2, uintptr(UserMinAddr), 4); got != ErrUnsupported {
		t.Fatalf("Write accepted unsupported fd: %#x", got)
	}
	if got := Read(3, 0x1000, 4); got != ErrUnsupported {
		t.Fatalf("Read accepted kernel pointer: %#x", got)
	}
	if got := Read(3, uintptr(UserMinAddr), ^uint64(0)); got != ErrUnsupported {
		t.Fatalf("Read accepted overflowing count: %#x", got)
	}
	// Ensure zero-length Write returns 0 without touching the pointer.
	if got := Write(1, 0, 0); got != 0 {
		t.Fatalf("zero-length Write returned %#x, want 0", got)
	}
	// Open fails closed with no validator.
	if got := Open(uintptr(UserMinAddr), 0); got != ErrUnsupported {
		t.Fatalf("Open succeeded without validator: %#x", got)
	}
}

func TestFDAllocReusesClosedSlots(t *testing.T) {
	fdMu.Acquire()
	for i := range fdTable {
		fdTable[i] = fdEntry{}
	}
	fdNext = 3
	fdMu.Release()

	// Fill all slots 3..maxFD-1.
	for i := 3; i < maxFD; i++ {
		fd := fdAlloc()
		if fd < 3 || fd >= maxFD {
			t.Fatalf("fdAlloc failed at slot %d: got %d", i, fd)
		}
		fdMu.Acquire()
		fdTable[fd].PathLen = 1
		fdMu.Release()
	}
	if got := fdAlloc(); got != -1 {
		t.Fatalf("fdAlloc succeeded when full: %d", got)
	}
	if got := Close(5); got != 0 {
		t.Fatalf("Close(5) failed: %#x", got)
	}
	if got := fdAlloc(); got != 5 {
		t.Fatalf("fdAlloc did not reuse closed fd 5: got %d", got)
	}
	// Ensure unused var warning never happens if pointer arithmetic changes.
	_ = unsafe.Sizeof(fdEntry{})
}
