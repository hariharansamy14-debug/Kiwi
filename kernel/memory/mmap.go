package memory

import (
	"kiwi/kernel/klog"
	"unsafe"
)

const (
	// Multiboot v1 memory-map entry type representing usable RAM.
	multibootRAMAvailable uint32 = 1
	// Minimum payload size (after the 4-byte size prefix) of a Multiboot v1 mmap entry.
	multibootMinMmapEntrySize uint32 = 20
)

// MmapEntry is a parsed, sanitized Multiboot memory-map descriptor.
type MmapEntry struct {
	Base   uint64
	Length uint64
	Type   uint32
}

func readLE32(buf []byte, off uint64) (uint32, bool) {
	if off > uint64(len(buf)) || uint64(len(buf))-off < 4 {
		return 0, false
	}
	return uint32(buf[off]) | uint32(buf[off+1])<<8 |
		uint32(buf[off+2])<<16 | uint32(buf[off+3])<<24, true
}

func readLE64(buf []byte, off uint64) (uint64, bool) {
	lo, ok := readLE32(buf, off)
	if !ok {
		return 0, false
	}
	hi, ok := readLE32(buf, off+4)
	if !ok {
		return 0, false
	}
	return uint64(lo) | uint64(hi)<<32, true
}

// ParseMultibootMmap parses raw Multiboot v1 memory-map bytes into dst.
// Returns the number of valid entries parsed and whether the buffer was
// structurally well-formed. Truncated or overflowing entries fail safely.
func ParseMultibootMmap(raw []byte, dst []MmapEntry) (int, bool) {
	var pos uint64
	count := 0
	total := uint64(len(raw))
	for pos < total {
		entrySize, ok := readLE32(raw, pos)
		if !ok || entrySize < multibootMinMmapEntrySize {
			return count, false
		}
		if total-pos-4 < uint64(entrySize) {
			return count, false
		}
		baseAddr, ok := readLE64(raw, pos+4)
		if !ok {
			return count, false
		}
		length, ok := readLE64(raw, pos+12)
		if !ok {
			return count, false
		}
		etype, ok := readLE32(raw, pos+20)
		if !ok {
			return count, false
		}
		if length > 0 && count < len(dst) {
			dst[count] = MmapEntry{Base: baseAddr, Length: length, Type: etype}
			count++
		}
		pos += 4 + uint64(entrySize)
	}
	return count, true
}

// InitFromMmap initializes the physical frame bitmap strictly from usable
// (Type == 1) Multiboot v1 memory-map entries inside [allocatorStart, maxPhysicalAddress).
// All frames start marked USED; only full 4 KiB frames strictly contained
// within a usable entry are released.
func InitFromMmap(mmapAddr uintptr, mmapLength uint32) (uintptr, bool) {
	if mmapAddr == 0 || mmapLength == 0 {
		return 0, false
	}
	// Overflow-safe check that the mmap buffer lies inside the 1 GiB identity map.
	start := uint64(mmapAddr)
	if start >= uint64(maxPhysicalAddress) || uint64(maxPhysicalAddress)-start < uint64(mmapLength) {
		return 0, false
	}
	raw := unsafe.Slice((*byte)(unsafe.Pointer(mmapAddr)), int(mmapLength))
	var entries [64]MmapEntry
	n, ok := ParseMultibootMmap(raw, entries[:])
	if !ok || n == 0 {
		return 0, false
	}
	usable := initAllocatorFromEntries(entries[:n])
	// Reserve the mmap buffer itself if it overlaps the allocator window.
	ReserveRange(mmapAddr, mmapAddr+uintptr(mmapLength))
	st := AllocatorStats()
	klog.Print("memory: mmap parsed (")
	klog.Dec(uint64(n))
	klog.Print(" entries, ")
	klog.Dec(uint64(st.FreeFrames))
	klog.Println(" free frames)")
	return usable, true
}

