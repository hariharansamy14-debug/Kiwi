# Kiwi Kernel Release Audit (0.2.0-dev)

Audit date: 2026-12-30
Environment: Windows 11, WSL2 (Ubuntu), GNU Make 4.3, GNU Binutils 2.42, Windows Go 1.26.3 (`go.exe`), QEMU 8.2.2 (`-accel tcg -m 128M`), GNU GDB 15.1.

## Release Classification

**OPEN-SOURCE DEVELOPMENT RELEASE READY (local — GitHub remote not configured)**

- Kiwi Kernel is **experimental** and **not production-ready**.
- Safe to publish as an open-source development repository once a confirmed GitHub remote is configured.
- **Not qualified** for untrusted workloads, multi-tenant execution, live networking, SMP, or physical hardware.

## Baseline & Post-Fix Subsystem Table

| Subsystem | Implementation | Test Evidence | Remaining Defect / Blocker | Severity | Next Action |
|-----------|----------------|---------------|----------------------------|----------|-------------|
| Boot & CPU init | `kernel/boot/boot.S`, `kernel/cpu/features.go`, `gdt.go` | **PASS** (QEMU boot, `test=tss`, mandatory CPUID check, `IA32_EFER.NXE`) | Multiboot mmap not parsed; boot identity map is 1 GiB R/W/X | Medium | Parse Multiboot mmap; split kernel text/data perms |
| Runtime & toolchain | `runtime/kernel/*`, `scripts/build.sh` | **PASS** (`build/kiwi.bin` 1,119,554 bytes, `entry=0x2001e0`, `bss=[0x211560,0x259100)`, `..inittask` + BSS overlap guards) | Go `1.22.x` CI compat unverified; `go test ./...` fails on `runtime/kernel` and `main` | Low | Document Go `1.26.3` pin |
| Interrupts & TSS | `kernel/interrupts/*`, `kernel/cpu/gdt.go` | **PASS** (`#DE`, `#UD`, `#GP`, `#PF`, `#DF`, IST1, `#BP` resume, `test=tss`, `DS`/`ES`/`R14`/`X15` save/restore) | `test=dfstack` aborts QEMU 8.2.2 TCG; no APIC/IO-APIC | Medium | Verify `test=dfstack` on newer QEMU/KVM |
| Physical memory | `kernel/memory/alloc.go` | **PASS** (host tests + QEMU 31,712 frames) | No double-free diagnostics; ignores mmap holes | Medium | Add debug double-free tracking |
| Virtual memory | `kernel/memory/vmm.go`, `paging_amd64.s` | **PASS** (host guard tests + QEMU `test=vmm` incl. map/read/remap/`INVLPG`/unmap/W^X/NXE) | No full user-only PML4 split yet; single-CPU `INVLPG` only | High | Implement isolated user PML4 for Phase 5 |
| ELF64 loader | `kernel/boot/elfloader.go` | **PASS** (`ValidateELF` unit tests: 14 malformed/overflow/W^X/overlap cases; `LoadELF` rollback) | Not wired into kernel boot or ring-3 execution | High | Wire into isolated user PML4 with static `init` binary |
| Syscalls & isolation | `kernel/syscall/*` | **PASS** (host + QEMU `test=syscall`: `SysAlloc`/`SysFree` disabled, `Socket`/`Connect` return `ErrUnsupported`, IDT vector DPL checks) | `Write`/`Read`/`Open` lack user-pointer range validation; `EnterUserMode` unused | Critical (for userspace) | Add `copyFromUser`/`copyToUser` before enabling ring 3 |
| Task, scheduler, sync | `kernel/task/*`, `scheduler/*`, `sync/*` | **PASS** (host `TaskAt` snapshot copy; `SwitchContext` saves `BX`/`BP`/`R12`-`R15`; `SpinLock` IRQ-save/restore added) | Cooperative inline runner only (no real task-switch driver or preemption); `AcquireIRQSave` untested in QEMU | Medium | Add two-task QEMU switch test |
| Network helpers & VirtIO | `kernel/net/*`, `drivers/virtio/mmio.go` | **PASS** (host UDP dest-IP + wildcard tests; TCP bounds + IPv4 checksum + options tests) | No live PCI/VirtIO transport or packet TX/RX | Low (deferred) | Phase 7 driver implementation |
| Open-source hygiene | `LICENSE`, `NOTICE`, `PATENTS.md`, `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`, `SECURITY.md`, `CHANGELOG.md`, `.editorconfig`, `.github/workflows/ci.yml` | **PASS** (neutrality check + secret/local-path scan: zero hits) | Remote GitHub Actions run unexecuted; no git remote configured | Low | Configure remote and verify CI |

## Verification Matrix

| Check | Command | Result |
|-------|---------|--------|
| Host unit tests (12 packages) | `go test -count=1 -v ./kernel/memory ./kernel/fs ./kernel/syscall ./kernel/task ./kernel/process ./kernel/scheduler ./kernel/sync ./kernel/boot ./kernel/net ./kernel/stats ./kernel/isolation ./drivers/virtio` | **PASS** |
| Clean freestanding build | `rm -rf build && ./scripts/build.sh` (WSL2) | **PASS** (`kiwi.bin`: 1,119,554 bytes) |
| Neutrality check | `./scripts/check-neutrality.sh` (WSL2) | **PASS** |
| QEMU integration tests (11 cases) | `./scripts/test-qemu.sh` (WSL2, QEMU 8.2.2) | **PASS** |
| Secret / local-path scan | PowerShell regex scan across non-`.git`/non-`build` files | **PASS** (0 matches) |
| `go test ./...` | N/A (freestanding `runtime/kernel` requires `-p runtime`) | **NOT RUN** (unsupported by design) |
| `scripts/build.ps1`, `run.ps1`, `debug.sh`, KVM | N/A | **NOT RUN** |
| GitHub Actions CI (remote) | N/A (no remote configured) | **NOT RUN** |
| `test=dfstack` | QEMU 8.2.2 TCG aborts internally on fault-during-delivery | **BLOCKED** |
| Physical hardware / SMP / live VirtIO | N/A | **NOT RUN** |
