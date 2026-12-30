# Kiwi Kernel Engineering Audit

Date: 2026-12-30
Environment: Windows 11, WSL2 (Ubuntu), GNU Make 4.3, GNU Binutils 2.42, Windows Go 1.26.3 (`go.exe`), QEMU 8.2.2 (`-accel tcg -m 128M`), GNU GDB 15.1.

## Severity Classification

- **P0:** Critical security or system-integrity defect.
- **P1:** Major correctness, isolation, or reliability defect.
- **P2:** Missing core functionality or insufficient test coverage.
- **P3:** Maintainability, performance, documentation, or convenience.

## Subsystem Audit Table

| Subsystem | Files | Status | Bugs / Security Risks / Stubs | Severity | Current Mitigation / Action |
|-----------|-------|--------|-------------------------------|----------|-----------------------------|
| Bootloader & entry | `kernel/boot/boot.S`, `goimage.S`, `linker.ld` | QEMU TESTED | Multiboot v1 mmap ignored (`memUpper` only); boot identity map is 1 GiB `P\|W\|PS` (`U=0`); no `SMAP`/`SMEP` | P2 | Supervisor-only (`U=0`) confirmed; parse mmap next |
| Toolchain & runtime | `scripts/build.sh`, `runtime/kernel/*` | QEMU TESTED | `go test ./...` unsupported (`runtime/kernel` needs `-p runtime`); Go 1.22.x not verified | P3 | Documented exact test command; `..inittask` + `PROGBITS`/BSS overlap guards active |
| CPU / GDT / TSS | `kernel/cpu/features.go`, `gdt.go` | QEMU TESTED | Mandatory CPUID enforced (`lm/pae/msr/fxsr/sse2`); `TSS.RSP0` separated from `IST1` | — | Verified by `test=tss` and `#DF` IST check |
| Interrupts & traps | `kernel/interrupts/*` | QEMU TESTED | `isrCommon` saves/restores `DS`/`ES`, `FXSAVE` (`XMM15`), restores `R14=&g0`, clears `X15`; `test=dfstack` aborts QEMU 8.2.2 TCG | P2 | `test=dfstack` blocked by emulator bug; verify on newer QEMU/KVM |
| Timer & sync | `drivers/pit`, `kernel/timer`, `kernel/sync` | QEMU TESTED (`test=sync`) | `SpinLock.AcquireIRQSave`/`ReleaseIRQRestore` implemented and tested; no deadline queue or task wakeup; single-CPU only | P2 | Add timer queue after scheduler completes |
| Physical memory | `kernel/memory/alloc.go` | UNIT + QEMU TESTED | `FreeChecked`, `doubleFrees`, `invalidFrees`, `AllocatorStats` added; ignores mmap holes | P2 | Add Multiboot mmap reservation parser |
| Virtual memory | `kernel/memory/vmm.go`, `paging_amd64.s` | UNIT + QEMU TESTED (`test=vmm`) | Precedence bug fixed; `IA32_EFER.NXE` enabled; W^X & `INVLPG` enforced; `CheckUserRange` added | P1 | Build isolated user-only PML4 creation/destruction before enabling ring 3 |
| Kernel allocator | — | PLANNED | No sub-page kernel heap/slab allocator | P2 | Design slab allocator after Phase 5 |
| Task & scheduler | `kernel/task/*`, `kernel/scheduler/*`, `cpu_amd64.s` | UNIT + QEMU TESTED (`test=switch`) | `TaskAt` returns snapshot copy; `SwitchContext` preserves `BX`/`BP`/`R12`-`R15` (verified in QEMU); scheduler still inline cooperative | P2 | Wire real task stacks into scheduler; defer preemption |
| User/kernel isolation | `kernel/arch/x86_64/cpu_amd64.s`, `kernel/boot/elfloader.go` | BLOCKED (NOT ENABLED) | `EnterUserMode` unused; `LoadELF` not wired into boot; no user-mode `init` binary yet | **P0** (for untrusted code) | Keep ring-3 disabled until isolated user PML4 + `init` end-to-end QEMU tests pass |
| Syscalls | `kernel/syscall/*.go` | UNIT + QEMU TESTED (`test=syscall`) | `SysAlloc`/`SysFree` removed; `Socket`/`Connect` return `ErrUnsupported`; `Write`/`Read`/`Open` use fail-closed `UserRangeValidator` + `copyFromUser`/`copyToUser`/`copyUserCString` + `MaxIOBytes=4096` + `fdMu` lock + fd reuse; `Exit` still calls `arch.Hlt()` | P1 | Replace `Exit` halt with process termination once real ring-3 processes exist |
| ELF64 loader | `kernel/boot/elfloader.go` | UNIT + FUZZ TESTED | `ValidateELF` enforces magic, `ET_EXEC`, `EM_X86_64`, exact `phentsize`, `phnum`, overflow-safe bounds, W^X, non-overlapping page ranges, executable `entry`; `LoadELF` rolls back on error | P1 | Wire into isolated user PML4 and test live in QEMU |
| Process management | `kernel/process/process.go` | UNIT TESTED | `Process.Run()` is an unimplemented stub printing a message | P2 | Implement with isolated address space and `EnterUserMode` |
| Filesystem | `kernel/fs/vfs.go` | UNIT TESTED | Fixed in-memory VFS only (32 files x 4 KiB); no persistent storage or directories | P2 | Keep labeled as in-memory VFS only |
| Networking | `kernel/net/*.go` | UNIT + FUZZ TESTED | `ParseTCP` bounds/checksum/offset fixed; `ReceiveUDP` matches `destinationIP`/wildcard; no live NIC | P2 | Defer live networking until VirtIO transport is built |
| VirtIO / drivers | `drivers/virtio/mmio.go` | UNIT TESTED (shell) | Constants and state struct only; no PCI discovery, MMIO I/O, IRQs, or virtqueues | P2 | Implement PCI/VirtIO transport in Phase 7 |
| Isolation / stats | `kernel/isolation/limits.go`, `kernel/stats/stats.go` | UNIT TESTED | Standalone tables/counters not yet wired into live kernel paths | P3 | Wire during Phase 6+ |

## Prioritized Implementation Backlog

1. **P0:** Separate user-only PML4 address-space creation/teardown (`NewUserAddressSpace` / `DestroyAddressSpace`) and a minimal static ELF64 `init` binary executed via `EnterUserMode` in QEMU.
2. **P1:** Wire `Process.Run()` and replace `syscall.Exit` `HLT` with safe process teardown and resource reclamation.
3. **P1:** Parse Multiboot memory map in `memory.Init` so reserved RAM/MMIO holes cannot be allocated.
4. **P2:** Integrate `SwitchContext` into a real cooperative multi-task scheduler (and add `test=sched`).
5. **P2:** Implement VirtIO MMIO/PCI transport, block device, and live QEMU network TX/RX test.
6. **P2:** Verify `test=dfstack` on newer QEMU/KVM and test Windows `.ps1` / `make debug` workflows.
