package memory

import (
	"encoding/binary"
	"testing"
)

func encodeMmapEntry(size uint32, base, length uint64, typ uint32) []byte {
	buf := make([]byte, 4+size)
	binary.LittleEndian.PutUint32(buf[0:4], size)
	binary.LittleEndian.PutUint64(buf[4:12], base)
	binary.LittleEndian.PutUint64(buf[12:20], length)
	binary.LittleEndian.PutUint32(buf[20:24], typ)
	return buf
}

func TestParseMultibootMmapValidAndHoles(t *testing.T) {
	var raw []byte
	raw = append(raw, encodeMmapEntry(20, 0x0, 0x9fc00, 1)...)
	raw = append(raw, encodeMmapEntry(20, 0x100000, 0x600000, 1)...)  // 1 MiB..7 MiB usable
	raw = append(raw, encodeMmapEntry(20, 0x500000, 0x10000, 2)...)   // reserved hole inside (should not be freed)
	raw = append(raw, encodeMmapEntry(24, 0x700000, 0x100000, 1)...)  // 24-byte extended entry, 7 MiB..8 MiB

	var entries [16]MmapEntry
	n, ok := ParseMultibootMmap(raw, entries[:])
	if !ok || n != 4 {
		t.Fatalf("ParseMultibootMmap: n=%d ok=%v, want 4 true", n, ok)
	}

	// Overlapping usable + reserved entry: reserved MUST win.
	overlap := []MmapEntry{
		{Base: 0x0, Length: 0x9fc00, Type: 1},
		{Base: 0x400000, Length: 0x100000, Type: 1}, // 256 frames
		{Base: 0x420000, Length: 0x10000, Type: 2},  // 16 reserved frames inside
	}
	if got := initAllocatorFromEntries(overlap); got != 240 {
		t.Fatalf("overlapping reserved pass freed=%d frames, want 240", got)
	}

	// Only pass non-overlapping usable entries + reserved entry to test reservation.
	nonOverlap := []MmapEntry{
		{Base: 0x0, Length: 0x9fc00, Type: 1},
		{Base: 0x400000, Length: 0x100000, Type: 1}, // 4..5 MiB (256 frames)
		{Base: 0x500000, Length: 0x10000, Type: 2},  // 5 MiB..5 MiB+64 KiB reserved
		{Base: 0x510000, Length: 0x10000, Type: 1},  // 16 frames
		{Base: 0x80000000, Length: 0x100000, Type: 1}, // above 1 GiB cap
	}
	freed := initAllocatorFromEntries(nonOverlap)
	if freed != 256+16 {
		t.Fatalf("freed=%d frames, want %d", freed, 256+16)
	}
	// Verify partial unaligned start/end cannot leak a reserved edge frame.
	ReserveRange(0x400000, 0x400001) // reserves full first frame 0x400000
	if got := Alloc(); got != 0x401000 {
		t.Fatalf("Alloc returned %#x, want 0x401000 (0x400000 must stay reserved)", got)
	}
}

func TestParseMultibootMmapRejectsMalformed(t *testing.T) {
	// Entry size smaller than minimum 20 bytes.
	badSize := make([]byte, 24)
	binary.LittleEndian.PutUint32(badSize[0:4], 16)
	var dst [8]MmapEntry
	if _, ok := ParseMultibootMmap(badSize, dst[:]); ok {
		t.Fatal("accepted mmap entry with size < 20")
	}

	// Truncated entry where declared size exceeds remaining buffer.
	trunc := encodeMmapEntry(20, 0x100000, 0x200000, 1)
	if _, ok := ParseMultibootMmap(trunc[:len(trunc)-4], dst[:]); ok {
		t.Fatal("accepted truncated mmap entry")
	}

	// Overflowing base + length ignored safely.
	ovf := []MmapEntry{{Base: ^uint64(0) - 0x1000, Length: 0x4000, Type: 1}}
	if freed := initAllocatorFromEntries(ovf); freed != 0 {
		t.Fatalf("overflowing entry freed %d frames, want 0", freed)
	}
}
