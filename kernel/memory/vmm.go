package memory

import (
	arch "kiwi/kernel/arch/x86_64"
	"kiwi/kernel/klog"
	"unsafe"
)

// Simple 4 KiB page size constant.
const pageSize = 4096

// pageTableEntry represents a 64‑bit PTE in x86_64 long mode.
// Bits: |63..12|11..9|8|7|6|5|4|3|2|1|0|
//
//	PFN   AVL  G  PS  PAT  D  A  W  U  P
//
// For now we only implement Present (P), Writable (W), User (U), and PFN.
type pageTableEntry uint64

// set flags for a page table entry.
func (e *pageTableEntry) set(present, writable, user bool, physAddr uintptr) {
	var flags uint64
	if present {
		flags |= 1 // P bit
	}
	if writable {
		flags |= 1 << 1 // W bit
	}
	if user {
		flags |= 1 << 2 // U bit
	}
	// Bits 12..51 contain the physical page number.
	// physAddr must be page-aligned.
	*e = pageTableEntry(((uint64(physAddr) >> 12) << 12) | flags)
}

// pageTable is a 4 KiB page aligned array of 512 entries.
// The kernel uses a single linear page table hierarchy (PML4->PDPT->PD->PT)
// for the identity‑mapped kernel region and a simple higher‑half user region.
type pageTable [512]pageTableEntry

// root holds the top‑level PML4 page table. It is allocated at init.
var (
	root      *pageTable
	nxEnabled bool
)

const (
	msrEFER    = uint32(0xC0000080)
	eferNXEBit = uint64(1 << 11)
)

// EnableNX enables IA32_EFER.NXE when the CPU reports NX support.
// Calling MapPage with noExecute=true requires NXE to be enabled first;
// otherwise bit 63 is reserved on x86_64 and triggers a #PF reserved-bit fault.
func EnableNX(supported bool) bool {
	if !supported {
		nxEnabled = false
		return false
	}
	efer := arch.ReadMSR(msrEFER)
	if efer&eferNXEBit == 0 {
		arch.WriteMSR(msrEFER, efer|eferNXEBit)
		efer = arch.ReadMSR(msrEFER)
	}
	nxEnabled = (efer & eferNXEBit) != 0
	return nxEnabled
}

// NXEnabled reports whether IA32_EFER.NXE is active.
func NXEnabled() bool { return nxEnabled }

// InitPaging initializes a kernel address-space root that shares the boot
// identity mappings while retaining a separate PML4 for address-space changes.
func InitPaging() {
	bootCR3 := arch.ReadCR3()
	rootPhys := uintptr(bootCR3 & 0x000FFFFFFFFFF000)
	root = tablePtr(rootPhys)
	klog.Println("memory: paging initialized")
}

const (
	pml4IndexShift = 39
	pdptIndexShift = 30
	pdIndexShift   = 21
	ptIndexShift   = 12
	tableIndexMask = 0x1ff
	ptePresent     = uint64(1)
	pteWritable    = uint64(1 << 1)
	pteUser        = uint64(1 << 2)
	pteLarge       = uint64(1 << 7)
	pteNoExecute   = uint64(1 << 63)
)

func tablePtr(addr uintptr) *pageTable {
	return (*pageTable)(unsafe.Pointer(addr))
}

func allocTable() (*pageTable, uintptr) {
	phys := Alloc()
	if phys == 0 {
		return nil, 0
	}
	table := tablePtr(phys)
	for i := range table {
		table[i] = 0
	}
	return table, phys
}

func nextTable(parent *pageTable, index uint64, writable bool, user bool) (*pageTable, bool) {
	entry := &parent[index]
	entryValue := uint64(*entry)
	if entryValue&ptePresent != 0 {
		if entryValue&pteLarge != 0 {
			return nil, false
		}
		var widen uint64
		if writable && entryValue&pteWritable == 0 {
			widen |= pteWritable
		}
		if user && entryValue&pteUser == 0 {
			widen |= pteUser
		}
		if widen != 0 {
			*entry = pageTableEntry(entryValue | widen)
		}
		phys := uintptr(entryValue & 0x000FFFFFFFFFF000)
		return tablePtr(phys), true
	}
	table, phys := allocTable()
	if table == nil {
		return nil, false
	}
	flags := ptePresent
	if writable {
		flags |= pteWritable
	}
	if user {
		flags |= pteUser
	}
	*entry = pageTableEntry(uint64(phys) | flags)
	return table, true
}

