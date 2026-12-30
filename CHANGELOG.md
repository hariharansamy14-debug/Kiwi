# Changelog

All notable changes to Kiwi Kernel are documented here.

## Unreleased (0.2.0-rc1)

### Fixed
- **Critical GDT bug:** `SelUserData` (`0x20`) pointed to the upper half of the 16-byte TSS descriptor (`0x18..0x27`). Fixed to `SelUserData = 0x28` (`0x2B` with RPL3) and `SelUserCode = 0x30` (`0x33` with RPL3) in `kernel/cpu/gdt.go` and `kernel/arch/x86_64/cpu_amd64.s`.
- Forward `GOOS=linux GOARCH=amd64` across the WSL2-to-Windows boundary (`WSLENV`) in `scripts/build.sh`.
- Replace standalone `nm.exe` lookup with `go tool nm` in `scripts/build.sh` and `scripts/test-qemu.sh` so the `..inittask` guard fails loudly instead of silently skipping.
- Skip zero-size `NOBITS` linker placeholders (`.typelink`/`.itablink`) when computing BSS bounds in `scripts/build.sh`, fixing silent zeroing of initialized `.data` (including `exceptionNames`), and add a `PROGBITS`/BSS overlap guard.
- Update `runtime/kernel/moduledata.go` (`epclntab`) and `runtime/kernel/rt0.s` (`panicBounds`) for Go 1.26.3.
- Fix operator-precedence bug in `kernel/memory/vmm.go` (`virtual&(pageSize-1)`, `physical&(pageSize-1)`).
- Fix `kernel/process/process_test.go` compilation error (`Process{}` instead of `nil`).
- Separate `TSS.RSP0` (`kernelTrapStack`) from `TSS.IST1` (`doubleFaultStack`) in `kernel/cpu/gdt.go`.
- Fix `isrCommon` to save/restore `DS`/`ES`, load kernel `DS`/`ES`, restore `R14` to `g0`, and zero `X15` before entering Go handlers.
- Fix `SwitchContext` in `kernel/arch/x86_64/cpu_amd64.s` to preserve callee-saved registers (`BX`, `BP`, `R12`-`R15`).
- Fix `task.TaskAt` to return a snapshot value copy instead of a pointer to mutable internal storage after releasing the lock.
- Add `AcquireIRQSave`/`ReleaseIRQRestore` to `kernel/sync.SpinLock`.
- Fix `kernel/net.ParseTCP` missing `ihlen+TCPHeaderSize` bounds check and IPv4 header checksum validation.
- Fix `kernel/net.ReceiveUDP` to match `destinationIP` (with wildcard `0.0.0.0` support).

### Security
- Remove `SysAlloc`/`SysFree` from the DPL3 syscall table (`kernel/syscall/init.go`).
- Replace fake `0` success return in `kernel/syscall.Connect` and fake fd allocation in `Socket` with explicit `ErrUnsupported`.
- Enable `IA32_EFER.NXE` when CPUID reports `NX`, enforce W^X in `MapPage`, refuse `noExecute=true` when NXE is inactive, and add `INVLPG` TLB invalidation on `UnmapPage` and remaps.
- Enforce mandatory CPUID features (`LM`, `PAE`, `MSR`, `FXSR`, `SSE2`) during boot.
- Harden `kernel/boot/elfloader.go` with freestanding `ValidateELF` (`ET_EXEC`, `EM_X86_64`, exact `phentsize`, `phnum` bounds, overflow checks, W^X, overlapping segment rejection, executable `entry` coverage) and allocation rollback in `LoadELF`.

### Added
- Multiboot v1 memory-map parsing (`kernel/memory/mmap.go`, `mmap_test.go`) with overflow checks and reserved-overrides-usable pass.
- Isolated user PML4 lifecycle (`NewUserAddressSpace`, `DestroyAddressSpace`) keeping `pdpt[0]` strictly supervisor-only (`U=0`).
- CPUID-gated `CR4.SMEP` and `CR4.SMAP` support (`kernel/cpu/features.go`, `features_test.go`), narrowly scoped `STAC`/`CLAC` user-copy brackets (`kernel/syscall/usercopy.go`), and trap-entry `CLAC` (`isr_common_amd64.s`).
- Real cooperative `SwitchContext` scheduler (`scheduler.InitTaskFrame`, `Yield`, `ExitCurrent`, `RunAll`, `taskTrampoline`) with explicit task lifecycle state transitions (`kernel/task/task.go`, `kernel/scheduler/scheduler_test.go`).
- Sustained 50-process ring-3 soak test (`test=soak`, 0 leaks) and `-cpu max` SMEP/SMAP QEMU test.
- `LoadELFInto`, `arch.EnterUserCall`/`ReturnFromUser`, ring-3 `#PF` fault containment in `interrupts.trapDispatch`, `syscall.OnExit`/`CurrentPID`, and static W^X ring-3 binaries (`user/init/init.S`, `user/fault/fault.S`) verified end-to-end via QEMU `test=user` with zero frame leaks.
- Production qualification docs: `docs/PRODUCTION_TARGET.md`, `docs/THREAT_MODEL.md`, `docs/RELEASE_EVIDENCE.md`.
- QEMU integration tests (`17/17`): `boot`, `#DE`/`#UD`/`#GP`/`#PF`/`#DF`/IST1, `#BP`, `tss`, `vmm`, `syscall`, `sync`, `switch`, `user`, `sched`, `soak`, and `smap` (`-cpu max`).
- Host unit tests for `ValidateELF`, VMM guards, prohibited allocator syscalls, unsupported network syscalls, `TaskAt` snapshots, UDP IP matching, and TCP validation.
- Open-source documentation: `docs/STATUS.md`, `docs/SECURITY.md`, `docs/RELEASE_AUDIT.md`, `CODE_OF_CONDUCT.md`, `SECURITY.md`, `CHANGELOG.md`, and `.editorconfig`.

## Prior Commits
- `d14776a`: Initialize x86_64 CPU (GDT/TSS/IDT, exception handlers, PIC+PIT timer).
- `ce49472`: Bootstrap Kiwi Kernel (Multiboot boot stub, Go runtime, serial console).
