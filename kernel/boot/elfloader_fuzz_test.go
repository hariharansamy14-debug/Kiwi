package boot

import "testing"

func FuzzValidateELF(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0x7f, 'E', 'L', 'F', 2, 1, 1})
	valid := buildTestELF(ETExec, EMX8664, ELF64PhdrSize, 1, 0x40000000, ELF64HeaderSize)
	putPhdr(valid, 0, PTLoad, PFRead|PFExec, 0, 0x40000000, 16, 4096)
	f.Add(valid)

	f.Fuzz(func(t *testing.T, data []byte) {
		info, ok := ValidateELF(data)
		if !ok {
			return
		}
		if info.Entry < minUserAddr || info.Entry >= userAddrLimit {
			t.Fatalf("accepted invalid entry %#x", info.Entry)
		}
		if info.PhEntSiz != ELF64PhdrSize || info.PhNum == 0 || info.PhNum > maxPhnum {
			t.Fatalf("accepted invalid phdr metadata: %+v", info)
		}
	})
}