// MapPage maps one 4 KiB virtual page to one physical frame.
// Enforces page alignment, requires IA32_EFER.NXE before setting the NX bit,
// and rejects simultaneous writable+executable mappings (W^X).
func MapPage(rootPhys, virtual, physical uintptr, writable, user, noExecute bool) bool {
	if rootPhys == 0 || virtual&(pageSize-1) != 0 || physical&(pageSize-1) != 0 {
		return false
	}
	if writable && !noExecute {
		return false // W^X policy: reject writable + executable mappings
	}
	if noExecute && !nxEnabled {
		return false // avoid reserved-bit #PF when IA32_EFER.NXE is disabled
	}
	rootTable := tablePtr(rootPhys)

	pml4Index := uint64(virtual>>pml4IndexShift) & tableIndexMask
	pdptIndex := uint64(virtual>>pdptIndexShift) & tableIndexMask
	pdIndex := uint64(virtual>>pdIndexShift) & tableIndexMask
	ptIndex := uint64(virtual>>ptIndexShift) & tableIndexMask

	pdpt, ok := nextTable(rootTable, pml4Index, writable, user)
	if !ok {
		return false
	}
	pd, ok := nextTable(pdpt, pdptIndex, writable, user)
	if !ok {
		return false
	}
	pt, ok := nextTable(pd, pdIndex, writable, user)
	if !ok {
		return false
	}

	flags := ptePresent
	if writable {
		flags |= pteWritable
	}
	if user {
		flags |= pteUser
	}
	if noExecute {
		flags |= pteNoExecute
	}
	wasPresent := uint64(pt[ptIndex])&ptePresent != 0
	pt[ptIndex] = pageTableEntry(uint64(physical) | flags)
	if wasPresent {
		invlpg(virtual)
	}
	return true
}

// HasMapping reports whether virtual has a present 4 KiB leaf mapping in rootPhys.
func HasMapping(rootPhys, virtual uintptr) bool {
	if rootPhys == 0 || virtual&(pageSize-1) != 0 {
		return false
	}
	rootTable := tablePtr(rootPhys)
	pml4Index := uint64(virtual>>pml4IndexShift) & tableIndexMask
	pdptIndex := uint64(virtual>>pdptIndexShift) & tableIndexMask
	pdIndex := uint64(virtual>>pdIndexShift) & tableIndexMask
	ptIndex := uint64(virtual>>ptIndexShift) & tableIndexMask
	pdptEntry := rootTable[pml4Index]
	if uint64(pdptEntry)&ptePresent == 0 || uint64(pdptEntry)&pteLarge != 0 {
		return false
	}
	pdpt := tablePtr(uintptr(uint64(pdptEntry) & 0x000FFFFFFFFFF000))
	pdEntry := pdpt[pdptIndex]
	if uint64(pdEntry)&ptePresent == 0 || uint64(pdEntry)&pteLarge != 0 {
		return false
	}
	pd := tablePtr(uintptr(uint64(pdEntry) & 0x000FFFFFFFFFF000))
	ptEntry := pd[pdIndex]
	if uint64(ptEntry)&ptePresent == 0 || uint64(ptEntry)&pteLarge != 0 {
		return false
	}
	pt := tablePtr(uintptr(uint64(ptEntry) & 0x000FFFFFFFFFF000))
	return uint64(pt[ptIndex])&ptePresent != 0
}

// UnmapPage removes a virtual mapping, invalidates the local CPU TLB entry
// (single-CPU only; SMP will require shootdowns), and leaves intermediate
// tables intact for reuse.
func UnmapPage(rootPhys, virtual uintptr) bool {
	if rootPhys == 0 || virtual&(pageSize-1) != 0 {
		return false
	}
	rootTable := tablePtr(rootPhys)
	pml4Index := uint64(virtual>>pml4IndexShift) & tableIndexMask
	pdptIndex := uint64(virtual>>pdptIndexShift) & tableIndexMask
	pdIndex := uint64(virtual>>pdIndexShift) & tableIndexMask
	ptIndex := uint64(virtual>>ptIndexShift) & tableIndexMask
	pdptEntry := rootTable[pml4Index]
	if uint64(pdptEntry)&ptePresent == 0 || uint64(pdptEntry)&pteLarge != 0 {
		return false
	}
	pdpt := tablePtr(uintptr(uint64(pdptEntry) & 0x000FFFFFFFFFF000))
	pdEntry := pdpt[pdptIndex]
	if uint64(pdEntry)&ptePresent == 0 || uint64(pdEntry)&pteLarge != 0 {
		return false
	}
	pd := tablePtr(uintptr(uint64(pdEntry) & 0x000FFFFFFFFFF000))
	ptEntry := pd[pdIndex]
	if uint64(ptEntry)&ptePresent == 0 || uint64(ptEntry)&pteLarge != 0 {
		return false
	}
	pt := tablePtr(uintptr(uint64(ptEntry) & 0x000FFFFFFFFFF000))
	if uint64(pt[ptIndex])&ptePresent == 0 {
		return false
	}
	pt[ptIndex] = 0
	invlpg(virtual)
	return true
}

