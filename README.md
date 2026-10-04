# Kiwi Kernel

A small x86_64 operating-system kernel written in Go, with assembly only where
the CPU requires it. Long-term goal: a lightweight cloud-native kernel
foundation. Current stage: **Phase 2 (partial) — boots, handles CPU exceptions, takes timer interrupts.**

## Quick start (Linux or WSL2)

Requirements: Go 1.22.x, QEMU (`qemu-system-x86_64`), GNU binutils, GDB, make.

    make build     # compile runtime + kernel, produce build/kiwi.bin
    make run       # boot in QEMU, serial on this terminal (quit: Ctrl-A X)
    make test      # neutrality check + QEMU boot integration test
    make debug     # QEMU frozen at reset + GDB attached with symbols
    make clean

Windows: `scripts\build.ps1` builds through WSL2; `scripts\run.ps1` runs the
image with Windows-native QEMU.

Expected serial output (CPU line varies with the host):

    Kiwi Kernel 0.2.0 (x86_64)
    boot: multiboot magic=0x2badb002
    boot: memory lower=639 KiB upper=129920 KiB
    cpu: vendor=AuthenticAMD maxleaf=13
    cpu: features: pae apic tsc msr fxsr sse2 nx lm
    cpu: GDT+TSS loaded (kernel CS=0x08, DS=0x10, TSS=0x18, IST1=#DF)
    interrupts: IDT loaded (vectors 0-31 exceptions, 32-47 PIC IRQs)
    timer: PIT periodic tick at 100 Hz, interrupts enabled
    timer: slept 200 ms => 20 ticks
    KIWI: timer OK
    KIWI: boot OK

Self-tests are selected from the boot command line, e.g.
`qemu-system-x86_64 -kernel build/kiwi.bin -append test=pf ...`
(`div0 ud gp pf df bp`).

(a stray leading `K` before the banner is the boot stub's breadcrumb.)

## Verification status

| Item                                                        | Status                                   |
|-------------------------------------------------------------|------------------------------------------|
| Boot stub, long mode, Go entry, serial, GDB                 | QEMU TESTED                              |
| GDT + TSS load, CPUID feature report                        | QEMU TESTED                              |
| IDT; fatal reports for #DE #UD #GP #PF with register dump   | QEMU TESTED (deliberately triggered)     |
| #BP returns and execution resumes (IRETQ, GPR+FXSAVE state) | QEMU TESTED                              |
| #DF on dedicated IST stack (via not-present #GP gate)       | QEMU TESTED, stack range asserted        |
| #DF via bad kernel stack (`test=dfstack`)                   | NOT VERIFIED: aborts QEMU 8.2.2 (below)  |
| PIC remap, PIT 100 Hz tick, IRQ dispatch, EOI, `Sleep`      | QEMU TESTED (200 ms => 20 ticks)         |
| `make test` (8 cases) + mutation check on the IST test      | QEMU TESTED                              |
| Local APIC / IO-APIC                                        | NOT IMPLEMENTED                          |
| High-resolution timers, deadline queue, task wakeup         | NOT IMPLEMENTED (needs scheduler)        |
| KVM, Windows `.ps1` scripts, real hardware                  | NOT YET VERIFIED                         |

## Known limitations (Phase 1)

- No DWARF: GDB shows function names and disassembly, not source lines
  (the Go linker's DWARF pass needs runtime types Kiwi does not have).
- Exceptions other than #BP are fatal by design (report + halt); there is no
  recovery path until processes exist (Phase 5).
- QEMU 8.2.2 (TCG) aborts with an internal assertion when a fault happens *while
  it delivers an exception* (e.g. RSP pointing at unmapped memory). That is an
  emulator bug, so the bad-stack #DF trigger cannot be validated here.
- Legacy PIC/PIT only; one CPU; interrupts and sleep are boot-CPU only.
- Identity mapping of the first 1 GiB only; no allocator.
- Boot image is ~1 MiB, mostly padding between boot stub and Go image.
- Tied to Go 1.22.x: `runtime/kernel/moduledata.go` mirrors that toolchain's
  linker contract. See `docs/GO-KERNEL.md`.

See `docs/` for architecture, boot flow, and the Go-kernel rules.
