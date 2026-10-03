# Boot flow

1. **Loader.** QEMU's `-kernel` loader recognises the Multiboot v1 header at the
   start of `kiwi.bin`. Because bit 16 of the header flags is set, the header
   carries explicit load/entry addresses, so the image can be a flat binary
   (QEMU only loads 32-bit ELF directly, and Kiwi's Go image is 64-bit).
   It loads the file at 0x100000 and enters `_start` in 32-bit protected mode,
   paging off, EAX=0x2BADB002, EBX=info pointer.
2. **`boot.S`.** Builds PML4/PDPT/PD mapping the first 1 GiB with 2 MiB pages
   (identity), sets CR4.PAE/OSFXSR/OSXMMEXCPT, CR3, EFER.LME, CR0.PG (SSE is
   enabled because Go emits SSE instructions), loads a GDT, far-jumps to 64-bit
   code, zeroes the Go image BSS, jumps to the Go entry with RDI=magic, RSI=info.
3. **`rt0.s` (`_rt0_kiwi`).** Stores the boot arguments, installs a fake TLS slot
   (FS base) holding `&g0`, sets SP to a 64 KiB static stack, R14=&g0, X15=0
   (what Go's internal ABI expects), calls `runtime.kiwiStart`.
4. **`kiwiStart`** calls `main.main`. If it returns, the runtime reports a fatal
   error on COM1 and halts.

## Image layout (`build/kiwi.bin`)

    0x100000  boot stub (+ page tables, boot stack as zero bytes)
    0x200000  flat Go image (.text .rodata .gopclntab .noptrdata); BSS follows
              in memory only, zeroed by the stub

The build script reads the entry point, load address, and BSS bounds from the
linked Go ELF and passes them to the assembler/linker, so nothing is hard-coded
twice.
