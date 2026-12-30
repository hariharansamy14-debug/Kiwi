package syscall

import "unsafe"

const (
	// UserMinAddr excludes page 0 and the entire 1 GiB kernel identity map
	// (0x00000000..0x3fffffff) from user-supplied syscall pointers.
	UserMinAddr uint64 = 0x40000000

	// UserMaxAddr is the exclusive upper bound of the canonical lower half
	// on 4-level x86_64 paging.
	UserMaxAddr uint64 = 0x0000800000000000

	// MaxIOBytes caps single-call read/write buffer sizes to prevent unbounded
	// kernel loops and stack exhaustion.
	MaxIOBytes uint64 = 4096

	// MaxPathBytes caps user-supplied filesystem path lengths (including NUL).
	MaxPathBytes uint64 = 256
)

// UserRangeValidator verifies that [addr, addr+length) is backed by present,
// user-accessible pages (and writable pages when writable is true).
//
// In kernel mode, main.main installs memory.CheckUserRange. Failing closed
// when nil ensures unvalidated pointers can never be dereferenced.
var UserRangeValidator func(addr uintptr, length uint64, writable bool) bool

// UserAccessBegin and UserAccessEnd bracket narrowly scoped kernel reads and
// writes to validated user memory. When CR4.SMAP is active, main wires these
// to arch.Stac and arch.Clac. They remain nil (no-op) when SMAP is unavailable.
var (
	UserAccessBegin func()
	UserAccessEnd   func()
)

// ValidateUserRange checks canonical user-half bounds, integer overflow,
// non-zero base, and the per-syscall length cap.
func ValidateUserRange(ptr uintptr, length uint64) bool {
	if length == 0 {
		return true
	}
	if ptr == 0 || length > MaxIOBytes {
		return false
	}
	addr := uint64(ptr)
	if addr < UserMinAddr || addr >= UserMaxAddr {
		return false
	}
	return UserMaxAddr-addr >= length
}

// copyFromUser validates every byte of [src, src+len(dst)) via both bounds
// checking and the active page-table validator before copying into dst.
func copyFromUser(dst []byte, src uintptr) bool {
	n := uint64(len(dst))
	if n == 0 {
		return true
	}
	if !ValidateUserRange(src, n) {
		return false
	}
	if UserRangeValidator == nil || !UserRangeValidator(src, n, false) {
		return false
	}
	if UserAccessBegin != nil {
		UserAccessBegin()
	}
	for i := uint64(0); i < n; i++ {
		dst[i] = *(*byte)(unsafe.Pointer(src + uintptr(i)))
	}
	if UserAccessEnd != nil {
		UserAccessEnd()
	}
	return true
}

// copyToUser validates every byte of [dst, dst+len(src)) for write access via
// both bounds checking and the active page-table validator before copying.
func copyToUser(dst uintptr, src []byte) bool {
	n := uint64(len(src))
	if n == 0 {
		return true
	}
	if !ValidateUserRange(dst, n) {
		return false
	}
	if UserRangeValidator == nil || !UserRangeValidator(dst, n, true) {
		return false
	}
	if UserAccessBegin != nil {
		UserAccessBegin()
	}
	for i := uint64(0); i < n; i++ {
		*(*byte)(unsafe.Pointer(dst + uintptr(i))) = src[i]
	}
	if UserAccessEnd != nil {
		UserAccessEnd()
	}
	return true
}

// copyUserCString copies a NUL-terminated string from user space, validating
// each byte's page before dereferencing so it never faults across an unmapped
// page boundary. Returns the copied length (excluding NUL) and ok.
func copyUserCString(dst []byte, src uintptr) (int, bool) {
	if len(dst) == 0 || src == 0 || UserRangeValidator == nil {
		return 0, false
	}
	limit := uint64(len(dst))
	if limit > MaxPathBytes {
		limit = MaxPathBytes
	}
	for i := uint64(0); i < limit; i++ {
		addr := src + uintptr(i)
		if !ValidateUserRange(addr, 1) || !UserRangeValidator(addr, 1, false) {
			return 0, false
		}
		if UserAccessBegin != nil {
			UserAccessBegin()
		}
		b := *(*byte)(unsafe.Pointer(addr))
		if UserAccessEnd != nil {
			UserAccessEnd()
		}
		if b == 0 {
			if i == 0 {
				return 0, false // empty path rejected
			}
			return int(i), true
		}
		dst[i] = b
	}
	return 0, false // unterminated or exceeded MaxPathBytes
}
