// Command main is the Kiwi kernel's Go entry point (called by the Kiwi runtime).
package main

import (
	"runtime"
	"unsafe"

	"kiwi/drivers/pic"
	"kiwi/drivers/serial"
	arch "kiwi/kernel/arch/x86_64"
	"kiwi/kernel/cpu"
	"kiwi/kernel/interrupts"
	"kiwi/kernel/klog"
	"kiwi/kernel/timer"
)

const (
	multibootMagic = 0x2BADB002
	version        = "0.2.0"
	tickHz         = 100
)

// multibootInfo is the leading part of the Multiboot v1 information struct.
type multibootInfo struct {
	flags    uint32
	memLower uint32 // KiB of conventional memory (valid if flags bit 0)
	memUpper uint32 // KiB of memory above 1 MiB    (valid if flags bit 0)
	bootDev  uint32
	cmdline  uint32 // physical address of NUL-terminated string (valid if flags bit 2)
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
	}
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

	// ---- Phase 2: CPU, interrupts, timer ----
	cpu.Report(cpu.Detect())

	cpu.InitGDT()
	klog.Println("cpu: GDT+TSS loaded (kernel CS=0x08, DS=0x10, TSS=0x18, IST1=#DF)")

	pic.Init()
	interrupts.Init()
	klog.Println("interrupts: IDT loaded (vectors 0-31 exceptions, 32-47 PIC IRQs)")

	timer.Init(tickHz)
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
		arch.Idle()
	}
}
