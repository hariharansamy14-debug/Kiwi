// Command main is the Kiwi kernel's Go entry point (called by the Kiwi runtime).
package main

import (
	"runtime"
	"unsafe"

	"kiwi/drivers/pic"
	"kiwi/drivers/serial"
	arch "kiwi/kernel/arch/x86_64"
	"kiwi/kernel/boot"
	"kiwi/kernel/cpu"
	"kiwi/kernel/interrupts"
	"kiwi/kernel/klog"
	"kiwi/kernel/memory"
	"kiwi/kernel/process"
	"kiwi/kernel/scheduler"
	"kiwi/kernel/sync"
	"kiwi/kernel/syscall"
	"kiwi/kernel/task"
	"kiwi/kernel/timer"
)

const (
	multibootMagic = 0x2BADB002
	version        = "0.2.0"
	tickHz         = 100
)

// multibootInfo is the Multiboot v1 information struct fields used by Kiwi.
type multibootInfo struct {
	flags      uint32
	memLower   uint32 // KiB of conventional memory (valid if flags bit 0)
	memUpper   uint32 // KiB of memory above 1 MiB    (valid if flags bit 0)
	bootDev    uint32
	cmdline    uint32 // physical address of NUL-terminated string (valid if flags bit 2)
	modsCount  uint32
	modsAddr   uint32
	syms       [4]uint32
	mmapLength uint32 // byte length of memory map buffer (valid if flags bit 6)
	mmapAddr   uint32 // physical address of memory map (valid if flags bit 6)
}

// cmdlineHas reports whether the boot command line contains word as a
// whitespace-delimited token. Used to select kernel self-tests in QEMU.
//
// unsafe: walks a bootloader-provided C string byte by byte.
// Invariant: the string is NUL-terminated and identity-mapped. Guarantor: the
// Multiboot loader. If violated: we read until a NUL or fault; bounded by max.
func cmdlineHas(info *multibootInfo, word string) bool {
	if info.flags&(1<<2) == 0 || info.cmdline == 0 {
		return false
	}
	base := unsafe.Pointer(uintptr(info.cmdline))
	const max = 256
	start := 0
	for i := 0; i <= max; i++ {
		var c byte
		if i < max {
			c = *(*byte)(unsafe.Add(base, i))
		}
		if c == 0 || c == ' ' {
			if i-start == len(word) {
				match := true
				for j := 0; j < len(word); j++ {
					if *(*byte)(unsafe.Add(base, start+j)) != word[j] {
						match = false
						break
					}
				}
				if match {
					return true
				}
			}
			if c == 0 {
				return false
			}
			start = i + 1
		}
	}
	return false
}

func runFaultTest(info *multibootInfo) {
	switch {
	case cmdlineHas(info, "test=div0"):
		arch.TriggerDivideError()
	case cmdlineHas(info, "test=ud"):
		arch.TriggerInvalidOpcode()
	case cmdlineHas(info, "test=gp"):
		arch.TriggerGeneralProtection()
	case cmdlineHas(info, "test=pf"):
		arch.TriggerPageFault()
	case cmdlineHas(info, "test=df"):
		// #GP with its gate removed => #NP while delivering #GP => #DF.
		interrupts.TestBreakGate(13)
		arch.TriggerGeneralProtection()
	case cmdlineHas(info, "test=dfstack"):
		arch.TriggerDoubleFault() // bad-stack variant; see docs/TESTING.md
	case cmdlineHas(info, "test=bp"):
		arch.TriggerBreakpoint() // non-fatal: must return here
		klog.Println("test: returned from #BP handler")
	case cmdlineHas(info, "test=tss"):
		runTSSTest()
	case cmdlineHas(info, "test=vmm"):
		runVMMTest()
	case cmdlineHas(info, "test=syscall"):
		runSyscallGuardTest()
	case cmdlineHas(info, "test=sync"):
		runSyncTest()
	case cmdlineHas(info, "test=switch"):
		runSwitchTest()
	case cmdlineHas(info, "test=user"):
		runUserTest()
	case cmdlineHas(info, "test=sched"):
		runSchedTest()
	case cmdlineHas(info, "test=soak"):
		runSoakTest()
	}
}

