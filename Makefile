# Kiwi Kernel - top-level Makefile (Linux / WSL2)
.PHONY: build run test debug clean check-neutrality

build:
	./scripts/build.sh

run: build
	./scripts/run.sh

test: build
	./scripts/check-neutrality.sh
	./scripts/test-qemu.sh

debug: build
	./scripts/debug.sh

clean:
	rm -rf build
