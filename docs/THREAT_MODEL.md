# Kiwi Kernel Threat Model

This threat model applies to the target defined in [PRODUCTION_TARGET.md](PRODUCTION_TARGET.md).

## Trust Boundaries

- **Trusted:** Host hypervisor/QEMU, Multiboot loader (validated defensively), Go toolchain, kernel code running in ring 0.
- **Untrusted:** User-mode ELF64 binaries, all syscall arguments/pointers, network packet bytes passed to parsers, malformed boot memory-map entries.

## Threats & Mitigations

| Threat | Impact | Existing Protections | Missing Protections / Residual Risk | Tests |
|--------|--------|----------------------|-------------------------------------|-------|
| Malformed boot info / mmap | Allocator hands out reserved/MMIO RAM | Multiboot magic check; overflow-safe `InitFromMmap` marks all frames used before freeing interior `type==1` pages; reserves cmdline/mmap bounds | Multiboot boot modules and arbitrary firmware quirks beyond v1 mmap not handled | `kernel/memory` mmap tests; QEMU boot |
| Malformed ELF64 executable | Arbitrary mapping, W^X bypass, kernel overwrite | `ValidateELF`: magic/class/endian/version, `ET_EXEC`, `EM_X86_64`, exact `phentsize`, `phnum<=64`, overflow checks, W^X, non-overlapping page ranges, lower-half bounds, `entry` in exec segment; `LoadELFInto` rollback | `maxLoadPages=256` cap; no dynamic linking | `TestValidateELF*`, `FuzzValidateELF` |
| Malicious user program accessing kernel memory | Disclosure / corruption of kernel | Boot 1 GiB identity map is supervisor-only (`U=0`); user PML4 copies only supervisor entries for kernel text/data/stacks; `DestroyAddressSpace` frees only user-created tables/frames | Single-CPU only; no `SMEP`/`SMAP` enabled yet (needs CPUID gating + testing) | `test=user`, `test=vmm` |
| Invalid syscall args / user pointers | Arbitrary kernel read/write, DoS | `UserRangeValidator` wired to `memory.CheckUserRange`, `UserMinAddr=0x40000000`, `MaxIOBytes=4096`, `MaxPathBytes=256`, page-by-page `copyUserCString`, fail-closed when validator nil | TOCTOU mitigated only because kernel is single-CPU and syscalls run with `IF=0` | `TestValidateUserRange`, `TestCopyHelpers*`, `test=user` |
| Privilege escalation via IDT / allocator syscalls | Full kernel compromise | IDT vectors `0..127` are DPL0 (`0x8E`), only vector `128` is DPL3 (`0xEE`); `SysAlloc`/`SysFree` unregistered; `Socket`/`Connect` return `ErrUnsupported` | No user-space virtual memory growth (`brk`/`mmap`) yet | `test=syscall`, `TestProhibitedAllocatorSyscallsRejected` |
| Corrupt stack / broken trap state | Kernel hijack or triple fault | Separate `TSS.RSP0` (`kernelTrapStack`) and `IST1` (`doubleFaultStack`); `isrCommon` saves/restores `DS`/`ES` and `FXSAVE` (`XMM15`), sets `DS=ES=0x10`, `R14=&g0`, `X15=0` | `test=dfstack` aborts QEMU 8.2.2 TCG internally | `test=tss`, `#DF` IST check, `#BP` resume |
| Allocator corruption / double-free / exhaustion | UAF, silent leak, crash | `FreeChecked` rejects and counts double/invalid/unaligned frees; `Alloc` returns `0` cleanly on exhaustion; `DestroyAddressSpace` reclaims user frames | Sub-page heap allocator does not exist yet | `TestDoubleFree*`, `TestAllocatorExhaustion` |
| Malformed network packets | OOB read/panic, spoofed delivery | `ParseTCP` checks `ihlen+TCPHeaderSize`, IPv4 checksum, `ipTotal`, data offset; `ReceiveUDP` matches `destinationIP` (with wildcard `0.0.0.0`) | No live NIC driver; TCP state machine incomplete | `TestParseTCPValidation`, `FuzzParseTCP`, `FuzzValidateIPv4UDP` |
| Concurrency / IRQ deadlock | Deadlock, state race | `SpinLock.AcquireIRQSave`/`ReleaseIRQRestore`; `TaskAt` returns snapshot copy; `fdMu` protects fd table | Single-CPU only; no SMP memory ordering or TLB shootdown | `test=sync`, `TestTaskAtReturnsSnapshotCopy` |
| Supply-chain / build drift / secrets | Compromised image or leaked credentials | `..inittask` guard, `PROGBITS`/BSS overlap guard, neutrality check, secret regex scan, pinned CI permissions | No signed releases, reproducible-build hash comparison, or external audit | `scripts/build.sh`, `check-neutrality.sh` |

## Deployment Distinction

- **Trusted dev / QEMU:** Supported with current mitigations.
- **Untrusted / hostile multi-tenant workloads:** **NOT QUALIFIED** until `SMEP`/`SMAP` (where supported), sustained soak testing, independent security review, and verified remote CI are completed.
