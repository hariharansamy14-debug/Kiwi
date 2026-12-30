package boot

import (
	"encoding/binary"
	"testing"
)

func buildTestELF(eType, machine, phentsize, phnum uint16, entry, phoff uint64) []byte {
	size := ELF64HeaderSize + int(phnum)*ELF64PhdrSize
	if size < ELF64HeaderSize {
		size = ELF64HeaderSize
	}
	data := make([]byte, size)
	copy(data, []byte{0x7f, 'E', 'L', 'F', 2, 1, 1})
	binary.LittleEndian.PutUint16(data[16:18], eType)
	binary.LittleEndian.PutUint16(data[18:20], machine)
	binary.LittleEndian.PutUint64(data[24:32], entry)
	binary.LittleEndian.PutUint64(data[32:40], phoff)
	binary.LittleEndian.PutUint16(data[54:56], phentsize)
	binary.LittleEndian.PutUint16(data[56:58], phnum)
	return data
}

func putPhdr(data []byte, index int, ptype, flags uint32, fileOff, vaddr, filesz, memsz uint64) {
	off := ELF64HeaderSize + index*ELF64PhdrSize
	binary.LittleEndian.PutUint32(data[off:off+4], ptype)
	binary.LittleEndian.PutUint32(data[off+4:off+8], flags)
	binary.LittleEndian.PutUint64(data[off+8:off+16], fileOff)
	binary.LittleEndian.PutUint64(data[off+16:off+24], vaddr)
	binary.LittleEndian.PutUint64(data[off+32:off+40], filesz)
	binary.LittleEndian.PutUint64(data[off+40:off+48], memsz)
}

func TestLoadELFRejectsShortAndInvalidData(t *testing.T) {
	if _, ok := LoadELF([]byte{0x7f, 'E', 'L'}); ok {
		t.Fatal("short ELF unexpectedly accepted")
	}

	invalid := make([]byte, ELF64HeaderSize)
	copy(invalid, []byte("NOTELF")[:6])
	if _, ok := LoadELF(invalid); ok {
		t.Fatal("invalid ELF magic unexpectedly accepted")
	}
}

func TestLoadELFRejectsNonX8664(t *testing.T) {
	data := buildTestELF(ETExec, 3, ELF64PhdrSize, 1, 0x40000000, ELF64HeaderSize)
	putPhdr(data, 0, PTLoad, PFRead|PFExec, 0, 0x40000000, 16, 16)
	if _, ok := ValidateELF(data); ok {
		t.Fatal("non-x86-64 ELF unexpectedly accepted")
	}
}

func TestValidateELFValidExecutable(t *testing.T) {
	data := buildTestELF(ETExec, EMX8664, ELF64PhdrSize, 1, 0x40000000, ELF64HeaderSize)
	putPhdr(data, 0, PTLoad, PFRead|PFExec, 0, 0x40000000, 64, 4096)
	info, ok := ValidateELF(data)
	if !ok {
		t.Fatal("valid static ELF64 x86_64 rejected")
	}
	if info.Entry != 0x40000000 {
		t.Fatalf("Entry=%#x, want 0x40000000", info.Entry)
	}
}

