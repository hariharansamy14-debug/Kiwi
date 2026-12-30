package net

import "testing"

func FuzzParseTCP(f *testing.F) {
	f.Add([]byte{})
	f.Add(buildValidTCPFrame(5, []byte("hello")))
	f.Add(buildValidTCPFrame(6, []byte("opt")))
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _, _, _, _, _, _, payload, ok := ParseTCP(data)
		if !ok {
			return
		}
		if len(payload) > len(data) {
			t.Fatalf("payload len %d exceeds input len %d", len(payload), len(data))
		}
	})
}

func FuzzValidateIPv4UDP(f *testing.F) {
	f.Add([]byte{})
	frame, ok := BuildUDPFrame(MACAddress{1, 2, 3, 4, 5, 6}, [4]byte{10, 0, 0, 1}, [4]byte{10, 0, 0, 2}, 4000, 5000, []byte("udp"))
	if ok {
		f.Add(frame.Data[:frame.Size])
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _, _, _, payload, ok := ValidateIPv4UDP(data)
		if !ok {
			return
		}
		if len(payload) > len(data) {
			t.Fatalf("UDP payload len %d exceeds input len %d", len(payload), len(data))
		}
	})
}
