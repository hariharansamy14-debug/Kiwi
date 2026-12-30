// Package klog is Kiwi's earliest logging facility. It performs no heap
// allocation and has no dependencies beyond the serial driver, so it is usable
// from the first instruction of kernel Go code and from fault paths.
package klog

import (
	"kiwi/drivers/serial"
	arch "kiwi/kernel/arch/x86_64"
)

// Print writes s to the console.
func Print(s string) { serial.WriteString(s) }

// Char writes a single byte.
func Char(b byte) { serial.WriteByte(b) }

// Println writes s followed by a newline.
func Println(s string) {
	serial.WriteString(s)
	serial.WriteByte('\n')
}

const hexDigits = "0123456789abcdef"

// Hex writes v as 0x-prefixed lowercase hexadecimal with no leading zeros.
func Hex(v uint64) {
	var buf [16]byte
	n := 0
	for {
		buf[n] = hexDigits[v&0xF]
		n++
		v >>= 4
		if v == 0 {
			break
		}
	}
	serial.WriteString("0x")
	for n > 0 {
		n--
		serial.WriteByte(buf[n])
	}
}

// Hex64 writes v as exactly 16 hex digits (fixed width, for register dumps).
func Hex64(v uint64) {
	serial.WriteString("0x")
	for shift := 60; shift >= 0; shift -= 4 {
		serial.WriteByte(hexDigits[(v>>uint(shift))&0xF])
	}
}

// Dec writes v in decimal.
func Dec(v uint64) {
	var buf [20]byte
	n := 0
	for {
		buf[n] = byte('0' + v%10)
		n++
		v /= 10
		if v == 0 {
			break
		}
	}
	for n > 0 {
		n--
		serial.WriteByte(buf[n])
	}
}

// Panic reports an unrecoverable kernel error and stops the machine.
// Kiwi has no recover(): a kernel panic is final by design.
func Panic(msg string) {
	serial.WriteString("\n*** KIWI KERNEL PANIC: ")
	serial.WriteString(msg)
	serial.WriteString(" ***\n")
	arch.Halt()
}
