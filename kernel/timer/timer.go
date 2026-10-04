// Package timer provides the kernel tick counter and a sleep primitive.
//
// Phase 2 scope: a periodic tick (PIT, IRQ0) and a halt-based Sleep for the
// boot CPU. Not yet implemented: high-resolution timers, per-CPU/APIC timers,
// deadline queues, and waking *tasks* (needs the scheduler, Phase 4).
package timer

import (
	"kiwi/drivers/pic"
	"kiwi/drivers/pit"
	arch "kiwi/kernel/arch/x86_64"
)

var (
	ticks uint64 // written only by Tick (interrupt context); aligned 64-bit reads are atomic on x86
	hz    uint32
)

// Init starts the periodic tick at the given frequency and unmasks IRQ0.
// Interrupts remain disabled until the caller executes arch.Sti.
func Init(frequency uint32) {
	hz = frequency
	pit.SetFrequency(frequency)
	pic.Unmask(0)
}

// Tick is called by the IRQ0 handler. Interrupt context: must stay trivial.
func Tick() { ticks++ }

// Ticks returns ticks since Init.
func Ticks() uint64 { return ticks }

// Hz returns the tick frequency.
func Hz() uint32 { return hz }

// Sleep halts the CPU until at least ms milliseconds of ticks have elapsed.
// Resolution is one tick. Must be called in normal context (not from a handler).
func Sleep(ms uint64) {
	need := (ms*uint64(hz) + 999) / 1000 // round up
	if need == 0 {
		need = 1
	}
	deadline := ticks + need
	for ticks < deadline {
		arch.Idle()
	}
}
