package memory

import (
	"kiwi/kernel/klog"
)

const (
	frameSize          uintptr = 4096
	allocatorStart     uintptr = 0x400000
	maxPhysicalAddress uintptr = 0x40000000
	maxFrames                  = (maxPhysicalAddress - allocatorStart) / frameSize
	bitmapWords                = (maxFrames + 63) / 64
)

var (
	bitmap       [bitmapWords]uint64
	activeWords  int
	frameCount   uintptr
	usedFrames   uintptr
	doubleFrees  uint64
	invalidFrees uint64
	base         uintptr // start of usable memory (physical)
	limit        uintptr // end (exclusive)
)

// Stats reports physical frame allocator usage and fault counters.
type Stats struct {
	TotalFrames  uintptr
	UsedFrames   uintptr
	FreeFrames   uintptr
	DoubleFrees  uint64
	InvalidFrees uint64
}

// Init sets up a simple bitmap allocator using the upper memory size (in KiB)
// reported by the Multiboot information block. The first 4 MiB is reserved for
// the boot stub and kernel image; allocation is limited to the identity-mapped
// first GiB.
func Init(memUpper uint32) {
	numFrames := initAllocator(memUpper)
	klog.Print("memory: init bitmap for ")
	klog.Dec(uint64(numFrames))
	klog.Println(" frames")
}

func initAllocator(memUpper uint32) uintptr {
	for i := range bitmap {
		bitmap[i] = 0
	}
	usedFrames = 0
	doubleFrees = 0
	invalidFrees = 0
	base = allocatorStart
	limit = uintptr(0x100000) + uintptr(memUpper)*1024
	if limit > maxPhysicalAddress {
		limit = maxPhysicalAddress
	}
	if limit < base {
		limit = base
	}
	frameCount = (limit - base) / frameSize
	activeWords = int((frameCount + 63) / 64)
	if remainder := frameCount % 64; remainder != 0 {
		bitmap[activeWords-1] = ^uint64(0) << remainder
	}
	return frameCount
}

// Alloc returns the physical address of a free 4 KiB frame, or 0 if none.
func Alloc() uintptr {
	for i := 0; i < activeWords; i++ {
		word := bitmap[i]
		if word == ^uint64(0) {
			continue // all bits set -> all frames used in this word
		}
		for b := 0; b < 64; b++ {
			mask := uint64(1) << b
			if word&mask == 0 {
				bitmap[i] |= mask
				usedFrames++
				frameIdx := uintptr(i*64 + b)
				return base + frameIdx*frameSize
			}
		}
	}
	return 0 // out of frames
}

// Free releases a previously allocated frame back to the bitmap, recording
// invalid-free and double-free attempts for diagnostics.
func Free(addr uintptr) {
	_ = FreeChecked(addr)
}

// FreeChecked releases addr and returns true only if it was a valid,
// currently-allocated frame. Out-of-range, unaligned, and double frees are
// rejected and counted without corrupting allocator metadata.
func FreeChecked(addr uintptr) bool {
	if addr < base || addr >= limit || (addr-base)%frameSize != 0 {
		invalidFrees++
		return false
	}
	idx := (addr - base) / frameSize
	if idx >= frameCount {
		invalidFrees++
		return false
	}
	i := int(idx / 64)
	b := idx % 64
	mask := uint64(1) << b
	if bitmap[i]&mask == 0 {
		doubleFrees++
		return false
	}
	bitmap[i] &^= mask
	usedFrames--
	return true
}

// AllocatorStats returns a snapshot of current allocator accounting.
func AllocatorStats() Stats {
	free := uintptr(0)
	if frameCount >= usedFrames {
		free = frameCount - usedFrames
	}
	return Stats{
		TotalFrames:  frameCount,
		UsedFrames:   usedFrames,
		FreeFrames:   free,
		DoubleFrees:  doubleFrees,
		InvalidFrees: invalidFrees,
	}
}