func initAllocatorFromEntries(entries []MmapEntry) uintptr {
	// Mark everything used first so holes, reserved regions, and MMIO are never allocated.
	for i := range bitmap {
		bitmap[i] = ^uint64(0)
	}
	base = allocatorStart
	limit = maxPhysicalAddress
	frameCount = (limit - base) / frameSize
	activeWords = int((frameCount + 63) / 64)
	usedFrames = frameCount
	doubleFrees = 0
	invalidFrees = 0

	var freed uintptr
	for _, e := range entries {
		if e.Type != multibootRAMAvailable || e.Length == 0 {
			continue
		}
		if ^uint64(0)-e.Base < e.Length {
			continue // ignore overflowing entry
		}
		rStart := e.Base
		rEnd := e.Base + e.Length
		if rEnd <= uint64(allocatorStart) || rStart >= uint64(maxPhysicalAddress) {
			continue
		}
		if rStart < uint64(allocatorStart) {
			rStart = uint64(allocatorStart)
		}
		if rEnd > uint64(maxPhysicalAddress) {
			rEnd = uint64(maxPhysicalAddress)
		}
		// Align inward so partial frames touching reserved boundaries stay reserved.
		if rStart > ^uint64(0)-(uint64(frameSize)-1) {
			continue
		}
		alignedStart := (rStart + uint64(frameSize) - 1) &^ (uint64(frameSize) - 1)
		alignedEnd := rEnd &^ (uint64(frameSize) - 1)
		if alignedEnd <= alignedStart {
			continue
		}
		for addr := uintptr(alignedStart); addr < uintptr(alignedEnd); addr += frameSize {
			idx := (addr - base) / frameSize
			if idx >= frameCount {
				break
			}
			i := int(idx / 64)
			b := idx % 64
			mask := uint64(1) << b
			if bitmap[i]&mask != 0 {
				bitmap[i] &^= mask
				usedFrames--
				freed++
			}
		}
	}

	// Second pass: reserved/ACPI/NVS/badram entries always override usable ones
	// if firmware reports overlapping memory-map descriptors.
	for _, e := range entries {
		if e.Type == multibootRAMAvailable || e.Length == 0 {
			continue
		}
		if ^uint64(0)-e.Base < e.Length {
			continue
		}
		rStart := e.Base
		rEnd := e.Base + e.Length
		if rEnd <= uint64(allocatorStart) || rStart >= uint64(maxPhysicalAddress) {
			continue
		}
		if rStart < uint64(allocatorStart) {
			rStart = uint64(allocatorStart)
		}
		if rEnd > uint64(maxPhysicalAddress) {
			rEnd = uint64(maxPhysicalAddress)
		}
		before := usedFrames
		ReserveRange(uintptr(rStart), uintptr(rEnd))
		if usedFrames > before {
			delta := usedFrames - before
			if freed >= delta {
				freed -= delta
			} else {
				freed = 0
			}
		}
	}
	return freed
}

// ReserveRange marks every 4 KiB frame intersecting [start, end) as used.
// Used for reserving boot structures, cmdline, or firmware regions located
// above allocatorStart.
func ReserveRange(start, end uintptr) {
	if end <= start || end <= base || start >= limit {
		return
	}
	if start < base {
		start = base
	}
	if end > limit {
		end = limit
	}
	alignedStart := start &^ (frameSize - 1)
	alignedEnd := end
	if rem := alignedEnd & (frameSize - 1); rem != 0 {
		if ^uintptr(0)-alignedEnd < frameSize-rem {
			alignedEnd = limit
		} else {
			alignedEnd += frameSize - rem
		}
	}
	if alignedEnd > limit {
		alignedEnd = limit
	}
	for addr := alignedStart; addr < alignedEnd; addr += frameSize {
		idx := (addr - base) / frameSize
		if idx >= frameCount {
			break
		}
		i := int(idx / 64)
		b := idx % 64
		mask := uint64(1) << b
		if bitmap[i]&mask == 0 {
			bitmap[i] |= mask
			usedFrames++
		}
	}
}
