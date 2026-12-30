package fs

import "kiwi/kernel/sync"

const (
	MaxFiles    = 32
	MaxFileSize = 4096
)

var (
	lock  sync.SpinLock
	files [MaxFiles]File
)

// File is an in-memory fixed-capacity VFS entry.
type File struct {
	Path    [256]byte
	PathLen int
	Data    [MaxFileSize]byte
	Size    int
	Used    bool
}

func findSlot(path []byte) int {
	for i := 0; i < MaxFiles; i++ {
		if !files[i].Used {
			continue
		}
		if files[i].PathLen != len(path) {
			continue
		}
		match := true
		for j := 0; j < len(path); j++ {
			if files[i].Path[j] != path[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

// CreateFile creates or overwrites a file with bounded in-memory storage.
func CreateFile(path []byte, data []byte) bool {
	if len(path) == 0 || len(path) > 256 || len(data) > MaxFileSize {
		return false
	}
	lock.Acquire()

	slot := findSlot(path)
	if slot < 0 {
		for i := 0; i < MaxFiles; i++ {
			if !files[i].Used {
				slot = i
				break
			}
		}
	}
	if slot < 0 {
		lock.Release()
		return false
	}

	entry := &files[slot]
	entry.Used = true
	entry.PathLen = len(path)
	for i := 0; i < len(path); i++ {
		entry.Path[i] = path[i]
	}
	entry.Size = len(data)
	for i := 0; i < len(data); i++ {
		entry.Data[i] = data[i]
	}
	lock.Release()
	return true
}

// ReadFile copies up to count bytes into dst.
func ReadFile(path []byte, dst []byte) int {
	lock.Acquire()

	slot := findSlot(path)
	if slot < 0 {
		lock.Release()
		return -1
	}
	n := len(dst)
	if n > files[slot].Size {
		n = files[slot].Size
	}
	for i := 0; i < n; i++ {
		dst[i] = files[slot].Data[i]
	}
	lock.Release()
	return n
}

// Exists reports whether a file exists at the given path.
func Exists(path []byte) bool {
	lock.Acquire()
	found := findSlot(path) >= 0
	lock.Release()
	return found
}
