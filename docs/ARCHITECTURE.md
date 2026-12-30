# Architecture

    QEMU -kernel  ->  boot.S  ->  rt0.s  ->  runtime.kiwiStart  ->  main.main
     (Multiboot)     32->64bit    Go ABI      Kiwi runtime          kernel
                     stub         setup                             |
                                                       klog -> serial driver -> arch.Outb/Inb

## Repository Layout

| Path | Role | In `build/kiwi.bin` |
|------|------|---------------------|
| `kernel/boot/boot.S`, `goimage.S`, `linker.ld` | Multiboot v1 stub, 32->64 transition, BSS zeroing, linker layout | Yes |
| `kernel/boot/elfloader.go` | Freestanding ELF64 `ValidateELF` and rollback-capable `LoadELF` | Not yet imported by `main` |
| `runtime/kernel/` | Kiwi runtime (`-p runtime`), `G0Addr()`, `panicBounds`, `epclntab` | Yes |
| `kernel/arch/x86_64/` | Port I/O, CPU/MSR primitives, `SwitchContext` (callee-saved regs), fault test hooks | Yes |
| `drivers/serial/`, `pic/`, `pit/` | 16550 UART (COM1), 8259A PIC, 8254 PIT | Yes |
| `drivers/virtio/` | VirtIO MMIO constants and state shell (no live transport) | Compiled, unused |
| `kernel/klog/` | Allocation-free serial logging and `Panic` | Yes |
| `kernel/cpu/` | GDT (DPL0+DPL3), TSS (`RSP0=kernelTrapStack`, `IST1=doubleFaultStack`), CPUID | Yes |
| `kernel/interrupts/` | IDT (vectors 0-128), generated ISR stubs, `TrapFrame`, hardened `isrCommon` | Yes |
| `kernel/timer/` | 100 Hz tick counter and halt-based `Sleep` | Yes |
| `kernel/memory/` | Bitmap frame allocator + 4-level VMM (`EnableNX`, W^X, `INVLPG`, `HasMapping`) | Yes |
| `kernel/sync/` | `SpinLock` with `AcquireIRQSave`/`ReleaseIRQRestore` (single-CPU) | Compiled |
| `kernel/task/`, `scheduler/` | Bounded cooperative task table (`TaskAt` snapshot copy) and inline runner | `Init`/`Tick` called |
| `kernel/fs/` | Fixed in-memory VFS (32 files x 4 KiB) | Compiled |
| `kernel/process/` | Fixed process table (63 PIDs); `Run()` unimplemented | Compiled |
| `kernel/syscall/` | Dispatch table (`SysAlloc`/`SysFree` removed, `Socket`/`Connect` return `ErrUnsupported`) | `Init` called |
| `kernel/net/`, `isolation/`, `stats/` | Host-testable protocol/limit/counter helpers (no live NIC) | Compiled, unused |
| `tools/genisr.sh` | Regenerates `kernel/interrupts/isr_stubs_amd64.s` | Build tool |
| `scripts/` | Build, run, debug, neutrality, and QEMU test scripts | Build/test tools |

## Interrupt Path

    CPU -> IDT gate -> isrN stub (push [0], vector) -> isrCommon
        -> push 15 GPRs, FXSAVE (incl. XMM15), save DS/ES
        -> load DS=ES=0x10, R14=&g0, X15=0, DF=0
        -> trapDispatch(*TrapFrame) [Go]
        -> restore DS/ES, FXRSTOR, pop 15 GPRs, IRETQ

`#DF` uses `IST1` (`cpu.doubleFaultStack`), strictly separate from `TSS.RSP0`
(`cpu.kernelTrapStack`).

## Go Image Layout (`build/go.elf` -> `build/kiwi.bin`)

`scripts/build.sh` extracts `.text` load address (`0x200000`), entry point
(`_rt0_kiwi`), and the exact span of non-empty, non-TLS `NOBITS` sections
(`.bss` + `.noptrbss`), failing the build if any allocated `PROGBITS` section
overlaps `[BSS_START, BSS_END)`.
