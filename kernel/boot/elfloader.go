package boot

import (
	"kiwi/kernel/klog"
	"kiwi/kernel/memory"
	"unsafe"
)

const (
	ELF64HeaderSize = 64
	ELF64PhdrSize   = 56
	ETExec          = 2
	EMX8664         = 62
	PTLoad          = 1
	PFExec          = 1
	PFWrite         = 2
	PFRead          = 4
	minUserAddr     = 0x40000000         // above 1 GiB supervisor identity map (pdpt[0])
	userAddrLimit   = 0x0000800000000000 // lower canonical half boundary (4-level paging)
	maxPhnum        = 64
	maxLoadPages    = 256 // bounded rollback tracking (1 MiB per executable)
)

// ELFInfo describes a validated static ELF64 x86_64 executable.
type ELFInfo struct {
	Entry    uint64
	PhOff    uint64
	PhEntSiz uint16
	PhNum    uint16
}

type segRange struct {
	startPage uint64
	endPage   uint64
}

func readU16(data []byte, offset uint64) (uint16, bool) {
	if offset > uint64(len(data)) || uint64(len(data))-offset < 2 {
		return 0, false
	}
	return uint16(data[offset]) | uint16(data[offset+1])<<8, true
}

func readU32(data []byte, offset uint64) (uint32, bool) {
	if offset > uint64(len(data)) || uint64(len(data))-offset < 4 {
		return 0, false
	}
	return uint32(data[offset]) | uint32(data[offset+1])<<8 |
		uint32(data[offset+2])<<16 | uint32(data[offset+3])<<24, true
}

func readU64(data []byte, offset uint64) (uint64, bool) {
	lo, ok := readU32(data, offset)
	if !ok {
		return 0, false
	}
	hi, ok := readU32(data, offset+4)
	if !ok {
		return 0, false
	}
	return uint64(lo) | uint64(hi)<<32, true
}

// ValidateELF checks an ELF64 little-endian x86_64 static executable header
// and all program headers without writing to guest memory.
func ValidateELF(data []byte) (ELFInfo, bool) {
	if len(data) < ELF64HeaderSize {
		return ELFInfo{}, false
	}
	if data[0] != 0x7f || data[1] != 'E' || data[2] != 'L' || data[3] != 'F' {
		return ELFInfo{}, false
	}
	if data[4] != 2 || data[5] != 1 || data[6] != 1 {
		return ELFInfo{}, false
	}
	eType, ok := readU16(data, 16)
	if !ok || eType != ETExec {
		return ELFInfo{}, false
	}
	machine, ok := readU16(data, 18)
	if !ok || machine != EMX8664 {
		return ELFInfo{}, false
	}
	entry, ok := readU64(data, 24)
	if !ok || entry < minUserAddr || entry >= userAddrLimit {
		return ELFInfo{}, false
	}
	phoff, ok := readU64(data, 32)
	if !ok || phoff < ELF64HeaderSize {
		return ELFInfo{}, false
	}
	phentsize, ok := readU16(data, 54)
	if !ok || phentsize != ELF64PhdrSize {
		return ELFInfo{}, false
	}
	phnum, ok := readU16(data, 56)
	if !ok || phnum == 0 || phnum > maxPhnum {
		return ELFInfo{}, false
	}

	// Overflow-safe check that the entire program-header table lies inside data.
	tableBytes := uint64(phnum) * uint64(phentsize)
	if phoff > uint64(len(data)) || uint64(len(data))-phoff < tableBytes {
		return ELFInfo{}, false
	}

	var seen [maxPhnum]segRange
	seenCount := 0
	entryCovered := false
	for i := uint16(0); i < phnum; i++ {
		offset := phoff + uint64(i)*uint64(phentsize)
		ptype, ok := readU32(data, offset)
		if !ok {
			return ELFInfo{}, false
		}
		if ptype != PTLoad {
			continue
		}

		flags, ok := readU32(data, offset+4)
		if !ok {
			return ELFInfo{}, false
		}
		// Enforce W^X: reject segments that are both writable and executable.
		if flags&PFWrite != 0 && flags&PFExec != 0 {
			return ELFInfo{}, false
		}
		fileOffset, ok := readU64(data, offset+8)
		if !ok {
			return ELFInfo{}, false
		}
		virtual, ok := readU64(data, offset+16)
		if !ok || virtual < minUserAddr || virtual >= userAddrLimit {
			return ELFInfo{}, false
		}
		filesz, ok := readU64(data, offset+32)
		if !ok {
			return ELFInfo{}, false
		}
		memsz, ok := readU64(data, offset+40)
		if !ok || memsz == 0 || memsz < filesz {
			return ELFInfo{}, false
		}
		if fileOffset > uint64(len(data)) || uint64(len(data))-fileOffset < filesz {
			return ELFInfo{}, false
		}
		if userAddrLimit-virtual < memsz {
			return ELFInfo{}, false
		}
		segEnd := virtual + memsz
		startPage := virtual &^ 0xfff
		if segEnd > ^uint64(0)-0xfff {
			return ELFInfo{}, false
		}
		endPage := (segEnd + 0xfff) &^ 0xfff
		for j := 0; j < seenCount; j++ {
			if startPage < seen[j].endPage && seen[j].startPage < endPage {
				return ELFInfo{}, false // overlapping loadable page ranges
			}
		}
		seen[seenCount] = segRange{startPage: startPage, endPage: endPage}
		seenCount++

		if flags&PFExec != 0 && entry >= virtual && entry < segEnd {
			entryCovered = true
		}
	}

	if seenCount == 0 || !entryCovered {
		return ELFInfo{}, false
	}

	return ELFInfo{
		Entry:    entry,
		PhOff:    phoff,
		PhEntSiz: phentsize,
		PhNum:    phnum,
	}, true
}

