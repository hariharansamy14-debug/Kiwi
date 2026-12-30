package net

func InternetChecksum(data []byte) uint16 {
	var sum uint32
	for i := 0; i+1 < len(data); i += 2 {
		sum += uint32(data[i])<<8 | uint32(data[i+1])
	}
	if len(data)&1 != 0 {
		sum += uint32(data[len(data)-1]) << 8
	}
	for sum>>16 != 0 {
		sum = (sum & 0xffff) + (sum >> 16)
	}
	return ^uint16(sum)
}

// ValidateIPv4UDP verifies Ethernet, IPv4, and UDP lengths and IPv4 checksum.
func ValidateIPv4UDP(packet []byte) (sourceIP [4]byte, destinationIP [4]byte, sourcePort uint16, destinationPort uint16, payload []byte, ok bool) {
	if len(packet) < EthernetHeaderSize+IPv4HeaderSize+UDPHeaderSize {
		return
	}
	if packet[12] != 0x08 || packet[13] != 0x00 {
		return
	}
	base := EthernetHeaderSize
	versionIHL := packet[base]
	if versionIHL>>4 != 4 || versionIHL&0xf < 5 {
		return
	}
	ihlen := int(versionIHL & 0xf * 4)
	if ihlen < IPv4HeaderSize || len(packet) < base+ihlen+UDPHeaderSize {
		return
	}
	if InternetChecksum(packet[base:base+ihlen]) != 0 {
		return
	}
	total, found := ReadUint16(packet, base+2)
	if !found {
		return
	}
	ipEnd := base + int(total)
	if total < uint16(ihlen+UDPHeaderSize) || ipEnd > len(packet) {
		return
	}
	if packet[base+9] != IPv4ProtocolUDP {
		return
	}
	copy(sourceIP[:], packet[base+12:base+16])
	copy(destinationIP[:], packet[base+16:base+20])

	udp := base + ihlen
	var foundPort bool
	sourcePort, foundPort = ReadUint16(packet, udp)
	if !foundPort {
		return
	}
	destinationPort, foundPort = ReadUint16(packet, udp+2)
	if !foundPort {
		return
	}
	udpLength, foundPort := ReadUint16(packet, udp+4)
	if !foundPort || udpLength < UDPHeaderSize {
		return
	}
	udpEnd := udp + int(udpLength)
	if udpEnd > ipEnd {
		return
	}
	payload = packet[udp+UDPHeaderSize : udpEnd]
	ok = true
	return
}
