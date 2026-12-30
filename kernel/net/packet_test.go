package net

import "testing"

func TestUint16AndUint32Helpers(t *testing.T) {
	buf := make([]byte, 8)
	if !WriteUint16(buf, 0, 0x1234) || !WriteUint32(buf, 2, 0x89abcdef) {
		t.Fatal("write helper failed")
	}
	v16, ok := ReadUint16(buf, 0)
	if !ok || v16 != 0x1234 {
		t.Fatalf("ReadUint16=%#x, ok=%v", v16, ok)
	}
	v32, ok := ReadUint32(buf, 2)
	if !ok || v32 != 0x89abcdef {
		t.Fatalf("ReadUint32=%#x, ok=%v", v32, ok)
	}
}

func TestInternetChecksum(t *testing.T) {
	packet := []byte{0x45, 0, 0, 0, 0, 0, 0, 0, 64, 17, 0, 0, 10, 0, 0, 1, 10, 0, 0, 2}
	checksum := InternetChecksum(packet)
	WriteUint16(packet, 10, checksum)
	if got := InternetChecksum(packet); got != 0 {
		t.Fatalf("checksum validation=%#04x, want 0", got)
	}
}

func TestARPTableAddLookup(t *testing.T) {
	var ip [4]byte = [4]byte{10, 0, 0, 2}
	var mac MACAddress = MACAddress{0x52, 0x54, 0, 0, 0, 1}
	if !addARP(ip, mac) {
		t.Fatal("addARP failed")
	}
	got, ok := lookupARP(ip)
	if !ok || got != mac {
		t.Fatalf("lookupARP=%v, %v", got, ok)
	}
}

func TestUDPBindReceiveAndRead(t *testing.T) {
	for i := range udpEndpoints {
		udpEndpoints[i] = UDPEndpoint{}
	}
	srcIP := [4]byte{10, 0, 0, 1}
	dstIP := [4]byte{10, 0, 0, 2}
	if !BindUDP(dstIP, 4321) {
		t.Fatal("BindUDP failed")
	}

	mac := MACAddress{0x52, 0x54, 0, 0, 0, 2}
	wrongFrame, ok := BuildUDPFrame(mac, srcIP, [4]byte{10, 0, 0, 9}, 4000, 4321, []byte("nope"))
	if !ok {
		t.Fatal("BuildUDPFrame failed")
	}
	if ReceiveUDP(wrongFrame) {
		t.Fatal("ReceiveUDP delivered packet to wrong destination IP")
	}

	frame, ok := BuildUDPFrame(mac, srcIP, dstIP, 4000, 4321, []byte("ping"))
	if !ok {
		t.Fatal("BuildUDPFrame failed")
	}
	if !ReceiveUDP(frame) {
		t.Fatal("ReceiveUDP failed")
	}
	datagram, ok := ReadUDP(dstIP, 4321)
	if !ok || datagram.Length != 4 || string(datagram.Payload[:4]) != "ping" {
		t.Fatalf("ReadUDP=%+v, ok=%v", datagram, ok)
	}

	// Wildcard 0.0.0.0 binding accepts matching destination port on any IP.
	if !BindUDP([4]byte{}, 5555) {
		t.Fatal("wildcard BindUDP failed")
	}
	wildFrame, ok := BuildUDPFrame(mac, srcIP, [4]byte{192, 0, 2, 10}, 4000, 5555, []byte("wild"))
	if !ok || !ReceiveUDP(wildFrame) {
		t.Fatal("wildcard ReceiveUDP failed")
	}
}

func buildValidTCPFrame(ihlWords byte, payload []byte) []byte {
	ihlen := int(ihlWords) * 4
	totalLen := EthernetHeaderSize + ihlen + TCPHeaderSize + len(payload)
	pkt := make([]byte, totalLen)
	WriteUint16(pkt, 12, EtherTypeIPv4)
	base := EthernetHeaderSize
	pkt[base] = 0x40 | ihlWords
	ipTotal := uint16(ihlen + TCPHeaderSize + len(payload))
	WriteUint16(pkt, base+2, ipTotal)
	pkt[base+8] = 64
	pkt[base+9] = 6
	copy(pkt[base+12:base+16], []byte{10, 0, 0, 1})
	copy(pkt[base+16:base+20], []byte{10, 0, 0, 2})
	WriteUint16(pkt, base+10, InternetChecksum(pkt[base:base+ihlen]))

	tcp := base + ihlen
	WriteUint16(pkt, tcp, 12345)
	WriteUint16(pkt, tcp+2, 80)
	WriteUint32(pkt, tcp+4, 100)
	WriteUint32(pkt, tcp+8, 200)
	pkt[tcp+12] = 5 << 4 // 20-byte TCP header
	pkt[tcp+13] = TCPFlagSYN | TCPFlagACK
	copy(pkt[tcp+TCPHeaderSize:], payload)
	return pkt
}

func TestParseTCPValidation(t *testing.T) {
	pkt := buildValidTCPFrame(5, []byte("hi"))
	_, _, sp, dp, seq, ack, flags, payload, ok := ParseTCP(pkt)
	if !ok || sp != 12345 || dp != 80 || seq != 100 || ack != 200 ||
		flags != (TCPFlagSYN|TCPFlagACK) || string(payload) != "hi" {
		t.Fatalf("ParseTCP valid failed: ok=%v sp=%d dp=%d seq=%d ack=%d flags=%#x payload=%q",
			ok, sp, dp, seq, ack, flags, string(payload))
	}

	// Corrupt IPv4 header checksum.
	badCsum := append([]byte(nil), pkt...)
	badCsum[EthernetHeaderSize+10] ^= 0xFF
	if _, _, _, _, _, _, _, _, ok := ParseTCP(badCsum); ok {
		t.Fatal("ParseTCP accepted invalid IPv4 checksum")
	}

	// Truncated packet when IPv4 options expand IHL beyond minimum (regression for tcp+12 panic).
	shortOpt := make([]byte, EthernetHeaderSize+20+TCPHeaderSize)
	WriteUint16(shortOpt, 12, EtherTypeIPv4)
	shortOpt[EthernetHeaderSize] = 0x46 // IHL=6 (24 bytes), total header needs 14+24+20=58 > 54
	shortOpt[EthernetHeaderSize+9] = 6
	if _, _, _, _, _, _, _, _, ok := ParseTCP(shortOpt); ok {
		t.Fatal("ParseTCP accepted truncated IPv4-options packet")
	}

	// Invalid TCP data offset (< 5 words).
	badOff := append([]byte(nil), pkt...)
	badOff[EthernetHeaderSize+20+12] = 4 << 4
	if _, _, _, _, _, _, _, _, ok := ParseTCP(badOff); ok {
		t.Fatal("ParseTCP accepted invalid TCP header length")
	}

	// TCP data offset exceeding IPv4 total length.
	overOff := append([]byte(nil), pkt...)
	overOff[EthernetHeaderSize+20+12] = 15 << 4
	if _, _, _, _, _, _, _, _, ok := ParseTCP(overOff); ok {
		t.Fatal("ParseTCP accepted TCP data offset past IP packet end")
	}

	// Valid IPv4 options (IHL=6).
	optPkt := buildValidTCPFrame(6, []byte("ok"))
	if _, _, _, _, _, _, _, payload, ok := ParseTCP(optPkt); !ok || string(payload) != "ok" {
		t.Fatalf("ParseTCP rejected valid IPv4-options TCP packet: ok=%v payload=%q", ok, string(payload))
	}
}
