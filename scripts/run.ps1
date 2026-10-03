# Runs the built image with Windows-native QEMU (qemu-system-x86_64.exe on PATH).
# Build first with scripts\build.ps1. NOT YET VERIFIED on Windows.
$root = Split-Path -Parent $PSScriptRoot
& qemu-system-x86_64.exe -m 128M -kernel "$root\build\kiwi.bin" -serial stdio -no-reboot `
    -device isa-debug-exit,iobase=0xf4,iosize=0x04
