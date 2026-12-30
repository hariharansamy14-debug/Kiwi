# Kiwi Kernel Engineering Status

Audit environment: Windows 11 + WSL2 (Ubuntu), Windows Go 1.26.3 (`go.exe`), GNU Make 4.3, GNU Binutils 2.42, QEMU 8.2.2 (`tcg`), GNU GDB 15.1.

Status labels: `PLANNED`, `IMPLEMENTED`, `COMPILED`, `UNIT TESTED`, `QEMU TESTED`, `INTEGRATION TESTED`, `HARDENED`, `RELEASE QUALIFIED`.

## Subsystem Inventory

| # | Subsystem | Primary Files | Labels | Verified Behavior | Remaining Work |
|---|-----------|---------------|--------|-------------------|----------------|
| 1 | Boot & kernel entry | `kernel/boot/boot.S`, `goimage.S`, `linker.ld` | COMPILED, QEMU TESTED | Multiboot v1, 1 GiB identity map, long-mode switch, safe BSS zeroing | Parse Multiboot mmap; split boot R/W/X perms |
| 2 | CPU init & TSS | `kernel/cpu/features.go`, `gdt.go`, `arch/x86_64/cpu_amd64.s` | COMPILED, UNIT TESTED, QEMU TESTED | Mandatory CPUID, `SelUserData=0x28`/`SelUserCode=0x30`, `RSP0` != `IST1`, `SMEP`+`SMAP` verified on `-cpu max` & fallback on `qemu64` | SMP per-CPU state |
| 3 | Go toolchain & linker | `scripts/build.sh`, `Makefile` | COMPILED, QEMU TESTED | WSL2 -> Windows Go 1.26.3 (`WSLENV=GOOS:GOARCH`), `go tool nm`, `..inittask` guard, `PROGBITS`/BSS overlap guard | Go 1.22.x not verified locally |
| 4 | Kernel runtime | `runtime/kernel/rt0.s`, `runtime.go`, `moduledata.go` | COMPILED, QEMU TESTED | `g0`/`tls0`/`bootStack`, `G0Addr()`, `memmove`, `memclrNoHeapPointers`, `panicBounds`, `epclntab` | No GC/heap/goroutines/maps by design |
| 5 | IDT, exceptions, PIC | `kernel/interrupts/*`, `drivers/pic/pic.go` | COMPILED, QEMU TESTED | `#DE`/`#UD`/`#GP`/`#PF`/`#DF` fatal dumps, `#DF` on IST1, `#BP` resume, `isrCommon` saves/restores `DS`/`ES`, restores `R14`/`X15` | `test=dfstack` aborts QEMU 8.2.2 TCG; no APIC/IO-APIC |
| 6 | Timer & sync | `drivers/pit/pit.go`, `kernel/timer/timer.go`, `kernel/sync/*` | COMPILED, QEMU TESTED (`test=sync`) | PIT 100 Hz tick, `Sleep(200)` => 20 ticks; `SpinLock.AcquireIRQSave`/`ReleaseIRQRestore` verified (`IF=1` and `IF=0`), `//go:noescape`, `storeUint32` `$0-12` fixed | No deadline queue or SMP contention tests |
| 7 | Physical memory | `kernel/memory/alloc.go`, `mmap.go`, `*_test.go` | COMPILED, UNIT TESTED, QEMU TESTED | Multiboot v1 `InitFromMmap` (7 entries, 31,712 free frames, reserved-wins); `FreeChecked`, double-free/invalid-free counters | Boot modules reservation |
| 8 | Virtual memory | `kernel/memory/vmm.go`, `paging_amd64.s`, `vmm_test.go` | COMPILED, UNIT TESTED, QEMU TESTED | `IA32_EFER.NXE`, W^X, `INVLPG`, `CheckUserRange`, `NewUserAddressSpace`/`DestroyAddressSpace` verified in QEMU | `SMEP`/`SMAP`; SMP TLB shootdown |
| 9 | Kernel allocator | — | PLANNED | Only 4 KiB frame allocator exists | Sub-page slab allocator |
| 10 | ELF64 loader | `kernel/boot/elfloader.go`, `elfloader_test.go`, `elfloader_fuzz_test.go` | UNIT TESTED, FUZZ TESTED, QEMU TESTED | `ValidateELF` (14 cases + 361k fuzz execs), `LoadELFInto` with rollback verified in `test=user` | Dynamic linking intentionally excluded |
| 11 | User/kernel isolation | `kernel/cpu/gdt.go`, `arch/x86_64/cpu_amd64.s`, `user/*` | QEMU TESTED (`test=user`) | Fixed `SelUserData=0x28`/`SelUserCode=0x30`; real ring-3 `init` & `#PF` fault containment with 0 leaked frames | `SMEP`/`SMAP`, external security review |
| 12 | Syscalls & process | `kernel/syscall/*.go`, `kernel/process/*` | COMPILED, UNIT TESTED, QEMU TESTED (`test=syscall`, `test=user`) | `SysAlloc`/`SysFree` disabled, `Socket`/`Connect` return `ErrUnsupported`, fail-closed `UserRangeValidator`, `OnExit`/`CurrentPID` return cleanly to ring 0 | `Process.Run` still lives in `main.runUserELF` |
| 13 | Tasks & scheduling | `kernel/task/*`, `kernel/scheduler/*` | COMPILED, UNIT TESTED, QEMU TESTED (`test=switch`, `test=sched`) | `TaskAt` snapshot copy; explicit state transitions (`LegalTransition`); `SwitchContext` cooperative `RunAll`/`Yield`/`ExitCurrent` (`ABab`, `switches=8`) | Preemption not yet implemented |
| 14 | Drivers & VFS | `drivers/*`, `kernel/fs/vfs.go` | COMPILED, UNIT TESTED (VFS/VirtIO shell) | Serial/PIC/PIT QEMU-tested; in-memory VFS host-tested | No live VirtIO transport or block driver |
| 15 | Net & isolation | `kernel/net/*.go`, `fuzz_test.go`, `kernel/isolation/*`, `kernel/stats/*` | COMPILED, UNIT TESTED, FUZZ TESTED | `ParseTCP` + `ValidateIPv4UDP` (`866k` fuzz execs), `ReceiveUDP` dest-IP/wildcard matching | No live NIC/packet TX/RX |
| 16 | Build, test, release | `Makefile`, `scripts/*`, `.github/workflows/ci.yml`, `docs/*` | COMPILED, QEMU TESTED | `go vet -unsafeptr=false` + 12/12 host packages + 3 fuzz tests (`1.23M` execs) + 14/14 QEMU cases + SHA-256 + neutrality check | Remote GitHub Actions not yet run; no git remote |