var (
	schedStackA [8192]byte
	schedStackB [8192]byte
	schedTrace  [4]byte
	schedPos    int
)

func schedTaskA() {
	klog.Println("sched: A1")
	if schedPos < len(schedTrace) {
		schedTrace[schedPos] = 'A'
		schedPos++
	}
	scheduler.Yield()
	klog.Println("sched: A2")
	if schedPos < len(schedTrace) {
		schedTrace[schedPos] = 'a'
		schedPos++
	}
}

func schedTaskB() {
	klog.Println("sched: B1")
	if schedPos < len(schedTrace) {
		schedTrace[schedPos] = 'B'
		schedPos++
	}
	scheduler.Yield()
	klog.Println("sched: B2")
	if schedPos < len(schedTrace) {
		schedTrace[schedPos] = 'b'
		schedPos++
	}
}

func runSchedTest() {
	schedPos = 0
	for i := range schedTrace {
		schedTrace[i] = 0
	}
	g0 := runtime.G0Addr()
	spA := scheduler.InitTaskFrame(uintptr(unsafe.Pointer(&schedStackA[0])), uintptr(len(schedStackA)), g0)
	spB := scheduler.InitTaskFrame(uintptr(unsafe.Pointer(&schedStackB[0])), uintptr(len(schedStackB)), g0)
	if spA == 0 || spB == 0 {
		klog.Panic("sched test: InitTaskFrame failed")
	}
	tA := task.Task{ID: 101, Name: "taskA", Run: schedTaskA, SavedRSP: spA}
	tB := task.Task{ID: 102, Name: "taskB", Run: schedTaskB, SavedRSP: spB}
	if !task.AddTask(&tA) || !task.AddTask(&tB) {
		klog.Panic("sched test: AddTask failed")
	}
	scheduler.RunAll()
	if schedPos != 4 || schedTrace[0] != 'A' || schedTrace[1] != 'B' || schedTrace[2] != 'a' || schedTrace[3] != 'b' {
		klog.Panic("sched test: unexpected task interleave order")
	}
	if scheduler.SwitchCount() < 8 {
		klog.Panic("sched test: insufficient context switches")
	}
	// Verify terminated tasks cannot be moved back to runnable.
	if task.SetRunnable(101, true) || task.SetRunnable(102, true) {
		klog.Panic("sched test: done task unexpectedly resumed")
	}
	if !task.RemoveTask(101) || !task.RemoveTask(102) || task.Count() != 0 {
		klog.Panic("sched test: task cleanup failed")
	}
	klog.Print("sched: switches=")
	klog.Dec(scheduler.SwitchCount())
	klog.Println(" trace=ABab")
	klog.Println("KIWI: sched OK")
}

func runSoakTest() {
	const iterations = 25
	before := memory.AllocatorStats()
	t0 := timer.Ticks()
	for i := uint64(0); i < iterations; i++ {
		code, vec, faulted := runUserELF("soak-init", initELF[:])
		if faulted || code != 0 {
			klog.Print("soak: init failed iter=")
			klog.Dec(i)
			klog.Print(" code=")
			klog.Dec(code)
			klog.Print(" vec=")
			klog.Dec(vec)
			klog.Print("\n")
			klog.Panic("soak test: init exited abnormally")
		}
		_, vec, faulted = runUserELF("soak-fault", faultELF[:])
		if !faulted || vec != 14 {
			klog.Panic("soak test: fault process not contained with #PF")
		}
	}
	dt := timer.Ticks() - t0
	after := memory.AllocatorStats()
	if after.UsedFrames != before.UsedFrames {
		klog.Panic("soak test: physical frame leak across iterations")
	}
	if after.DoubleFrees != before.DoubleFrees || after.InvalidFrees != before.InvalidFrees {
		klog.Panic("soak test: allocator fault counter increased")
	}
	if process.Count() != 0 {
		klog.Panic("soak test: process table leak")
	}
	klog.Print("soak: processes=")
	klog.Dec(iterations * 2)
	klog.Print(" ticks=")
	klog.Dec(dt)
	klog.Println(" leaks=0")
	klog.Println("KIWI: soak OK")
}

