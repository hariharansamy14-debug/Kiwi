# Go as a kernel language: what Kiwi does

Distinguish: Go **language/compiler** (used), Go **runtime** (NOT used),
**Kiwi runtime** (ours), hardware.

## How the toolchain is used
`scripts/build.sh` calls `go tool asm|compile|pack|link` directly. The package at
`runtime/kernel/` is compiled with `-p runtime -+ -std`, so compiler built-ins
(`runtime.memmove`, `runtime.panicIndex`, ...) bind to Kiwi's versions.
`go build` is not used because it would pull in the real runtime.

## What does not exist
Garbage collector, heap, goroutines/scheduler, channels, maps, interfaces needing
dynamic allocation, `defer`/`panic`/`recover`, `fmt` and the standard library.
Anything needing them fails at link time with an undefined `runtime.*` symbol -
that is the intended safety net. Kernel code is allocation-free Go: fixed
arrays, structs, pointers, `unsafe`.

## Contracts Kiwi satisfies by hand
- R14 = `g` pointer; `g0` is zeroed, so stack-split checks never fire.
- X15 = 0.
- TLS: ABI0<->ABIInternal wrappers read `g` from `-8(FS)`; `rt0.s` points FS base
  at a slot containing `&g0`.
- Linker: needs `runtime.mapinitnoop` and `type:runtime.moduledata` (size).
  `moduledata.go` mirrors Go 1.22; re-verify when upgrading Go.

## Unsafe rule
Every significant `unsafe` use documents: why, the memory invariant, who
guarantees it, and the consequence of violation (see `kernel/main/main.go`).