type mappedPage struct {
	virt uintptr
	phys uintptr
}

func rollbackPages(root uintptr, mapped []mappedPage) {
	for i := len(mapped) - 1; i >= 0; i-- {
		memory.UnmapPage(root, mapped[i].virt)
		memory.Free(mapped[i].phys)
	}
}

// LoadELF validates and loads an ELF64 x86_64 image into the current address
// space. Callers running untrusted binaries should use LoadELFInto with an
// isolated user PML4 created by memory.NewUserAddressSpace.
func LoadELF(data []byte) (uintptr, bool) {
	if _, ok := ValidateELF(data); !ok {
		return 0, false
	}
	return LoadELFInto(memory.CurrentAddressSpace(), data)
}

// LoadELFInto validates and loads an ELF64 x86_64 image into the specified
// address space root, rolling back all allocated frames on failure.
func LoadELFInto(root uintptr, data []byte) (uintptr, bool) {
	info, ok := ValidateELF(data)
	if !ok {
		return 0, false
	}

	var mapped [maxLoadPages]mappedPage
	mappedCount := 0

	for i := uint16(0); i < info.PhNum; i++ {
		offset := info.PhOff + uint64(i)*uint64(info.PhEntSiz)
		ptype, _ := readU32(data, offset)
		if ptype != PTLoad {
			continue
		}
		flags, _ := readU32(data, offset+4)
		fileOffset, _ := readU64(data, offset+8)
		virtual, _ := readU64(data, offset+16)
		filesz, _ := readU64(data, offset+32)
		memsz, _ := readU64(data, offset+40)

		writable := flags&PFWrite != 0
		noExecute := flags&PFExec == 0
		startPage := virtual &^ 0xfff
		segEnd := virtual + memsz
		endPage := (segEnd + 0xfff) &^ 0xfff
		pages := (endPage - startPage) / 0x1000
		if uint64(mappedCount)+pages > uint64(len(mapped)) {
			rollbackPages(root, mapped[:mappedCount])
			return 0, false
		}
		for page := uint64(0); page < pages; page++ {
			physical := memory.Alloc()
			if physical == 0 {
				rollbackPages(root, mapped[:mappedCount])
				return 0, false
			}
			address := uintptr(startPage + page*0x1000)
			// Map writable during load only if writable or via a separate NX
			// window; for read-only executable segments, write directly to the
			// identity-mapped physical frame instead of violating W^X.
			if !memory.MapPage(root, address, physical, writable, true, noExecute) {
				memory.Free(physical)
				rollbackPages(root, mapped[:mappedCount])
				return 0, false
			}
			mapped[mappedCount] = mappedPage{virt: address, phys: physical}
			mappedCount++
			dst := (*[4096]byte)(unsafe.Pointer(physical))
			for j := range dst {
				dst[j] = 0
			}
		}

		// Copy segment bytes through the identity-mapped physical frames so
		// read-only executable segments never require writable virtual pages.
		for j := uint64(0); j < filesz; j++ {
			segAddr := virtual + j
			pageIdx := (segAddr - startPage) / 0x1000
			pageOff := segAddr & 0xfff
			frame := mapped[mappedCount-int(pages)+int(pageIdx)].phys
			*(*byte)(unsafe.Pointer(frame + uintptr(pageOff))) = data[fileOffset+j]
		}
	}

	klog.Print("elfloader: loaded entry ")
	klog.Hex(info.Entry)
	klog.Print("\n")
	return uintptr(info.Entry), true
}
