#!/usr/bin/env bash
# Start QEMU frozen at the first instruction with a GDB stub on :1234, then
# attach GDB with Kiwi's symbols (the Go image is linked at its load address).
cd "$(dirname "$0")/.."
qemu-system-x86_64 -accel tcg -m 128M -kernel build/kiwi.bin -display none \
  -serial stdio -no-reboot -S -gdb tcp::1234 &
QPID=$!
trap 'kill $QPID 2>/dev/null' EXIT
sleep 1
gdb -q -ex "set architecture i386:x86-64" -ex "file build/go.elf" \
    -ex "target remote :1234" -ex "hbreak runtime.kiwiStart" -ex "hbreak main.main"