var activeUserPID uint64

func userExitHook(status uint64) {
	interrupts.ResetDepth()
	arch.ReturnFromUser(status, 0, false)
}

func userPIDHook() uint64 { return activeUserPID }

func runUserELF(name string, elfBytes []byte) (uint64, uint64, bool) {
	bootRoot := memory.CurrentAddressSpace() & 0x000FFFFFFFFFF000
	beforeUsed := memory.AllocatorStats().UsedFrames

	userRoot, ok := memory.NewUserAddressSpace(bootRoot)
	if !ok {
		klog.Panic("user test: NewUserAddressSpace failed")
	}
	entry, ok := boot.LoadELFInto(userRoot, elfBytes)
	if !ok {
		memory.DestroyAddressSpace(userRoot, bootRoot)
		klog.Panic("user test: LoadELFInto failed")
	}

	// Allocate and map one 4 KiB user stack page (RW, U=1, NX).
	const userStackBase = uintptr(0x40010000)
	stackFrame := memory.Alloc()
	if stackFrame == 0 {
		memory.DestroyAddressSpace(userRoot, bootRoot)
		klog.Panic("user test: stack frame alloc failed")
	}
	stackZero := (*[4096]byte)(unsafe.Pointer(stackFrame))
	for i := range stackZero {
		stackZero[i] = 0
	}
	if !memory.MapPage(userRoot, userStackBase, stackFrame, true, true, memory.NXEnabled()) {
		memory.Free(stackFrame)
		memory.DestroyAddressSpace(userRoot, bootRoot)
		klog.Panic("user test: stack MapPage failed")
	}

	proc := process.New(name, entry)
	if proc == nil {
		memory.DestroyAddressSpace(userRoot, bootRoot)
		klog.Panic("user test: process.New failed")
	}
	proc.AddressSpace = userRoot
	proc.UserStack = userStackBase + 4096
	proc.State = process.ProcessRunning

	activeUserPID = proc.PID
	syscall.CurrentPID = userPIDHook
	syscall.OnExit = userExitHook

	// Switch into the isolated user PML4 and execute ring 3.
	if !memory.SwitchAddressSpace(userRoot) {
		klog.Panic("user test: SwitchAddressSpace(userRoot) failed")
	}
	exitCode, faultVec, faulted := arch.EnterUserCall(entry, proc.UserStack)
	if !memory.SwitchAddressSpace(bootRoot) {
		klog.Panic("user test: SwitchAddressSpace(bootRoot) failed")
	}

	syscall.OnExit = nil
	syscall.CurrentPID = nil
	activeUserPID = 0

	proc.State = process.ProcessExited
	if !memory.DestroyAddressSpace(userRoot, bootRoot) {
		klog.Panic("user test: DestroyAddressSpace failed")
	}
	if !process.Remove(proc.PID) {
		klog.Panic("user test: process.Remove failed")
	}

	afterUsed := memory.AllocatorStats().UsedFrames
	if afterUsed != beforeUsed {
		klog.Print("user test: LEAKED frames before=")
		klog.Dec(uint64(beforeUsed))
		klog.Print(" after=")
		klog.Dec(uint64(afterUsed))
		klog.Print("\n")
		klog.Panic("user test: physical frame leak detected")
	}
	return exitCode, faultVec, faulted
}

