# Testing

Levels: `UNIT TESTED`, `FUZZ TESTED`, `COMPILED`, `QEMU TESTED`, `INTEGRATION TESTED`, `HARDWARE TEST`.

## Static Analysis & Host Unit Tests

    go vet -unsafeptr=false ./kernel/cpu ./kernel/memory ./kernel/fs ./kernel/syscall ./kernel/task ./kernel/process ./kernel/scheduler ./kernel/sync ./kernel/boot ./kernel/net ./kernel/stats ./kernel/isolation ./drivers/virtio
    go test -count=1 ./kernel/cpu ./kernel/memory ./kernel/fs ./kernel/syscall ./kernel/task ./kernel/process ./kernel/scheduler ./kernel/sync ./kernel/boot ./kernel/net ./kernel/stats ./kernel/isolation ./drivers/virtio

Latest result (Windows Go 1.26.3): **PASS** (13/13 packages; 12 with test files).

Note: `go test ./...` fails on `kiwi/runtime/kernel` and `kiwi/kernel/main` because `runtime/kernel` uses `runtime`-only ABI selectors and must be built with `-p runtime` via `scripts/build.sh`.

## Bounded Fuzz Smoke Tests

    go test -run=^$ -fuzz=FuzzValidateELF -fuzztime=3s ./kernel/boot
    go test -run=^$ -fuzz=FuzzParseTCP -fuzztime=3s ./kernel/net
    go test -run=^$ -fuzz=FuzzValidateIPv4UDP -fuzztime=3s ./kernel/net

Latest result (Windows Go 1.26.3): **PASS** (`1,437,441` total execs, 0 crashes):
- `FuzzValidateELF`: `416,390` execs
- `FuzzParseTCP`: `466,187` execs
- `FuzzValidateIPv4UDP`: `554,864` execs

## Build & Neutrality Checks

    rm -rf build && ./scripts/build.sh
    ./scripts/check-neutrality.sh

Latest result (WSL2 Ubuntu, Binutils 2.42, Windows Go 1.26.3 via `WSLENV=GOOS:GOARCH`):
- `build/kiwi.bin`: `1,182,338` bytes (`entry=0x200320`, `load=0x200000`, `bss=[0x220aa0,0x26d6e0)`).
- Static W^X ring-3 binaries built from `user/init/init.S` and `user/fault/fault.S`.
- `go.exe tool nm` `..inittask` guard and `PROGBITS`/BSS overlap guard: **PASS**.
- `scripts/check-neutrality.sh`: **PASS**.

## QEMU Integration Tests (`17/17` PASS)

    ./scripts/test-qemu.sh

Latest result (QEMU 8.2.2, `-accel tcg -m 128M`):
1. `boot`: Multiboot mmap (`7 entries, 31712 free frames`), CPUID, `GDT+TSS`, `smep=unsupported smap=unsupported` fallback, `IDT`, `timer OK`, `boot OK`.
2. `div0`, `ud`, `gp`, `pf`, `df`, `#DF` IST1 stack range check.
3. `bp`: `#BP` resumes cleanly through `boot OK`.
4. `tss`: `KIWI: tss OK` (`RSP0` separated from `IST1`, 16-byte aligned).
5. `vmm`: `KIWI: vmm OK` (W^X, `NXE`, `INVLPG`, `CheckUserRange`).
6. `syscall`: `KIWI: syscall-guard OK` (IDT DPLs, `SysAlloc`/`SysFree` disabled, `Socket`/`Connect` return `ErrUnsupported`).
7. `sync`: `KIWI: sync OK` (`AcquireIRQSave`/`ReleaseIRQRestore` preserves `IF=1` and `IF=0`).
8. `switch`: `KIWI: switch OK` (two-stack `SwitchContext` callee-saved register preservation).
9. `user`: `KIWI: user OK`, `getpid -> 1`, `exit status 0`, `user: fault vec=14 #PF ... cr2=0x0000000000200000`, `KIWI: user-isolation OK` (0 leaks).
10. `sched`: `sched: A1`, `sched: B1`, `sched: A2`, `sched: B2`, `sched: switches=8 trace=ABab`, `KIWI: sched OK`.
11. `soak`: `soak: processes=50 ticks=190 leaks=0`, `KIWI: soak OK`.
12. `smap` (`-cpu max`): `cpu: smep=enabled smap=enabled`, `KIWI: user OK`, `user: fault vec=14 #PF`, `KIWI: user-isolation OK`, `KIWI: boot OK`.

## Known Gaps

- `test=dfstack` reproduces QEMU 8.2.2 TCG internal assertion (`ERROR:system/cpus.c:504:qemu_mutex_lock_iothread_impl: assertion failed: (!qemu_mutex_iothread_locked())`, core dump). `/dev/kvm` exists (`crw-rw---- root kvm`) but requires KVM device permissions or newer QEMU to test.
- `scripts/build.ps1`, `scripts/run.ps1`, `scripts/debug.sh`, Go `1.22.x`, and physical hardware have not been tested.
