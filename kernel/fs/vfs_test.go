package fs

import "testing"

func TestCreateReadAndOverwrite(t *testing.T) {
	path := []byte("/hello")
	if !CreateFile(path, []byte("hello")) {
		t.Fatal("CreateFile failed")
	}

	var dst [32]byte
	if n := ReadFile(path, dst[:]); n != 5 {
		t.Fatalf("ReadFile returned %d bytes, want 5", n)
	}
	if string(dst[:5]) != "hello" {
		t.Fatalf("ReadFile returned %q, want %q", dst[:5], "hello")
	}

	if !CreateFile(path, []byte("updated")) {
		t.Fatal("overwrite failed")
	}
	if n := ReadFile(path, dst[:]); n != 7 {
		t.Fatalf("overwrite returned %d bytes, want 7", n)
	}
}

func TestMissingAndOversizedFiles(t *testing.T) {
	missing := []byte("/missing")
	var dst [16]byte
	if n := ReadFile(missing, dst[:]); n != -1 {
		t.Fatalf("missing file returned %d, want -1", n)
	}

	path := make([]byte, 257)
	if CreateFile(path, nil) {
		t.Fatal("oversized path unexpectedly succeeded")
	}
}