func runUserTest() {
	// 1. Run valid static ELF64 init program: verifies getpid, rejected SysAlloc,
	// rejected kernel pointer write, rejected socket, valid write, and exit(0).
	exitCode, faultVec, faulted := runUserELF("init", initELF[:])
	if faulted || exitCode != 0 {
		klog.Print("user test: init failed code=")
		klog.Dec(exitCode)
		klog.Print(" vec=")
		klog.Dec(faultVec)
		klog.Print("\n")
		klog.Panic("user test: init exited abnormally")
	}

	// 2. Run isolation fault program: deliberately reads kernel memory (0x200000).
	// Must fault with #PF (vec=14) and return cleanly to kernel with zero leaks.
	_, faultVec, faulted = runUserELF("fault", faultELF[:])
	if !faulted || faultVec != 14 {
		klog.Panic("user test: kernel memory access did not fault with #PF")
	}
	klog.Println("KIWI: user-isolation OK")
}

func runTSSTest() {
	rsp0, ist1 := cpu.TSSStacks()
	tBase, tSize := cpu.KernelTrapStackBounds()
	dBase, dSize := cpu.DoubleFaultStackBounds()
	if rsp0 == 0 || ist1 == 0 || rsp0&0xF != 0 || ist1&0xF != 0 {
		klog.Panic("tss test: invalid or unaligned stack top")
	}
	if rsp0 <= tBase || rsp0 > tBase+tSize {
		klog.Panic("tss test: RSP0 outside kernelTrapStack")
	}
	if ist1 <= dBase || ist1 > dBase+dSize {
		klog.Panic("tss test: IST1 outside doubleFaultStack")
	}
	if tBase < dBase+dSize && dBase < tBase+tSize {
		klog.Panic("tss test: kernelTrapStack overlaps doubleFaultStack")
	}
	klog.Println("KIWI: tss OK")
}

func runVMMTest() {
	memory.InitPaging()
	root := memory.CurrentAddressSpace()
	const testVirt = uintptr(0x80000000) // above 1 GiB identity map
	const sentinel = uint64(0x4b495749564d4d31)

	if memory.MapPage(0, testVirt, 0x400000, true, false, true) {
		klog.Panic("vmm test: accepted zero root")
	}
	if memory.MapPage(root, testVirt+1, 0x400000, true, false, true) {
		klog.Panic("vmm test: accepted unaligned virtual address")
	}
	if memory.MapPage(root, testVirt, 0x400001, true, false, true) {
		klog.Panic("vmm test: accepted unaligned physical address")
	}
	if memory.MapPage(root, testVirt, 0x400000, true, false, false) {
		klog.Panic("vmm test: accepted writable+executable mapping (W^X)")
	}
	if memory.UnmapPage(root, testVirt) {
		klog.Panic("vmm test: unmapped absent page")
	}

	frame1 := memory.Alloc()
	frame2 := memory.Alloc()
	if frame1 == 0 || frame2 == 0 {
		klog.Panic("vmm test: frame allocation failed")
	}
	if !memory.MapPage(root, testVirt, frame1, true, false, memory.NXEnabled()) {
		klog.Panic("vmm test: initial MapPage failed")
	}
	if !memory.HasMapping(root, testVirt) {
		klog.Panic("vmm test: HasMapping false after MapPage")
	}
	ptr := (*uint64)(unsafe.Pointer(testVirt))
	*ptr = sentinel
	if *ptr != sentinel {
		klog.Panic("vmm test: mapped readback mismatch")
	}

	// Remap to a second frame (exercises INVLPG on replacement).
	if !memory.MapPage(root, testVirt, frame2, true, false, memory.NXEnabled()) {
		klog.Panic("vmm test: remap failed")
	}
	*ptr = sentinel + 1
	if *ptr != sentinel+1 {
		klog.Panic("vmm test: remapped readback mismatch")
	}
	if !memory.UnmapPage(root, testVirt) {
		klog.Panic("vmm test: UnmapPage failed")
	}
	if memory.HasMapping(root, testVirt) {
		klog.Panic("vmm test: HasMapping true after UnmapPage")
	}
	if memory.UnmapPage(root, testVirt) {
		klog.Panic("vmm test: duplicate UnmapPage succeeded")
	}

	// Verify CheckUserRange enforces supervisor/user, write, and page-crossing rules.
	if memory.CheckUserRange(0x1000, 16, false) {
		klog.Panic("vmm test: CheckUserRange accepted kernel identity page")
	}
	if !memory.MapPage(root, testVirt, frame1, false, true, memory.NXEnabled()) {
		klog.Panic("vmm test: user RO MapPage failed")
	}
	if !memory.CheckUserRange(testVirt, 16, false) {
		klog.Panic("vmm test: CheckUserRange rejected valid user RO page")
	}
	if memory.CheckUserRange(testVirt, 16, true) {
		klog.Panic("vmm test: CheckUserRange accepted write on user RO page")
	}
	if memory.CheckUserRange(testVirt+0xff8, 16, false) {
		klog.Panic("vmm test: CheckUserRange accepted page-crossing unmapped range")
	}
	if !memory.UnmapPage(root, testVirt) {
		klog.Panic("vmm test: user RO UnmapPage failed")
	}
	memory.Free(frame1)
	memory.Free(frame2)
	klog.Println("KIWI: vmm OK")
}

