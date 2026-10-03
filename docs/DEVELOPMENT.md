# Development

- Host: Windows + WSL2 (Ubuntu), or Linux. Install: `golang-go` (1.22.x),
  `qemu-system-x86`, `binutils`, `gdb`, `make`.
- Build never touches host disks or bootloaders; QEMU is the only target.
- Pipeline: `make build` -> `build/kiwi.bin` (image), `build/go.elf` (symbols).
- Commit style: small, meaningful commits; one subsystem at a time.
