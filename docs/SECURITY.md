# Kiwi Kernel Security Model & Audit

Kiwi Kernel is **experimental** and **not hardened or qualified for untrusted workloads or production use**.

## Mitigations Status

| Area | Status | Evidence / Notes |
|------|--------|------------------|
| Build-time `..inittask` guard | IMPLEMENTED, COMPILED | `scripts/build.sh` fails loudly if `go tool nm` fails or finds `..inittask` |
| Build-time `PROGBITS`/BSS overlap guard | IMPLEMENTED, QEMU TESTED | Prevents zero-size `NOBITS` placeholders from pulling `.data` into BSS wipe |
| Mandatory CPUID feature enforcement | QEMU TESTED | Boot panics if `LM`, `PAE`, `MSR`, `FXSR`, or `SSE2` is missing |
| `IA32_EFER.NXE` & W^X in `MapPage` | QEMU TESTED (`test=vmm`) | Enables `NXE` when supported; refuses `noExecute` without `NXE` and rejects `writable && !noExecute` |
| `INVLPG` TLB invalidation | QEMU TESTED (`test=vmm`) | Invoked on `UnmapPage` and leaf remaps (single-CPU only) |
| Dedicated `TSS.RSP0` & `IST1` stacks | QEMU TESTED (`test=tss`, `#DF`) | `kernelTrapStack` and `doubleFaultStack` verified non-overlapping and 16-byte aligned |
| `isrCommon` ring-3 trap hygiene | COMPILED, QEMU TESTED (`#BP`/`#DF`) | Saves/restores `DS`/`ES` and `FXSAVE` (incl. `XMM15`); loads kernel `DS`/`ES`, `R14=&g0`, `X15=0` |
| Prohibited allocator syscalls removed | UNIT TESTED, QEMU TESTED (`test=syscall`) | `SysAlloc`/`SysFree` unregistered; IDT vectors `0..127` are DPL0 (`0x8E`), vector `128` is DPL3 (`0xEE`) |
| Fake network success removed | UNIT TESTED, QEMU TESTED (`test=syscall`) | `Socket` and `Connect` return `ErrUnsupported` |
| ELF64 header/segment/overlap validation | UNIT TESTED | `ValidateELF` checks magic, `ET_EXEC`, `EM_X86_64`, exact `phentsize`, `phnum` bounds, overflows, W^X, page-range overlaps, and executable `entry`; `LoadELF` rolls back on failure |
| TCP/UDP packet parser hardening | UNIT TESTED | `ParseTCP` checks `ihlen+TCPHeaderSize`, IPv4 checksum, data offset, overflow; `ReceiveUDP` matches `destinationIP` (with `0.0.0.0` wildcard) |
| Interrupt-safe spinlock primitive | COMPILED | `SpinLock.AcquireIRQSave`/`ReleaseIRQRestore` preserve `RFLAGS.IF` (single-CPU) |
| Neutrality & secret scan | PASS | Zero forbidden vendor/AI references, secrets, tokens, or local paths |
| Syscall buffer validation (`Write`/`Read`/`Open`) | UNIT + QEMU TESTED (`test=user`) | Fail-closed `UserRangeValidator` wired to `memory.CheckUserRange`, `MaxIOBytes=4096`, `MaxPathBytes=256`, page-by-page `copyUserCString`, `fdMu` lock, fd reuse |
| Allocator double-free / invalid-free tracking | UNIT TESTED | `memory.FreeChecked` + `AllocatorStats` reject and count double, unaligned, and out-of-range frees |
| User/kernel address-space isolation | QEMU TESTED (`test=user`) | `NewUserAddressSpace`/`DestroyAddressSpace` clone `pdpt` leaving `pdpt[0]` strictly `U=0`; ring-3 read of `0x200000` raises `#PF`, terminates process, zero frame leaks |
| Multiboot v1 memory-map parsing | UNIT + QEMU TESTED | `InitFromMmap` marks all frames used before freeing interior `type==1` pages; reserved entries override usable ones on overlap |
| SMEP & SMAP (`CR4.SMEP`/`SMAP`, `STAC`/`CLAC`) | UNIT + QEMU TESTED (`-cpu max`) | Detected via CPUID leaf 7 (`EBX` bits 7 & 20); safe fallback on `qemu64`; `STAC`/`CLAC` bracket `copyFromUser`/`copyToUser`/`copyUserCString`; `CLAC` on trap entry |
| **External security review** | **BLOCKED** | Required before claiming production qualification for hostile/multi-tenant workloads |
| **Live VirtIO / DMA isolation / Secure Boot** | **NOT IMPLEMENTED** | Out of scope for experimental phase |

## Remaining Gate Before Enabling Ring-3 Userspace

Do **not** invoke `EnterUserMode` until:
1. User/kernel virtual address spaces are strictly separated (kernel mappings marked supervisor-only and excluded from untrusted user access).
2. `Write`, `Read`, and `Open` validate user pointer ranges, buffer lengths, page crossings, and max I/O sizes via safe copy helpers (`copyFromUser`/`copyToUser`).
3. A real static ELF64 `init` binary is loaded through `LoadELF` into its isolated PML4 and verified end-to-end in QEMU (including invalid-pointer and prohibited-syscall tests).
