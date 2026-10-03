// Package x86_64 holds the architecture-specific primitives of Kiwi.
// Everything here that touches the CPU directly is implemented in
// port_amd64.s; this file only declares and documents it.
package x86_64

// Outb writes one byte to an x86 I/O port.
// Unsafe/privileged: requires CPL0 (or IOPL). Invariant: port must belong to a
// device the caller owns. The caller (driver) guarantees it; a wrong port can
// reconfigure unrelated hardware.
func Outb(port uint16, val uint8)

// Inb reads one byte from an x86 I/O port. Same invariants as Outb.
func Inb(port uint16) uint8

// Halt disables interrupts and halts the CPU forever.
func Halt()

// Port of QEMU's isa-debug-exit device, used only by automated tests.
const qemuDebugExitPort = 0xF4

// QemuExit asks QEMU (started with -device isa-debug-exit,iobase=0xf4,iosize=4)
// to terminate. QEMU's process exit status becomes (code<<1)|1.
// On real hardware or without the device this write is ignored and the
// function falls through to Halt.
func QemuExit(code uint8) {
	Outb(qemuDebugExitPort, code)
	Halt()
}
