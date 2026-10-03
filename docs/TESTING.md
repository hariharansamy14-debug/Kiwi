# Testing

Levels: HOST TEST, KERNEL TEST, QEMU INTEGRATION TEST, HARDWARE TEST.

Implemented now:
- `scripts/check-neutrality.sh` - repo-wide vendor/AI reference check.
- `scripts/test-qemu.sh` - boots the image, requires `KIWI: boot OK`, rejects
  `FATAL`/`PANIC`. Verified to fail on a corrupted image.

Not implemented yet: host unit tests, in-kernel tests, fuzzing, hardware tests.
