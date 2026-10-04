# Testing

Levels: HOST TEST, KERNEL TEST, QEMU INTEGRATION TEST, HARDWARE TEST.

Implemented now:
- `scripts/check-neutrality.sh` - repo-wide vendor/AI reference check.
- `scripts/test-qemu.sh` - boots the image, requires `KIWI: boot OK`, rejects
  `FATAL`/`PANIC`. Verified to fail on a corrupted image.

`scripts/test-qemu.sh` runs 8 cases (boot, #DE, #UD, #GP, #PF, #DF, #DF stack
range, #BP-resume). Fault cases are selected by boot command line (`test=...`).
The IST test was mutation-checked: removing IST1 from the #DF gate makes it fail.

Known gap: `test=dfstack` (RSP -> unmapped memory, then #UD) is the classic #DF
trigger but aborts QEMU 8.2.2 TCG (internal assertion in iothread locking when
a fault occurs during exception delivery). It needs a newer QEMU or KVM to
verify; it is not part of `make test`.

Not implemented yet: host unit tests, in-kernel tests, fuzzing, hardware tests.
