package syscall

// ErrUnsupported is returned by syscall handlers whose underlying subsystem is
// not yet implemented.
const ErrUnsupported = ^uint64(0)

// Socket returns ErrUnsupported until a verified VirtIO/MMIO or PCI transport
// driver is initialized. It does not allocate fake descriptors.
func Socket(domain uint64, typ uint64, proto uint64) uint64 {
	return ErrUnsupported
}

// Connect returns ErrUnsupported until a verified live network stack exists.
// It must never report fake connection success.
func Connect(sockfd uint64, addrPtr uintptr, addrLen uint64) uint64 {
	return ErrUnsupported
}
