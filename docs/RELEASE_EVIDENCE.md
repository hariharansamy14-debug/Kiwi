# Kiwi Kernel Release Evidence Log

Date: 2026-12-30
Environment: Windows 11, WSL2 (Ubuntu), GNU Make 4.3, GNU Binutils 2.42, Windows Go 1.26.3 (`go.exe`), QEMU 8.2.2 (`-accel tcg -m 128M`), GNU GDB 15.1.

## Final Artifact

- File: `build/kiwi.bin`
- Size: `1,182,338` bytes
- Entry: `0x200320` (`_rt0_kiwi`)
- Load address: `0x200000`
- BSS range: `[0x220aa0, 0x26d6e0)`
- SHA-256: `EE3FE98E238EF0019AC5CD54B0BAA2A0AC3EA920CBA0576511AF49326E39CB82`

## Executed Verification Commands

| Check | Command | Result |
|-------|---------|--------|
| Static analysis (13 pkgs) | `go vet -unsafeptr=false ./kernel/cpu ./kernel/memory ./kernel/fs ./kernel/syscall ./kernel/task ./kernel/process ./kernel/scheduler ./kernel/sync ./kernel/boot ./kernel/net ./kernel/stats ./kernel/isolation ./drivers/virtio` | **PASS** (exit `0`) |
| Host unit tests (13 pkgs) | `go test -count=1 ./kernel/cpu ./kernel/memory ./kernel/fs ./kernel/syscall ./kernel/task ./kernel/process ./kernel/scheduler ./kernel/sync ./kernel/boot ./kernel/net ./kernel/stats ./kernel/isolation ./drivers/virtio` | **PASS** (all 13 packages; 12 with test files; `scheduler` re-verified after `ExitCurrent` increment) |
| Fuzz smoke: ELF | `go test -run=^$ -fuzz=FuzzValidateELF -fuzztime=3s ./kernel/boot` | **PASS** (`416,390` execs, 0 crashes) |
| Fuzz smoke: TCP | `go test -run=^$ -fuzz=FuzzParseTCP -fuzztime=3s ./kernel/net` | **PASS** (`466,187` execs, 0 crashes) |
| Fuzz smoke: UDP | `go test -run=^$ -fuzz=FuzzValidateIPv4UDP -fuzztime=3s ./kernel/net` | **PASS** (`554,864` execs, 0 crashes) |
| Clean freestanding build | `rm -rf build && ./scripts/build.sh` (WSL2) | **PASS** (`init.elf`, `fault.elf`, `kiwi.bin`, `..inittask` + `PROGBITS`/BSS overlap guards) |
| Neutrality check | `./scripts/check-neutrality.sh` (WSL2) | **PASS** (`PASS: no vendor/AI references`) |
| QEMU integration suite | `./scripts/test-qemu.sh` (WSL2, QEMU 8.2.2 TCG) | **PASS** (`17/17` cases) |
| `test=dfstack` | `timeout 5 qemu-system-x86_64 -accel tcg -m 128M -kernel build/kiwi.bin -append test=dfstack ...` | **BLOCKED** (QEMU 8.2.2 TCG core dump: `ERROR:system/cpus.c:504:qemu_mutex_lock_iothread_impl: assertion failed: (!qemu_mutex_iothread_locked())`) |
| Remote GitHub Actions CI | Run `52714713956` (`5783fdeb912c2833905ebb311cbc1b25bd0d70a9`) | **PASS** (`host-tests`: success, `qemu-kernel`: success — `https://github.com/hariharansamy14-debug/Kiwi/actions/runs/52714713956`) |

## Key New QEMU Evidence

- **SMEP/SMAP fallback (default `-cpu qemu64`):** `cpu: smep=unsupported smap=unsupported` (no `CR4` bits set, no `STAC`/`CLAC` executed).
- **SMEP/SMAP enabled (`-cpu max`):** `cpu: features: pae apic tsc msr fxsr sse2 smep smap nx lm 1gb-pages`, `cpu: smep=enabled smap=enabled`, `KIWI: user OK` (bracketed `STAC`/`CLAC` user copy + trap-entry `CLAC`), `user: fault vec=14 #PF ... cr2=0x0000000000200000`, `KIWI: user-isolation OK`, `KIWI: boot OK`.
- **Cooperative `SwitchContext` scheduler (`build/test-sched.log`):** `sched: A1`, `sched: B1`, `sched: A2`, `sched: B2`, `sched: switches=8 trace=ABab`, `KIWI: sched OK`.
- **Sustained ring-3 soak (`build/test-soak.log`):** `soak: processes=50 ticks=190 leaks=0` (`25` valid `init` + `25` `#PF` kernel-read fault containments, zero frame/double-free/invalid-free/process-table leaks), `KIWI: soak OK`.

## Independent Release Gate Evaluation

| Gate | Status | Evidence / Reason |
|------|--------|-------------------|
| A — Build integrity | **PASS** | Clean build, `..inittask` + `PROGBITS`/BSS guards, SHA-256 recorded |
| B — Core kernel correctness | **PASS** (with `test=dfstack` note) | Multiboot mmap, `FreeChecked`, `VMM`/`NXE`/`INVLPG`, TSS/IDT, `#DE`/`#UD`/`#GP`/`#PF`/`#DF`/IST1/`#BP`, `sync`, `switch` all pass |
| C — User/kernel isolation & security | **PASS** (emulator) | `U=0` kernel map, isolated PML4, fixed ring-3 GDT selectors, `NXE`, W^X, `SMEP`+`SMAP` verified on `-cpu max`, fail-closed syscalls, `#PF` containment |
| D — Real user-space execution & lifecycle | **PASS** | Static ELF64 `init` and `fault` execute in ring 3, `soak` runs 50 lifecycles with 0 leaks |
| E — Declared production-target functionality | **PASS** | Matches single-core QEMU/Multiboot/in-memory-VFS target in `PRODUCTION_TARGET.md` |
| F — Scheduler & reliability validation | **BLOCKED** | Real `SwitchContext` scheduler (`test=sched`) and 50-process soak (`test=soak`) pass; `test=dfstack` remains blocked by QEMU 8.2.2 TCG internal assertion |
| G — Release reproducibility & remote CI | **PASS** | Byte-for-byte reproducible SHA-256 across rebuilds (`EE3FE98E238EF0019AC5CD54B0BAA2A0AC3EA920CBA0576511AF49326E39CB82`); GitHub Actions run `52714713956` on commit `5783fdeb912c2833905ebb311cbc1b25bd0d70a9` passed both `host-tests` and `qemu-kernel` (`https://github.com/hariharansamy14-debug/Kiwi/actions/runs/52714713956`) |
| H — Independent security review & deployment validation | **BLOCKED** | No external security review or physical-hardware validation performed |

**Release Decision:** **3. Stable release candidate ready for validation** (not production-qualified while Gates F and H remain open).