func runSyncTest() {
	var lk sync.SpinLock
	// Case 1: interrupts enabled before AcquireIRQSave must stay enabled after restore.
	if !arch.InterruptsEnabled() {
		klog.Panic("sync test: expected IF=1 on entry")
	}
	flags := lk.AcquireIRQSave()
	if arch.InterruptsEnabled() {
		klog.Panic("sync test: IF remained enabled inside AcquireIRQSave")
	}
	lk.ReleaseIRQRestore(flags)
	if !arch.InterruptsEnabled() {
		klog.Panic("sync test: IF was not restored to 1")
	}

	// Case 2: interrupts disabled before AcquireIRQSave must stay disabled after restore.
	arch.Cli()
	flags2 := lk.AcquireIRQSave()
	if arch.InterruptsEnabled() {
		klog.Panic("sync test: IF unexpectedly enabled inside nested CLI")
	}
	lk.ReleaseIRQRestore(flags2)
	if arch.InterruptsEnabled() {
		klog.Panic("sync test: ReleaseIRQRestore blindly enabled IF")
	}
	arch.Sti()
	klog.Println("KIWI: sync OK")
}

func runSwitchTest() {
	if !arch.TestSwitchRoundTrip() {
		klog.Panic("switch test: callee-saved registers corrupted across SwitchContext")
	}
	klog.Println("KIWI: switch OK")
}

func runSyscallGuardTest() {
	if interrupts.GateTypeAttr(128) != 0xEE {
		klog.Panic("syscall test: vector 128 is not DPL3 interrupt gate")
	}
	for v := uint64(0); v < 128; v++ {
		if interrupts.GateTypeAttr(v) != 0x8E {
			klog.Panic("syscall test: non-syscall vector is not DPL0 gate")
		}
	}
	if syscall.Dispatch(syscall.SysAlloc, 0, 0, 0, 0, 0, 0) != ^uint64(0) {
		klog.Panic("syscall test: SysAlloc reachable")
	}
	if syscall.Dispatch(syscall.SysFree, 0x400000, 0, 0, 0, 0, 0) != ^uint64(0) {
		klog.Panic("syscall test: SysFree reachable")
	}
	if syscall.Dispatch(syscall.SysSocket, 2, 1, 6, 0, 0, 0) != syscall.ErrUnsupported {
		klog.Panic("syscall test: SysSocket did not return unsupported")
	}
	if syscall.Dispatch(syscall.SysConnect, 3, 0x1000, 16, 0, 0, 0) != syscall.ErrUnsupported {
		klog.Panic("syscall test: SysConnect returned fake success")
	}
	klog.Println("KIWI: syscall-guard OK")
}

