#!/usr/bin/env bash
# Boot Kiwi in QEMU with the serial console on this terminal. Quit: Ctrl-A X.
cd "$(dirname "$0")/.."
ACCEL=tcg; [ -w /dev/kvm ] && ACCEL=kvm
exec qemu-system-x86_64 -accel "$ACCEL" -m 128M -kernel build/kiwi.bin \
  -nographic -no-reboot -device isa-debug-exit,iobase=0xf4,iosize=0x04
