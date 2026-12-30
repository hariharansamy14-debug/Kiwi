package syscall

import (
	"kiwi/drivers/serial"
)

// Write implements a bounded, user-pointer-validated write syscall.
// Currently only fd == 1 (serial console) is supported.
func Write(fd uint64, buf uintptr, count uint64) uint64 {
	if fd != 1 {
		return ErrUnsupported
	}
	if count == 0 {
		return 0
	}
	if count > MaxIOBytes {
		return ErrUnsupported
	}
	var kbuf [MaxIOBytes]byte
	if !copyFromUser(kbuf[:count], buf) {
		return ErrUnsupported
	}
	for i := uint64(0); i < count; i++ {
		serial.WriteByte(kbuf[i])
	}
	return count
}