// MapIdentityRange creates 4 KiB mappings for [start,end). It uses the current
// allocator and requires the caller to supply a page-aligned address range.
func MapIdentityRange(rootPhys, start, end uintptr, writable, noExecute bool) bool {
	if start&0xfff != 0 || end&0xfff != 0 || end < start {
		return false
	}
	for address := start; address < end; address += pageSize {
		if !MapPage(rootPhys, address, address, writable, false, noExecute) {
			return false
		}
	}
	return true
}

// NewAddressSpace creates an empty PML4 and copies the boot root entries.
func NewAddressSpace() (uintptr, bool) {
	pml4, phys := allocTable()
	if pml4 == nil {
		return 0, false
	}
	bootRootPhys := uintptr(arch.ReadCR3() & 0x000FFFFFFFFFF000)
	bootRoot := tablePtr(bootRootPhys)
	for i := range pml4 {
		pml4[i] = bootRoot[i]
	}
	return phys, true
}

// NewUserAddressSpace creates an isolated PML4 for a user process.
//
// Kernel identity mappings live in pml4[0] -> pdpt[0] (0x00000000..0x3FFFFFFF),
// which stays strictly supervisor-only (U=0). This function clones the PDPT
// behind pml4[0] so user mappings at >= 0x40000000 (pdpt[1..] and pml4[1..255])
// never mutate the shared boot page tables or leak into other processes.
func NewUserAddressSpace(bootRootPhys uintptr) (uintptr, bool) {
	if bootRootPhys == 0 || bootRootPhys&(pageSize-1) != 0 {
		return 0, false
	}
	userPML4, userPhys := allocTable()
	if userPML4 == nil {
		return 0, false
	}
	bootPML4 := tablePtr(bootRootPhys)
	bootPDPTEntry := uint64(bootPML4[0])
	if bootPDPTEntry&ptePresent == 0 || bootPDPTEntry&pteLarge != 0 {
		Free(userPhys)
		return 0, false
	}
	bootPDPT := tablePtr(uintptr(bootPDPTEntry & 0x000FFFFFFFFFF000))

	userPDPT, userPDPTPhys := allocTable()
	if userPDPT == nil {
		Free(userPhys)
		return 0, false
	}
	// Share ONLY pdpt[0] (the supervisor-only 1 GiB kernel identity map, U=0).
	userPDPT[0] = bootPDPT[0]
	// pml4[0] itself gets P|W|U so CPU walks can reach user entries in pdpt[1..].
	// Kernel protection is enforced by pdpt[0] having U=0.
	userPML4[0] = pageTableEntry(uint64(userPDPTPhys) | ptePresent | pteWritable | pteUser)
	return userPhys, true
}

// DestroyAddressSpace frees all private page-table frames and mapped user leaf
// frames belonging to a user address space created by NewUserAddressSpace.
// It never frees the shared supervisor kernel PD at pml4[0]->pdpt[0], and
// refuses to destroy bootRootPhys or the currently loaded CR3.
func DestroyAddressSpace(userRootPhys, bootRootPhys uintptr) bool {
	if userRootPhys == 0 || userRootPhys&(pageSize-1) != 0 || userRootPhys == bootRootPhys {
		return false
	}
	currentCR3 := uintptr(arch.ReadCR3() & 0x000FFFFFFFFFF000)
	if userRootPhys == currentCR3 {
		return false
	}
	userPML4 := tablePtr(userRootPhys)

	// Walk pml4[0]: free pdpt[1..511] (skipping shared kernel pdpt[0]), then free pdpt.
	if e := uint64(userPML4[0]); e&ptePresent != 0 && e&pteLarge == 0 {
		pdptPhys := uintptr(e & 0x000FFFFFFFFFF000)
		pdpt := tablePtr(pdptPhys)
		for i := 1; i < 512; i++ {
			freePDPTEntry(uint64(pdpt[i]))
			pdpt[i] = 0
		}
		userPML4[0] = 0
		Free(pdptPhys)
	}

	// Walk pml4[1..255] (remaining canonical lower-half user entries).
	for i := 1; i < 256; i++ {
		if e := uint64(userPML4[i]); e&ptePresent != 0 && e&pteLarge == 0 {
			pdptPhys := uintptr(e & 0x000FFFFFFFFFF000)
			pdpt := tablePtr(pdptPhys)
			for j := 0; j < 512; j++ {
				freePDPTEntry(uint64(pdpt[j]))
				pdpt[j] = 0
			}
			userPML4[i] = 0
			Free(pdptPhys)
		}
	}

	Free(userRootPhys)
	return true
}

