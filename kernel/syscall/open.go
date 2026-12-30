package syscall

import (
	"kiwi/kernel/fs"
	"kiwi/kernel/sync"
)

// Open opens a file in the in-memory VFS and returns a file descriptor.
// Validates the user-supplied NUL-terminated path byte-by-byte through
// copyUserCString before touching the VFS or descriptor table.
func Open(pathPtr uintptr, flags uint64) uint64 {
	_ = flags
	var path [MaxPathBytes]byte
	pathLen, ok := copyUserCString(path[:], pathPtr)
	if !ok {
		return ErrUnsupported
	}
	if !fs.Exists(path[:pathLen]) {
		return ErrUnsupported
	}

	fd := fdAlloc()
	if fd < 0 {
		return ErrUnsupported
	}
	fdMu.Acquire()
	fdTable[fd].PathLen = pathLen
	copy(fdTable[fd].Path[:pathLen], path[:pathLen])
	fdMu.Release()
	return uint64(fd)
}

// Simple global fd table (fd -> path). In a real kernel this would be per-process.
const maxFD = 32

type fdEntry struct {
	Path    [MaxPathBytes]byte
	PathLen int
}

var (
	fdMu    sync.SpinLock
	fdNext  = 3 // 0,1,2 are stdin/stdout/stderr (only 1 is wired to serial)
	fdTable [maxFD]fdEntry
)

func fdAlloc() int {
	fdMu.Acquire()
	total := maxFD - 3
	for offset := 0; offset < total; offset++ {
		fd := 3 + ((fdNext - 3 + offset) % total)
		if fdTable[fd].PathLen == 0 {
			fdNext = 3 + ((fd - 3 + 1) % total)
			fdMu.Release()
			return fd
		}
	}
	fdMu.Release()
	return -1
}

// Close releases a VFS descriptor.
func Close(fd uint64) uint64 {
	if fd < 3 || fd >= maxFD {
		return ErrUnsupported
	}
	fdMu.Acquire()
	if fdTable[int(fd)].PathLen == 0 {
		fdMu.Release()
		return ErrUnsupported
	}
	fdTable[int(fd)] = fdEntry{}
	fdMu.Release()
	return 0
}