func main() {
	serial.Init()

	klog.Println("Kiwi Kernel " + version + " (x86_64)")
	klog.Print("boot: multiboot magic=")
	klog.Hex(runtime.BootMagic())
	klog.Print("\n")

	if runtime.BootMagic() != multibootMagic {
		klog.Panic("not booted by a Multiboot loader")
	}

	// unsafe: interpret the bootloader-provided physical address as a struct.
	// Why: the info block is raw memory written by firmware/bootloader.
	// Invariant: Multiboot guarantees BootInfo points to a valid info struct,
	//   identity-mapped (boot.S maps the first 1 GiB 1:1) and not overwritten
	//   before we read it.
	// Guarantor: the Multiboot-compliant bootloader.
	// If violated: we read garbage memory sizes (or fault on an unmapped page).
	info := (*multibootInfo)(unsafe.Pointer(runtime.BootInfo()))
	if info.flags&1 != 0 {
		klog.Print("boot: memory lower=")
		klog.Dec(uint64(info.memLower))
		klog.Print(" KiB upper=")
		klog.Dec(uint64(info.memUpper))
		klog.Println(" KiB")
	}
	if info.flags&(1<<6) != 0 && info.mmapAddr != 0 && info.mmapLength > 0 {
		if _, ok := memory.InitFromMmap(uintptr(info.mmapAddr), info.mmapLength); !ok {
			klog.Println("memory: multiboot mmap invalid; falling back to memUpper")
			memory.Init(info.memUpper)
		}
	} else {
		klog.Println("memory: no multiboot mmap; using memUpper fallback")
		memory.Init(info.memUpper)
	}
	if info.flags&(1<<2) != 0 && info.cmdline != 0 {
		memory.ReserveRange(uintptr(info.cmdline), uintptr(info.cmdline)+256)
	}

	// ---- Phase 2: CPU, interrupts, timer ----
	features := cpu.Detect()
	cpu.Report(features)
	if !features.LM || !features.PAE || !features.MSR || !features.FXSR || !features.SSE2 {
		klog.Panic("cpu: missing mandatory x86_64 feature (lm/pae/msr/fxsr/sse2)")
	}
	if memory.EnableNX(features.NX) {
		klog.Println("memory: IA32_EFER.NXE enabled")
	} else {
		klog.Println("memory: NX unavailable")
	}

	cpu.InitGDT()
	klog.Println("cpu: GDT+TSS loaded (kernel CS=0x08, DS=0x10, TSS=0x18, RSP0=trap, IST1=#DF)")

	smepOn, smapOn := cpu.EnableProtections(features)
	klog.Print("cpu: smep=")
	if smepOn {
		klog.Print("enabled")
	} else {
		klog.Print("unsupported")
	}
	klog.Print(" smap=")
	if smapOn {
		klog.Println("enabled")
		interrupts.SetSMAPEnabled(true)
		syscall.UserAccessBegin = arch.Stac
		syscall.UserAccessEnd = arch.Clac
	} else {
		klog.Println("unsupported")
	}

	pic.Init()
	interrupts.SetKernelG0(runtime.G0Addr())
	interrupts.Init()
	klog.Println("interrupts: IDT loaded (vectors 0-31 exceptions, 32-47 PIC IRQs, 128 syscall)")

	timer.Init(tickHz)
	scheduler.Init()
	syscall.UserRangeValidator = memory.CheckUserRange
	syscall.Init()
	arch.Sti()
	klog.Println("timer: PIT periodic tick at 100 Hz, interrupts enabled")

	runFaultTest(info) // no-op unless a test= option is on the command line

	t0 := timer.Ticks()
	timer.Sleep(200)
	dt := timer.Ticks() - t0
	klog.Print("timer: slept 200 ms => ")
	klog.Dec(dt)
	klog.Println(" ticks")
	if dt < 20 || dt > 40 {
		klog.Panic("timer: sleep took an implausible number of ticks")
	}
	klog.Println("KIWI: timer OK")

	klog.Println("KIWI: boot OK")
	klog.Println("kernel idle")
	for {
		// Run a scheduler tick before idling.
		scheduler.Tick()
		arch.Idle()
	}
}
