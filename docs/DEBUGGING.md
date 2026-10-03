# Debugging

`make debug` starts QEMU paused with a GDB stub on :1234 and attaches GDB to
`build/go.elf` (the Go image is linked at its real load address, so symbols
match). Breakpoints are set on `runtime.kiwiStart` and `main.main`.
Use `hbreak` (hardware breakpoints) - the CPU starts in 32-bit mode.

Boot stub symbols are not in `go.elf`; to debug `boot.S` use
`file build/boot.o`-style addresses or `-d in_asm,int -D qemu.log`.

Triple fault triage: run QEMU with `-d int,cpu_reset -no-reboot` and read the
last exception in the log. The breadcrumb `K` on serial means the stub started;
`M` means the Multiboot magic was wrong.

Known limitation: no DWARF, so no source-line stepping yet.
