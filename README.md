# Kiwi Kernel

A small x86_64 operating-system kernel written in Go, with assembly only where
the CPU requires it. Long-term goal: a lightweight cloud-native kernel
foundation. Current stage: **Phase 1 — boots under QEMU and prints over serial.**

## Quick start (Linux or WSL2)

Requirements: Go 1.22.x, QEMU (`qemu-system-x86_64`), GNU binutils, GDB, make.

    make build     # compile runtime + kernel, produce build/kiwi.bin
    make run       # boot in QEMU, serial on this terminal (quit: Ctrl-A X)
    make test      # neutrality check + QEMU boot integration test
    make debug     # QEMU frozen at reset + GDB attached with symbols
    make clean

Windows: `scripts\build.ps1` builds through WSL2; `scripts\run.ps1` runs the
image with Windows-native QEMU.

Expected serial output:

    Kiwi Kernel 0.1.0 (x86_64)
    boot: multiboot magic=0x2badb002
    boot: memory lower=639 KiB upper=129920 KiB
    KIWI: boot OK

(a stray leading `K` before the banner is the boot stub's breadcrumb.)

## Verification status

| Item                                   | Status                                        |
|----------------------------------------|-----------------------------------------------|
| Boot stub → long mode → Go entry       | QEMU TESTED (QEMU 8.2.2, TCG, Linux host)     |
| Serial console, klog, multiboot parse  | QEMU TESTED                                   |
| GDB attach, breakpoints in Go symbols  | QEMU TESTED                                   |
| Automated boot test (`make test`)      | QEMU TESTED, incl. negative test              |
| KVM acceleration                       | NOT YET VERIFIED (no /dev/kvm where built)    |
| Windows `.ps1` scripts                 | IMPLEMENTED, NOT YET VERIFIED                 |
| Real hardware                          | NOT YET VERIFIED                              |
| Host unit tests                        | none yet (no host-testable logic exists)      |

## Known limitations (Phase 1)

- No DWARF: GDB shows function names and disassembly, not source lines
  (the Go linker's DWARF pass needs runtime types Kiwi does not have).
- No exception handlers yet (Phase 2): any CPU fault is a triple fault, and
  QEMU with `-no-reboot` simply exits.
- Identity mapping of the first 1 GiB only; no allocator; no interrupts.
- Boot image is ~1 MiB, mostly padding between boot stub and Go image.
- Tied to Go 1.22.x: `runtime/kernel/moduledata.go` mirrors that toolchain's
  linker contract. See `docs/GO-KERNEL.md`.

See `docs/` for architecture, boot flow, and the Go-kernel rules.
