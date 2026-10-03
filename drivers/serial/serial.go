// Package serial is a polled 16550 UART driver for COM1 (I/O ports 0x3F8..0x3FF).
package serial

import arch "kiwi/kernel/arch/x86_64"

const (
	com1   = 0x3F8
	regTHR = 0 // transmit holding (DLAB=0)
	regDLL = 0 // divisor latch low (DLAB=1)
	regIER = 1
	regDLH = 1 // divisor latch high (DLAB=1)
	regFCR = 2
	regLCR = 3
	regMCR = 4
	regLSR = 5

	lsrTHRE = 0x20 // transmit holding register empty
)

// Init programs COM1 for 115200 baud, 8 data bits, no parity, 1 stop bit,
// FIFOs enabled, interrupts disabled (output is polled for now).
func Init() {
	arch.Outb(com1+regIER, 0x00)
	arch.Outb(com1+regLCR, 0x80) // DLAB on
	arch.Outb(com1+regDLL, 0x01) // divisor 1 => 115200 baud
	arch.Outb(com1+regDLH, 0x00)
	arch.Outb(com1+regLCR, 0x03) // 8N1, DLAB off
	arch.Outb(com1+regFCR, 0xC7) // enable+clear FIFOs, 14-byte threshold
	arch.Outb(com1+regMCR, 0x0B) // DTR | RTS | OUT2
}

// WriteByte sends one byte, translating '\n' to "\r\n".
// The wait is bounded so a machine with no UART cannot hang the kernel.
func WriteByte(b byte) {
	if b == '\n' {
		WriteByte('\r')
	}
	for spin := 0; spin < 100000; spin++ {
		if arch.Inb(com1+regLSR)&lsrTHRE != 0 {
			break
		}
	}
	arch.Outb(com1+regTHR, b)
}

// WriteString sends every byte of s.
func WriteString(s string) {
	for i := 0; i < len(s); i++ {
		WriteByte(s[i])
	}
}
