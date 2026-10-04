# Architecture (Phase 1)

    QEMU -kernel  ->  boot.S  ->  rt0.s  ->  runtime.kiwiStart  ->  main.main
     (Multiboot)     32->64bit    Go ABI      Kiwi runtime          kernel
                     stub         setup                             |
                                                       klog -> serial driver -> arch.Outb/Inb

| Path                      | Role                                              |
|---------------------------|---------------------------------------------------|
| `kernel/boot/`            | boot stub, boot linker script, image embedding    |
| `runtime/kernel/`         | Kiwi runtime (compiled as import path `runtime`)  |
| `kernel/arch/x86_64/`     | port I/O and CPU primitives (assembly + decls)    |
| `drivers/serial/`         | polled 16550 UART driver (COM1)                   |
| `kernel/klog/`            | allocation-free logging and `Panic`               |
| `kernel/cpu/`             | GDT, TSS (IST1 for #DF), CPUID feature detection  |
| `kernel/interrupts/`      | IDT, ISR stubs (generated), TrapFrame, dispatch   |
| `kernel/timer/`           | tick counter, `Sleep`                             |
| `drivers/pic`, `drivers/pit` | 8259A remap/mask/EOI; 8254 channel 0 periodic  |
| `kernel/main/`            | `main.main`, the kernel entry point               |
| `tools/genisr.sh`         | regenerates `isr_stubs_amd64.s`                   |
| `scripts/`                | build, run, debug, tests                          |

Directories from the long-term layout (scheduler, filesystem, networking, ...)
are intentionally NOT created yet; they appear when their phase starts.

## Interrupt path (Phase 2)

    CPU -> IDT gate -> isrN stub (push [0], vector) -> isrCommon
        -> push 15 GPRs, FXSAVE -> trapDispatch(*TrapFrame) [Go]
        -> FXRSTOR, pop GPRs, IRETQ

Handlers run in interrupt context (IF=0): no blocking, no sleeping. `#DF` uses
IST1 so it survives a corrupted kernel stack. FXSAVE is required because the Go
handler may clobber XMM registers the interrupted code was using.
