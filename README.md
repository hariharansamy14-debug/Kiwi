# Kiwi Kernel

A small x86_64 operating-system kernel written in Go, with assembly only where
the CPU requires it. Long-term goal: a lightweight cloud-native kernel
foundation.

Current state: **Release candidate (`0.2.0-rc1`) for the narrow single-core
QEMU/Multiboot target defined in [docs/PRODUCTION_TARGET.md](docs/PRODUCTION_TARGET.md).**
All **17/17 QEMU integration tests** — including isolated ring-3 static ELF64
execution, SMEP/SMAP enforcement (`-cpu max`), real `SwitchContext` cooperative
scheduling (`test=sched`), and a 50-process ring-3 soak test with zero leaks
(`test=soak`) — pass on QEMU 8.2.2. **Not yet production-qualified** (pending
independent security review, `test=dfstack` on a newer QEMU/KVM, and full
deployment validation).

See [docs/PRODUCTION_TARGET.md](docs/PRODUCTION_TARGET.md),
[docs/THREAT_MODEL.md](docs/THREAT_MODEL.md),
[docs/RELEASE_EVIDENCE.md](docs/RELEASE_EVIDENCE.md),
[docs/STATUS.md](docs/STATUS.md), and [docs/SECURITY.md](docs/SECURITY.md).

## Quick start (Linux or WSL2)

Requirements: Go `1.26.x` (verified with Windows Go `1.26.3` via WSL2), QEMU
(`qemu-system-x86_64`), GNU binutils, GDB, make.

    make build     # compile user ELF64 tests + runtime + kernel -> build/kiwi.bin
    make run       # boot in QEMU, serial on this terminal (quit: Ctrl-A X)
    make test      # neutrality check + 17 QEMU integration tests
    make debug     # QEMU frozen at reset + GDB attached with symbols
    make clean

Host static analysis, unit tests, and bounded fuzz smoke tests:

    go vet -unsafeptr=false ./kernel/cpu ./kernel/memory ./kernel/fs ./kernel/syscall ./kernel/task ./kernel/process ./kernel/scheduler ./kernel/sync ./kernel/boot ./kernel/net ./kernel/stats ./kernel/isolation ./drivers/virtio
    go test -count=1 ./kernel/cpu ./kernel/memory ./kernel/fs ./kernel/syscall ./kernel/task ./kernel/process ./kernel/scheduler ./kernel/sync ./kernel/boot ./kernel/net ./kernel/stats ./kernel/isolation ./drivers/virtio

Windows: `scripts\build.ps1` invokes WSL2; `scripts\run.ps1` launches
Windows-native QEMU (neither `.ps1` script has been verified here).

Self-tests are selected via `-append test=<name>`:
`div0`, `ud`, `gp`, `pf`, `df`, `bp`, `tss`, `vmm`, `syscall`, `sync`, `switch`, `user`, `sched`, `soak`.

## Verification status

| Item | Status |
|------|--------|
| Boot stub, Multiboot v1 mmap parsing (`InitFromMmap`), mandatory CPUID checks | QEMU TESTED (QEMU 8.2.2) |
| GDT + TSS (`SelUserData=0x28`, `SelUserCode=0x30`, `RSP0` separated from `IST1`) | QEMU TESTED (QEMU 8.2.2) |
| SMEP & SMAP (`CR4.SMEP`/`SMAP`, `STAC`/`CLAC` user copy, trap-entry `CLAC`) | UNIT + QEMU TESTED (`-cpu max` & `qemu64` fallback) |
| IDT; fatal dumps (`#DE` `#UD` `#GP` `#PF` `#DF`); `#BP` resume | QEMU TESTED (QEMU 8.2.2) |
| PIC remap, PIT 100 Hz tick, IRQ dispatch, EOI, `Sleep` | QEMU TESTED (`200 ms => 20 ticks`) |
| `SpinLock.AcquireIRQSave`/`ReleaseIRQRestore` (`IF=1` & `IF=0`) | QEMU TESTED (`test=sync`) |
| Two-stack `SwitchContext` + real cooperative scheduler (`taskA`/`taskB`) | UNIT + QEMU TESTED (`test=switch`, `test=sched`) |
| VMM `IA32_EFER.NXE`, W^X, `MapPage`/`UnmapPage`/`INVLPG`, `CheckUserRange` | QEMU TESTED (`test=vmm`) |
| Syscall/IDT DPL guards, fail-closed `UserRangeValidator`, `copyFromUser`/`copyToUser` | UNIT + QEMU TESTED (`test=syscall`, `test=user`) |
| Isolated ring-3 ELF64 `init`/`fault` + 50-process lifecycle soak (0 leaks) | QEMU TESTED (`test=user`, `test=soak`) |
| ELF64 `ValidateELF` (14 cases) & TCP/UDP parsers (`1.44M` fuzz execs) | UNIT + FUZZ TESTED |
| Live VirtIO / network TX/RX, persistent storage, APIC/IO-APIC, SMP, KVM, real hardware | NOT IMPLEMENTED / NOT VERIFIED |

## Known limitations

- **Not production-qualified.** No independent security review or physical
  hardware validation has been performed.
- `go test ./...` is unsupported because `runtime/kernel` must be compiled with
  `-p runtime` via `scripts/build.sh`.
- No DWARF source-line info in GDB yet.
- QEMU 8.2.2 TCG aborts internally on `test=dfstack` (`cpus.c:504` iothread
  locking assertion).
- Legacy PIC/PIT only; single CPU; 1 GiB identity map; in-memory VFS only; no
  sub-page kernel heap or GC.

## Documentation & License

- [Production Target](docs/PRODUCTION_TARGET.md) · [Threat Model](docs/THREAT_MODEL.md) · [Release Evidence](docs/RELEASE_EVIDENCE.md) · [Audit](docs/AUDIT.md) · [Architecture](docs/ARCHITECTURE.md) · [Testing](docs/TESTING.md) · [Security](docs/SECURITY.md) · [Status](docs/STATUS.md) · [Roadmap](docs/ROADMAP.md)
- [Contributing](CONTRIBUTING.md) · [Code of Conduct](CODE_OF_CONDUCT.md) · [Security Policy](SECURITY.md) · [Changelog](CHANGELOG.md)

Licensed under the [Apache License, Version 2.0](LICENSE).
