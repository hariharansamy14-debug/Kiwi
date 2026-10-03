#!/usr/bin/env bash
# QEMU integration test: boot the kernel and require the boot-OK marker with no
# fatal/panic output. Level: QEMU INTEGRATION TEST.
cd "$(dirname "$0")/.."
LOG=build/qemu-test.log; rm -f "$LOG"
qemu-system-x86_64 -accel tcg -m 128M -kernel build/kiwi.bin -display none \
  -serial "file:$LOG" -no-reboot >/dev/null 2>&1 &
QPID=$!
ok=0
for _ in $(seq 1 100); do                       # up to ~10 s
  if grep -q "KIWI: boot OK" "$LOG" 2>/dev/null; then ok=1; break; fi
  sleep 0.1
done
sleep 0.3                                       # let any late fatal output land
kill $QPID 2>/dev/null; wait $QPID 2>/dev/null
echo "---- serial log ----"; cat "$LOG"; echo "--------------------"
if grep -qE "FATAL|PANIC" "$LOG"; then echo "FAIL: fatal/panic output"; exit 1; fi
if [ $ok -ne 1 ]; then echo "FAIL: boot marker not seen"; exit 1; fi
echo "PASS: kiwi booted under QEMU"
