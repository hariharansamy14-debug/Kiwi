# Windows entry point: builds Kiwi inside WSL2 (the toolchain is Linux-hosted).
$root = Split-Path -Parent $PSScriptRoot
wsl.exe --cd $root -e ./scripts/build.sh
