# Kiwi Kernel Production Target (v0.3.0-target)

This document defines the narrow, verifiable scope for Kiwi Kernel's initial target environment. Kiwi Kernel is **not** a general-purpose desktop OS, Linux replacement, or multi-tenant cloud hypervisor.

## Declared Initial Production Target

- **CPU architecture:** Single-core `x86_64` (64-bit long mode) with mandatory `LM`, `PAE`, `MSR`, `FXSR`, `SSE2` features; `NX` strongly expected (`IA32_EFER.NXE` enabled when CPUID reports `NX`).
- **Boot method:** Multiboot v1 (`0x2BADB002`) loading a flat image at `0x100000` (boot stub) and `0x200000` (Go kernel).
- **Virtualization environment:** QEMU (`qemu-system-x86_64`, TCG; version `8.2.2` verified locally). KVM and other hypervisors are not yet verified.
- **Physical hardware:** **Not supported / not verified.**
- **Memory range:** `64 MiB` to `1 GiB` physical RAM (first `1 GiB` identity-mapped; usable allocator frames bounded to `[0x400000, min(RAM, 0x40000000))` honoring Multiboot v1 memory map when present).
- **Workload type:** Single-node, single-process static `ELF64` (`ET_EXEC`, `EM_X86_64`, little-endian, W^X) test/embedded workloads using only Kiwi's documented syscalls (`write` fd=1, `getpid`, `exit`, and validated in-memory VFS `open`/`read`/`close`).
- **Security model:** Supervisor-only kernel (`U=0` identity map) plus isolated per-process lower-half user PML4 (`U=1`, W^X, NX) with fail-closed syscall user-pointer validation and dedicated `TSS.RSP0` / `IST1` stacks.
- **Filesystem & storage:** Fixed-capacity in-memory VFS (`32` files × `4 KiB`). **No persistent block storage.**
- **Networking:** **Not part of initial target.** Packet parsers (`ARP`/`IPv4`/`UDP`/`TCP`) are host-tested only; `socket`/`connect` syscalls return `ErrUnsupported`.
- **Resource limits:** Up to `63` processes, `64` tasks, `32` file descriptors, `MaxIOBytes = 4096`, `MaxPathBytes = 256`, `maxLoadPages = 256` (`1 MiB`) per ELF64 executable.
- **Failure & recovery:** Fatal kernel exceptions and panics print full register state to COM1 and halt cleanly (`CLI; HLT`). Ring-3 faults in isolated user processes terminate the faulting process (when running inside `Process.Run` / user runner) without halting the kernel.

## Explicitly Unsupported

- Multi-core / SMP and APIC/IO-APIC interrupt routing.
- Linux/POSIX ABI compatibility, dynamic linking (`ET_DYN`), threads, signals, or `fork`/`execve`.
- Persistent disk filesystems, PCI/VirtIO live storage or networking, internet access.
- Physical bare-metal hardware, UEFI/Secure Boot, signed updates, DMA isolation.
- Multi-tenant hostile workload hosting until external security review and sustained soak testing pass.
