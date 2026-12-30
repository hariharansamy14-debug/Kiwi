package net

const (
	MaxPacketSize      = 2048
	EthernetHeaderSize = 14
	IPv4HeaderSize     = 20
	UDPHeaderSize      = 8
)

const (
	EtherTypeARP    uint16 = 0x0806
	EtherTypeIPv4   uint16 = 0x0800
	IPv4ProtocolUDP        = 17
)

type Packet struct {
	Data [MaxPacketSize]byte
	Size int
}

func WriteUint16(buf []byte, offset int, value uint16) bool {
	if offset < 0 || offset+2 > len(buf) {
		return false
	}
	buf[offset] = byte(value >> 8)
	buf[offset+1] = byte(value)
	return true
}

func ReadUint16(buf []byte, offset int) (uint16, bool) {
	if offset < 0 || offset+2 > len(buf) {
		return 0, false
	}
	return uint16(buf[offset])<<8 | uint16(buf[offset+1]), true
}

func WriteUint32(buf []byte, offset int, value uint32) bool {
	if offset < 0 || offset+4 > len(buf) {
		return false
	}
	buf[offset] = byte(value >> 24)
	buf[offset+1] = byte(value >> 16)
	buf[offset+2] = byte(value >> 8)
	buf[offset+3] = byte(value)
	return true
}

func ReadUint32(buf []byte, offset int) (uint32, bool) {
	if offset < 0 || offset+4 > len(buf) {
		return 0, false
	}
	return uint32(buf[offset])<<24 | uint32(buf[offset+1])<<16 |
		uint32(buf[offset+2])<<8 | uint32(buf[offset+3]), true
}
