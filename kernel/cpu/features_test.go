package cpu

import "testing"

func TestComputeCR4ProtectionBits(t *testing.T) {
	base := uint64(0x620)
	if got := ComputeCR4ProtectionBits(base, Features{}); got != base {
		t.Fatalf("unsupported features modified CR4: %#x", got)
	}
	if got := ComputeCR4ProtectionBits(base, Features{SMEP: true}); got != base|cr4SMEP {
		t.Fatalf("SMEP-only CR4=%#x, want %#x", got, base|cr4SMEP)
	}
	if got := ComputeCR4ProtectionBits(base, Features{SMAP: true}); got != base|cr4SMAP {
		t.Fatalf("SMAP-only CR4=%#x, want %#x", got, base|cr4SMAP)
	}
	if got := ComputeCR4ProtectionBits(base, Features{SMEP: true, SMAP: true}); got != base|cr4SMEP|cr4SMAP {
		t.Fatalf("SMEP+SMAP CR4=%#x, want %#x", got, base|cr4SMEP|cr4SMAP)
	}
}
