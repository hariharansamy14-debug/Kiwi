// Command main is the Kiwi kernel's Go entry point (called by the Kiwi runtime).
package main

import (
	"runtime"
	"unsafe"

	"kiwi/drivers/serial"
	arch "kiwi/kernel/arch/x86_64"
	"kiwi/kernel/klog"
)

const (
	multibootMagic = 0x2BADB002
	version        = "0.1.0"
)

// multibootInfo is the leading part of the Multiboot v1 information struct.
type multibootInfo struct {
	flags    uint32
	memLower uint32 // KiB of conventional memory (valid if flags bit 0)
	memUpper uint32 // KiB of memory above 1 MiB    (valid if flags bit 0)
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

	klog.Println("KIWI: boot OK")
	klog.Println("kernel idle: halting")

	// The kernel never returns from main. Until the scheduler exists (Phase 4)
	// the boot CPU simply stops here.
	arch.Halt()
}
