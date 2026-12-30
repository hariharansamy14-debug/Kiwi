package syscall

import (
	"kiwi/kernel/fs"
)

// Read reads up to min(count, MaxIOBytes) bytes from an open VFS file
// descriptor into a validated writable user buffer.
func Read(fd uint64, bufPtr uintptr, count uint64) uint64 {
	if fd < 3 || fd >= maxFD || count > MaxIOBytes {
		return ErrUnsupported
	}
	if count == 0 {
		return 0
	}
	if !ValidateUserRange(bufPtr, count) {
		return ErrUnsupported
	}

	var pathCopy [MaxPathBytes]byte
	fdMu.Acquire()
	entry := fdTable[int(fd)]
	pathLen := entry.PathLen
	if pathLen > 0 && pathLen <= len(pathCopy) {
		copy(pathCopy[:pathLen], entry.Path[:pathLen])
	}
	fdMu.Release()
	if pathLen <= 0 || pathLen > len(pathCopy) {
		return ErrUnsupported
	}

	var data [MaxIOBytes]byte
	n := fs.ReadFile(pathCopy[:pathLen], data[:count])
	if n < 0 {
		return ErrUnsupported
	}
	if !copyToUser(bufPtr, data[:n]) {
		return ErrUnsupported
	}
	return uint64(n)
}
