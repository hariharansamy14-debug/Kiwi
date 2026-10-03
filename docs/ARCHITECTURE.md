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
| `kernel/main/`            | `main.main`, the kernel entry point               |
| `scripts/`                | build, run, debug, tests                          |

Directories from the long-term layout (scheduler, filesystem, networking, ...)
are intentionally NOT created yet; they appear when their phase starts.
