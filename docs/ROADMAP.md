# Kiwi Kernel Roadmap

See [STATUS.md](STATUS.md), [SECURITY.md](SECURITY.md), and [RELEASE_AUDIT.md](RELEASE_AUDIT.md) for verified status and open risks.

## Completed (Verified)

- Phases 1-2 boot, CPU, GDT/TSS/IST1, IDT, exception dumps (`#DE`, `#UD`, `#GP`, `#PF`, `#DF`), `#BP` resume, PIC, PIT 100 Hz tick, and `Sleep` (`QEMU TESTED`).
- Toolchain/BSS recovery (`WSLENV=GOOS:GOARCH`, `go tool nm`, `..inittask` guard, `PROGBITS`/BSS overlap guard, Go 1.26.3 `epclntab`/`panicBounds`).
- Security hardening batch: removed `SysAlloc`/`SysFree` from DPL3 syscalls; replaced fake `Socket`/`Connect` success with `ErrUnsupported`; separated `TSS.RSP0` from `doubleFaultStack`; hardened `isrCommon` (`DS`/`ES`, `R14`, `X15`); enforced mandatory CPUID features; enabled `IA32_EFER.NXE`; enforced W^X and `INVLPG` in VMM; verified `test=tss`, `test=vmm`, and `test=syscall` in QEMU (11/11 passing).
- Defect fixes: `SwitchContext` callee-saved register preservation, `task.TaskAt` snapshot copy, `SpinLock.AcquireIRQSave`/`ReleaseIRQRestore`, `ParseTCP` bounds & IPv4 checksum, `ReceiveUDP` destination-IP/wildcard matching, `ValidateELF` overlap rejection, `LoadELF` rollback.
- Open-source repository completion (`CODE_OF_CONDUCT.md`, `SECURITY.md`, `CHANGELOG.md`, `.editorconfig`, CI workflow hardening, neutrality & secret scans).

## Next Milestone

**Complete Phase 5 User/Kernel Isolation:**
1. Implement separate user/kernel virtual address-space layout (kernel mappings supervisor-only, excluded from user PML4).
2. Implement `copyFromUser`/`copyToUser` with strict user-range, overflow, page-crossing, and max-size checks for `Write`, `Read`, and `Open`.
3. Embed and run a minimal static ELF64 `init` binary via `LoadELF` + `EnterUserMode` in QEMU, testing `write`, `getpid`, `exit`, unknown syscall, prohibited syscall, and invalid-pointer fault containment.

## Later Phases

- Real cooperative/preemptive scheduling tests (`SwitchContext`, `AcquireIRQSave`).
- Process lifecycle cleanup, wait, resource accounting, and IPC.
- PCI/VirtIO MMIO transport, block/initramfs, live QEMU network TX/RX tests.
- SMP, namespaces, and workload telemetry after multi-process isolation passes.
