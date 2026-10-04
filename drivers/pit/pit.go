// Package pit programs the 8253/8254 programmable interval timer (channel 0),
// the first periodic tick source. Replaced by the local-APIC timer later.
package pit

import arch "kiwi/kernel/arch/x86_64"

const (
	BaseHz   = 1193182 // fixed input clock
	chan0    = 0x40
	command  = 0x43
	cmdRate  = 0x34 // channel 0, lobyte/hibyte, mode 2 (rate generator), binary
)

// SetFrequency makes channel 0 raise IRQ0 about hz times per second.
// The divisor is 16 bits, so the usable range is roughly 19 Hz .. 1.19 MHz.
func SetFrequency(hz uint32) {
	div := uint32(BaseHz) / hz
	if div > 0xFFFF {
		div = 0xFFFF
	}
	if div < 1 {
		div = 1
	}
	arch.Outb(command, cmdRate)
	arch.Outb(chan0, uint8(div))
	arch.Outb(chan0, uint8(div>>8))
}
