package virtio

import "testing"

func TestVirtIOResetAndStatus(t *testing.T) {
	if !Reset(0x0a000000) {
		t.Fatal("Reset failed")
	}
	SetStatus(StatusACK)
	if GetStatus() != StatusACK {
		t.Fatalf("status=%d, want %d", GetStatus(), StatusACK)
	}
	MarkInitialized()
	if !IsInitialized() {
		t.Fatal("device not initialized")
	}
}

func TestVirtIORejectsZeroBase(t *testing.T) {
	if Reset(0) {
		t.Fatal("zero MMIO base unexpectedly accepted")
	}
}