func TestValidateELFRejectsMalformedHeadersAndSegments(t *testing.T) {
	cases := []struct {
		name string
		make func() []byte
	}{
		{"ET_DYN rejected", func() []byte {
			d := buildTestELF(3, EMX8664, ELF64PhdrSize, 1, 0x40000000, ELF64HeaderSize)
			putPhdr(d, 0, PTLoad, PFRead|PFExec, 0, 0x40000000, 16, 16)
			return d
		}},
		{"wrong phentsize", func() []byte {
			d := buildTestELF(ETExec, EMX8664, ELF64PhdrSize+8, 1, 0x40000000, ELF64HeaderSize)
			putPhdr(d, 0, PTLoad, PFRead|PFExec, 0, 0x40000000, 16, 16)
			return d
		}},
		{"entry outside executable segment", func() []byte {
			d := buildTestELF(ETExec, EMX8664, ELF64PhdrSize, 1, 0x40500000, ELF64HeaderSize)
			putPhdr(d, 0, PTLoad, PFRead|PFExec, 0, 0x40000000, 16, 16)
			return d
		}},
		{"entry in non-executable segment", func() []byte {
			d := buildTestELF(ETExec, EMX8664, ELF64PhdrSize, 1, 0x40000000, ELF64HeaderSize)
			putPhdr(d, 0, PTLoad, PFRead|PFWrite, 0, 0x40000000, 16, 16)
			return d
		}},
		{"W^X segment rejected", func() []byte {
			d := buildTestELF(ETExec, EMX8664, ELF64PhdrSize, 1, 0x40000000, ELF64HeaderSize)
			putPhdr(d, 0, PTLoad, PFRead|PFWrite|PFExec, 0, 0x40000000, 16, 16)
			return d
		}},
		{"fileOffset+filesz overflow", func() []byte {
			d := buildTestELF(ETExec, EMX8664, ELF64PhdrSize, 1, 0x40000000, ELF64HeaderSize)
			putPhdr(d, 0, PTLoad, PFRead|PFExec, ^uint64(0)-4, 0x40000000, 16, 16)
			return d
		}},
		{"virtual+memsz crosses user limit", func() []byte {
			d := buildTestELF(ETExec, EMX8664, ELF64PhdrSize, 1, 0x00007ffffffff000, ELF64HeaderSize)
			putPhdr(d, 0, PTLoad, PFRead|PFExec, 0, 0x00007ffffffff000, 16, 0x2000)
			return d
		}},
		{"memsz smaller than filesz", func() []byte {
			d := buildTestELF(ETExec, EMX8664, ELF64PhdrSize, 1, 0x40000000, ELF64HeaderSize)
			putPhdr(d, 0, PTLoad, PFRead|PFExec, 0, 0x40000000, 64, 32)
			return d
		}},
		{"kernel-half virtual address rejected", func() []byte {
			d := buildTestELF(ETExec, EMX8664, ELF64PhdrSize, 1, 0xffffffff80000000, ELF64HeaderSize)
			putPhdr(d, 0, PTLoad, PFRead|PFExec, 0, 0xffffffff80000000, 16, 16)
			return d
		}},
		{"zero phnum rejected", func() []byte {
			return buildTestELF(ETExec, EMX8664, ELF64PhdrSize, 0, 0x40000000, ELF64HeaderSize)
		}},
		{"truncated phdr table rejected", func() []byte {
			d := buildTestELF(ETExec, EMX8664, ELF64PhdrSize, 2, 0x40000000, ELF64HeaderSize)
			return d[:ELF64HeaderSize+ELF64PhdrSize]
		}},
		{"kernel identity map address rejected", func() []byte {
			d := buildTestELF(ETExec, EMX8664, ELF64PhdrSize, 1, 0x40000000, ELF64HeaderSize)
			putPhdr(d, 0, PTLoad, PFRead|PFExec, 0, 0x400000, 16, 16)
			return d
		}},
		{"overlapping segments rejected", func() []byte {
			d := buildTestELF(ETExec, EMX8664, ELF64PhdrSize, 2, 0x40000000, ELF64HeaderSize)
			putPhdr(d, 0, PTLoad, PFRead|PFExec, 0, 0x40000000, 16, 0x2000)
			putPhdr(d, 1, PTLoad, PFRead|PFWrite, 0, 0x40001000, 16, 0x1000)
			return d
		}},
		{"same-page overlapping segments rejected", func() []byte {
			d := buildTestELF(ETExec, EMX8664, ELF64PhdrSize, 2, 0x40000000, ELF64HeaderSize)
			putPhdr(d, 0, PTLoad, PFRead|PFExec, 0, 0x40000000, 16, 0x100)
			putPhdr(d, 1, PTLoad, PFRead|PFWrite, 0, 0x40000200, 16, 0x100)
			return d
		}},
	}

	for _, tc := range cases {
		if _, ok := ValidateELF(tc.make()); ok {
			t.Fatalf("%s: ValidateELF unexpectedly returned true", tc.name)
		}
	}
}
