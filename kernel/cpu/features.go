package cpu

import (
	arch "kiwi/kernel/arch/x86_64"
	"kiwi/kernel/klog"
)

const (
	cr4SMEP = uint64(1 << 20)
	cr4SMAP = uint64(1 << 21)
)

// Features is the subset of CPUID-reported capabilities Kiwi cares about now.
type Features struct {
	MaxLeaf      uint32
	PAE, APIC    bool
	TSC, MSR     bool
	SSE2, FXSR   bool
	X2APIC       bool
	SMEP, SMAP   bool
	NX, LM       bool
	GB1Pages     bool
	InvariantTSC bool
}

var (
	smepEnabled bool
	smapEnabled bool
)

// Detect queries CPUID. CPUID is unprivileged and side-effect free.
func Detect() Features {
	var f Features
	max, _, _, _ := arch.Cpuid(0, 0)
	f.MaxLeaf = max
	if max >= 1 {
		_, _, c, d := arch.Cpuid(1, 0)
		f.TSC = d&(1<<4) != 0
		f.MSR = d&(1<<5) != 0
		f.PAE = d&(1<<6) != 0
		f.APIC = d&(1<<9) != 0
		f.FXSR = d&(1<<24) != 0
		f.SSE2 = d&(1<<26) != 0
		f.X2APIC = c&(1<<21) != 0
	}
	if max >= 7 {
		_, b, _, _ := arch.Cpuid(7, 0)
		f.SMEP = b&(1<<7) != 0
		f.SMAP = b&(1<<20) != 0
	}
	emax, _, _, _ := arch.Cpuid(0x80000000, 0)
	if emax >= 0x80000001 {
		_, _, _, d := arch.Cpuid(0x80000001, 0)
		f.NX = d&(1<<20) != 0
		f.GB1Pages = d&(1<<26) != 0
		f.LM = d&(1<<29) != 0
	}
	if emax >= 0x80000007 {
		_, _, _, d := arch.Cpuid(0x80000007, 0)
		f.InvariantTSC = d&(1<<8) != 0
	}
	return f
}

// ComputeCR4ProtectionBits returns the desired CR4 value with SMEP/SMAP bits
// set strictly for supported features. Pure helper for host unit testing.
func ComputeCR4ProtectionBits(current uint64, f Features) uint64 {
	next := current
	if f.SMEP {
		next |= cr4SMEP
	}
	if f.SMAP {
		next |= cr4SMAP
	}
	return next
}

// EnableProtections enables CR4.SMEP and CR4.SMAP only when CPUID reports them.
// Returns whether each bit was confirmed set after reading CR4 back.
func EnableProtections(f Features) (smep, smap bool) {
	smepEnabled = false
	smapEnabled = false
	if !f.SMEP && !f.SMAP {
		return false, false
	}
	cur := arch.ReadCR4()
	want := ComputeCR4ProtectionBits(cur, f)
	if want != cur {
		arch.WriteCR4(want)
		cur = arch.ReadCR4()
	}
	smepEnabled = f.SMEP && (cur&cr4SMEP) != 0
	smapEnabled = f.SMAP && (cur&cr4SMAP) != 0
	return smepEnabled, smapEnabled
}

// SMEPEnabled reports whether CR4.SMEP is currently enabled.
func SMEPEnabled() bool { return smepEnabled }

// SMAPEnabled reports whether CR4.SMAP is currently enabled.
func SMAPEnabled() bool { return smapEnabled }

func flag(name string, on bool) {
	if on {
		klog.Char(' ')
		klog.Print(name)
	}
}

// Report logs the vendor string and detected features.
func Report(f Features) {
	_, b, c, d := arch.Cpuid(0, 0)
	klog.Print("cpu: vendor=")
	for _, w := range [3]uint32{b, d, c} { // vendor order is EBX, EDX, ECX
		for i := uint(0); i < 4; i++ {
			klog.Char(byte(w >> (8 * i)))
		}
	}
	klog.Print(" maxleaf=")
	klog.Dec(uint64(f.MaxLeaf))
	klog.Print("\ncpu: features:")
	flag("pae", f.PAE)
	flag("apic", f.APIC)
	flag("x2apic", f.X2APIC)
	flag("tsc", f.TSC)
	flag("invariant-tsc", f.InvariantTSC)
	flag("msr", f.MSR)
	flag("fxsr", f.FXSR)
	flag("sse2", f.SSE2)
	flag("smep", f.SMEP)
	flag("smap", f.SMAP)
	flag("nx", f.NX)
	flag("lm", f.LM)
	flag("1gb-pages", f.GB1Pages)
	klog.Print("\n")
}
