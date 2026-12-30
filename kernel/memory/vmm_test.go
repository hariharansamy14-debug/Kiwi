package memory

import "testing"

func TestPageTableIndexCalculation(t *testing.T) {
	virtual := uintptr(0x0000000080045678)
	if got := uint64(virtual>>pml4IndexShift) & tableIndexMask; got != 0 {
		t.Fatalf("PML4 index=%d, want 0", got)
	}
	if got := uint64(virtual>>pdptIndexShift) & tableIndexMask; got != 2 {
		t.Fatalf("PDPT index=%d, want 2", got)
	}
	if got := uint64(virtual>>pdIndexShift) & tableIndexMask; got != 0 {
		t.Fatalf("PD index=%d, want 0", got)
	}
	if got := uint64(virtual>>ptIndexShift) & tableIndexMask; got != 69 {
		t.Fatalf("PT index=%d, want 69", got)
	}
}

func TestPageTableEntryFlags(t *testing.T) {
	var entry pageTableEntry
	entry.set(true, true, true, 0x500000)
	value := uint64(entry)
	if value&(ptePresent|pteWritable|pteUser) != ptePresent|pteWritable|pteUser {
		t.Fatalf("PTE flags missing: %#x", value)
	}
	if value&0x000FFFFFFFFFF000 != 0x500000 {
		t.Fatalf("PTE physical address=%#x, want 0x500000", value&0x000FFFFFFFFFF000)
	}
}

func TestMapAndUnmapRejectInvalidArgs(t *testing.T) {
	if MapPage(0, 0x400000, 0x500000, true, false, true) {
		t.Fatal("MapPage accepted zero rootPhys")
	}
	if MapPage(0x1000, 0x400001, 0x500000, true, false, true) {
		t.Fatal("MapPage accepted unaligned virtual address")
	}
	if MapPage(0x1000, 0x400000, 0x500001, true, false, true) {
		t.Fatal("MapPage accepted unaligned physical address")
	}
	if MapPage(0x1000, 0x400000, 0x500000, true, false, false) {
		t.Fatal("MapPage accepted writable+executable mapping (W^X violation)")
	}
	nxEnabled = false
	if MapPage(0x1000, 0x400000, 0x500000, false, false, true) {
		t.Fatal("MapPage accepted noExecute=true while NXE is disabled")
	}
	if UnmapPage(0, 0x400000) {
		t.Fatal("UnmapPage accepted zero rootPhys")
	}
	if UnmapPage(0x1000, 0x400001) {
		t.Fatal("UnmapPage accepted unaligned virtual address")
	}
	if HasMapping(0, 0x400000) || HasMapping(0x1000, 0x400001) {
		t.Fatal("HasMapping accepted invalid args")
	}
}
