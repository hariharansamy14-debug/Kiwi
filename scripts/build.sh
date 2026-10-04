#!/usr/bin/env bash
# Kiwi Kernel build script (Linux / WSL2).
#
# Why not plain `go build`?  The stock Go runtime assumes an OS underneath it.
# Kiwi compiles its OWN runtime package under the import path "runtime" and
# drives the Go toolchain (asm / compile / pack / link) directly.
set -euo pipefail
cd "$(dirname "$0")/.."

GOROOT="$(go env GOROOT)"
TOOLS="$GOROOT/pkg/tool/$(go env GOHOSTOS)_$(go env GOHOSTARCH)"
INC="$GOROOT/pkg/include"
B=build
mkdir -p "$B"

: > "$B/importcfg"

# build_pkg <import path> <dir> [compile flags...]
build_pkg() {
  local path="$1" dir="$2"; shift 2
  local out="$B/$(echo "$path" | tr '/' '_').a"
  local gofiles=("$dir"/*.go)
  local sfiles=()
  shopt -s nullglob; sfiles=("$dir"/*.s); shopt -u nullglob
  local symabis=()
  local asmflags=(-p "$path" -I "$INC" -D GOOS_linux -D GOARCH_amd64)

  if ((${#sfiles[@]})); then
    "$TOOLS/asm" "${asmflags[@]}" -gensymabis -o "$B/symabis" "${sfiles[@]}"
    symabis=(-symabis "$B/symabis")
  fi

  GOOS=linux GOARCH=amd64 "$TOOLS/compile" -p "$path" -pack -importcfg "$B/importcfg" \
      "${symabis[@]}" -o "$out" "$@" "${gofiles[@]}"

  local i=0
  for s in "${sfiles[@]}"; do
    "$TOOLS/asm" "${asmflags[@]}" -o "$B/asm_$i.o" "$s"
    "$TOOLS/pack" r "$out" "$B/asm_$i.o" >/dev/null
    i=$((i+1))
  done
  echo "packagefile $path=$PWD/$out" >> "$B/importcfg"
  echo "  built $path"
}

echo "[1/5] compiling Go packages"
# Kernel Go flags: no stack-split reliance, no race/cover, no optimisation surprises.
build_pkg runtime              runtime/kernel -+ -std
build_pkg kiwi/kernel/arch/x86_64 kernel/arch/x86_64
build_pkg kiwi/drivers/serial  drivers/serial
build_pkg kiwi/kernel/klog     kernel/klog
build_pkg kiwi/kernel/cpu      kernel/cpu
build_pkg kiwi/drivers/pic     drivers/pic
build_pkg kiwi/drivers/pit     drivers/pit
build_pkg kiwi/kernel/timer    kernel/timer
build_pkg kiwi/kernel/interrupts kernel/interrupts
build_pkg main                 kernel/main

echo "[2/5] linking Go image"
GO_TEXT=0x200000
"$TOOLS/link" -o "$B/go.elf" -importcfg "$B/importcfg" \
    -buildmode=exe -w -T $GO_TEXT -E _rt0_kiwi "$B/main.a"

# Guard: package-level dynamic initialisers create "..inittask" symbols that only
# the real Go runtime executes. Kiwi runs none, so such an initialiser would be
# silently skipped. Static (constant) initialisers are fine. Fail loudly instead.
if "$TOOLS/nm" "$B/go.elf" | grep -q '\.\.inittask'; then
  echo "ERROR: dynamic package initialisation detected (would never run):" >&2
  "$TOOLS/nm" "$B/go.elf" | grep '\.\.inittask' >&2
  exit 1
fi

echo "[3/5] extracting flat Go image"
objcopy -O binary "$B/go.elf" "$B/go.bin"
GO_ENTRY=$(readelf -h "$B/go.elf" | awk '/Entry point/ {print $4}')
# objcopy -O binary starts at the lowest allocated *section* (.text), so that
# is where the flat image must be placed in memory.
SECTIONS=$(readelf -SW "$B/go.elf" | sed -E 's/\[ *[0-9]+\]//')
GO_LOAD="0x$(echo "$SECTIONS" | awk '$1==".text" {print $3}')"
# Zero-initialised (NOBITS) sections, excluding TLS .tbss (not memory-resident).
BSS_MIN=-1; BSS_MAX=0
while read -r name type addr off size _; do
  [[ "$type" == "NOBITS" && "$name" != ".tbss" ]] || continue
  a=$((16#$addr)); e=$((a + 16#$size))
  if ((BSS_MIN < 0 || a < BSS_MIN)); then BSS_MIN=$a; fi
  if ((e > BSS_MAX)); then BSS_MAX=$e; fi
done <<< "$SECTIONS"
BSS_START=$(printf '0x%x' "$BSS_MIN"); BSS_END=$(printf '0x%x' "$BSS_MAX")
echo "  entry=$GO_ENTRY load=$GO_LOAD bss=[$BSS_START,$BSS_END)"

echo "[4/5] assembling boot stub"
as --64 -o "$B/boot.o" kernel/boot/boot.S --defsym GO_ENTRY="$GO_ENTRY" \
   --defsym GO_BSS_START="$BSS_START" --defsym GO_BSS_END="$BSS_END" 2>&1
as --64 -o "$B/goimage.o" kernel/boot/goimage.S

echo "[5/5] producing boot image"
ld -m elf_x86_64 -nostdlib -z max-page-size=4096 \
   --defsym GO_LOAD="$GO_LOAD" -T kernel/boot/linker.ld \
   --oformat binary -o "$B/kiwi.bin" "$B/boot.o" "$B/goimage.o"
ls -l "$B/kiwi.bin" | awk '{print "  kiwi.bin: " $5 " bytes"}'
