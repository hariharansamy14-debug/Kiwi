#!/usr/bin/env bash
# QEMU integration tests. Level: QEMU INTEGRATION TEST.
# Each case boots the kernel with a command-line option that selects a self-test,
# waits for a terminal marker, then checks the serial log.
cd "$(dirname "$0")/.."
GOTOOL="$(go env GOROOT)/pkg/tool/$(go env GOHOSTOS)_$(go env GOHOSTARCH)"
fails=0

# run_case <name> <cmdline> <terminal marker>   -> log in build/test-<name>.log
run_case() {
  local name="$1" cmdline="$2" marker="$3" log="build/test-$1.log"
  rm -f "$log"
  qemu-system-x86_64 -accel tcg -m 128M -kernel build/kiwi.bin -append "$cmdline" \
    -display none -serial "file:$log" -no-reboot >/dev/null 2>&1 &
  local qp=$!
  for _ in $(seq 1 100); do grep -q "$marker" "$log" 2>/dev/null && break; sleep 0.1; done
  sleep 0.3
  kill $qp 2>/dev/null; wait $qp 2>/dev/null
}

# expect <name> <fixed string>   /   reject <name> <extended regex>
expect() { grep -qF -- "$2" "build/test-$1.log" || { echo "  FAIL [$1]: missing '$2'"; fails=$((fails+1)); }; }
reject() { grep -qE -- "$2" "build/test-$1.log" && { echo "  FAIL [$1]: unexpected '$2'"; fails=$((fails+1)); } || true; }

echo "case: boot (no fault)"
run_case boot "" "kernel idle"
for s in "cpu: vendor=" "cpu: GDT+TSS loaded" "interrupts: IDT loaded" \
         "KIWI: timer OK" "KIWI: boot OK"; do expect boot "$s"; done
reject boot "EXCEPTION|PANIC|FATAL"

for spec in "div0:0:#DE" "ud:6:#UD" "gp:13:#GP" "pf:14:#PF" "df:8:#DF"; do
  IFS=: read -r t vec nm <<<"$spec"
  echo "case: fault $t (expect vector $vec $nm)"
  run_case "$t" "test=$t" "fatal exception, halting"
  expect "$t" "KIWI EXCEPTION vec=$vec $nm"
  expect "$t" "KIWI: fatal exception, halting"
  reject "$t" "KIWI: boot OK|PANIC|FATAL"     # must not continue past a fatal fault
done
expect pf "cr2=0x0000000040000000"

echo "case: #DF handler must run on the dedicated IST stack"
read -r base size < <("$GOTOOL/nm" -n -size build/go.elf | awk '/doubleFaultStack/ {print "0x"$1, $2}')
frame=$(tr -d '\r' < build/test-df.log | sed -n 's/.*frame=\(0x[0-9a-f]*\).*/\1/p')
if [ -z "$frame" ] || (( frame < base || frame >= base + size )); then
  echo "  FAIL [df]: frame=$frame not inside doubleFaultStack [$base,+$size)"; fails=$((fails+1))
fi

echo "case: #BP must return and boot must continue (IRETQ + register restore)"
run_case bp "test=bp" "kernel idle"
for s in "exception: #BP breakpoint" "test: returned from #BP handler" "KIWI: timer OK" "KIWI: boot OK"; do expect bp "$s"; done
reject bp "EXCEPTION|PANIC|FATAL"

if [ $fails -ne 0 ]; then echo "FAILED: $fails check(s)"; exit 1; fi
echo "PASS: all QEMU integration cases"
