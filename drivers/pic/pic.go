// Package pic drives the legacy 8259A programmable interrupt controllers.
// Kiwi uses them first because every PC (and QEMU) has them; the APIC replaces
// them later, at which point the PIC is fully masked.
package pic

import arch "kiwi/kernel/arch/x86_64"

const (
	master    = 0x20
	slave     = 0xA0
	cmdEOI    = 0x20
	icw1Init  = 0x11 // initialise, expect ICW4
	icw4x86   = 0x01 // 8086 mode
	VectorBase = 32  // IRQ0 => vector 32, clear of CPU exceptions 0..31
)

func ioWait() { arch.Outb(0x80, 0) } // unused diagnostic port: ~1us delay

// Init remaps IRQs 0..15 to vectors 32..47 and masks every line.
// (By default the PIC delivers IRQ0..7 on vectors 8..15, which collide with
// CPU exceptions such as #DF.)
func Init() {
	arch.Outb(master, icw1Init); ioWait()
	arch.Outb(slave, icw1Init); ioWait()
	arch.Outb(master+1, VectorBase); ioWait()   // ICW2: master offset
	arch.Outb(slave+1, VectorBase+8); ioWait()  // ICW2: slave offset
	arch.Outb(master+1, 4); ioWait()            // ICW3: slave on IRQ2
	arch.Outb(slave+1, 2); ioWait()             // ICW3: slave cascade identity
	arch.Outb(master+1, icw4x86); ioWait()
	arch.Outb(slave+1, icw4x86); ioWait()
	arch.Outb(master+1, 0xFF)
	arch.Outb(slave+1, 0xFF)
}

// Unmask enables delivery of one IRQ line (0..15).
func Unmask(irq uint8) {
	port := uint16(master + 1)
	if irq >= 8 {
		port = slave + 1
		irq -= 8
		// the slave hangs off master IRQ2, which must be open too
		arch.Outb(master+1, arch.Inb(master+1)&^(1<<2))
	}
	arch.Outb(port, arch.Inb(port)&^(1<<irq))
}

// EOI acknowledges an IRQ so the controller can deliver the next one.
func EOI(irq uint8) {
	if irq >= 8 {
		arch.Outb(slave, cmdEOI)
	}
	arch.Outb(master, cmdEOI)
}