func freePDPTEntry(entry uint64) {
	if entry&ptePresent == 0 || entry&pteLarge != 0 {
		return
	}
	pdPhys := uintptr(entry & 0x000FFFFFFFFFF000)
	pd := tablePtr(pdPhys)
	for i := 0; i < 512; i++ {
		pdEntry := uint64(pd[i])
		if pdEntry&ptePresent == 0 || pdEntry&pteLarge != 0 {
			continue
		}
		ptPhys := uintptr(pdEntry & 0x000FFFFFFFFFF000)
		pt := tablePtr(ptPhys)
		for j := 0; j < 512; j++ {
			leaf := uint64(pt[j])
			if leaf&ptePresent != 0 {
				Free(uintptr(leaf & 0x000FFFFFFFFFF000))
				pt[j] = 0
			}
		}
		pd[i] = 0
		Free(ptPhys)
	}
	Free(pdPhys)
}

// loadCR3 writes CR3 and is implemented in paging_amd64.s.
func loadCR3(physAddr uintptr)

// invlpg invalidates a single TLB entry on the local CPU (paging_amd64.s).
func invlpg(virtAddr uintptr)

// SwitchAddressSpace loads CR3 with a page-table physical address.
func SwitchAddressSpace(rootPhys uintptr) bool {
	if rootPhys == 0 || rootPhys&0xfff != 0 {
		return false
	}
	loadCR3(rootPhys)
	return true
}

// CheckUserRange verifies that every 4 KiB page covering [addr, addr+length)
// is mapped with Present and User flags (plus Writable when writable is true)
// at every level of the active 4-level page-table hierarchy.
func CheckUserRange(addr uintptr, length uint64, writable bool) bool {
	if length == 0 {
		return true
	}
	rootPhys := uintptr(arch.ReadCR3() & 0x000FFFFFFFFFF000)
	return checkUserRangeInRoot(rootPhys, addr, length, writable)
}

func checkUserRangeInRoot(rootPhys, addr uintptr, length uint64, writable bool) bool {
	if rootPhys == 0 || addr == 0 {
		return false
	}
	start := uint64(addr)
	if ^uint64(0)-start < length {
		return false
	}
	end := start + length
	page := start &^ (pageSize - 1)
	lastPage := (end - 1) &^ (pageSize - 1)
	required := ptePresent | pteUser
	if writable {
		required |= pteWritable
	}
	rootTable := tablePtr(rootPhys)
	for {
		pml4Entry := uint64(rootTable[(page>>pml4IndexShift)&tableIndexMask])
		if pml4Entry&required != required || pml4Entry&pteLarge != 0 {
			return false
		}
		pdpt := tablePtr(uintptr(pml4Entry & 0x000FFFFFFFFFF000))
		pdptEntry := uint64(pdpt[(page>>pdptIndexShift)&tableIndexMask])
		if pdptEntry&required != required || pdptEntry&pteLarge != 0 {
			return false
		}
		pd := tablePtr(uintptr(pdptEntry & 0x000FFFFFFFFFF000))
		pdEntry := uint64(pd[(page>>pdIndexShift)&tableIndexMask])
		if pdEntry&required != required || pdEntry&pteLarge != 0 {
			return false
		}
		pt := tablePtr(uintptr(pdEntry & 0x000FFFFFFFFFF000))
		ptEntry := uint64(pt[(page>>ptIndexShift)&tableIndexMask])
		if ptEntry&required != required {
			return false
		}
		if page == lastPage {
			return true
		}
		page += pageSize
	}
}

// CurrentAddressSpace exposes CR3 for diagnostics and process bookkeeping.
func CurrentAddressSpace() uintptr { return uintptr(arch.ReadCR3()) }
