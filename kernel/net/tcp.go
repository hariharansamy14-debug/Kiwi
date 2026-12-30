package net

const (
	TCPHeaderSize = 20
	TCPClosed     = iota
	TCPListen
	TCPEstablished
	TCPFinWait
)

const (
	TCPFlagFIN = 0x01
	TCPFlagACK = 0x10
	TCPFlagSYN = 0x02
	TCPFlagRST = 0x04
)

type TCPConnection struct {
	LocalIP     [4]byte
	RemoteIP    [4]byte
	LocalPort   uint16
	RemotePort  uint16
	State       uint8
	SendNext    uint32
	ReceiveNext uint32
}

const MaxTCPConnections = 16

var tcpConnections [MaxTCPConnections]TCPConnection

func ListenTCP(ip [4]byte, port uint16) bool {
	for i := 0; i < MaxTCPConnections; i++ {
		if tcpConnections[i].State != TCPClosed && tcpConnections[i].LocalIP == ip && tcpConnections[i].LocalPort == port {
			return false
		}
	}
	for i := 0; i < MaxTCPConnections; i++ {
		if tcpConnections[i].State == TCPClosed {
			tcpConnections[i] = TCPConnection{LocalIP: ip, LocalPort: port, State: TCPListen}
			return true
		}
	}
	return false
}

// ParseTCP validates Ethernet, IPv4 (including IHL bounds and header checksum),
// and TCP header bounds before slicing the payload.
func ParseTCP(packet []byte) (sourceIP [4]byte, destinationIP [4]byte, sourcePort uint16,
	destinationPort uint16, sequence uint32, acknowledgement uint32, flags byte, payload []byte, ok bool) {
	if len(packet) < EthernetHeaderSize+IPv4HeaderSize+TCPHeaderSize {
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
	ihlen := int(versionIHL&0xf) * 4
	if ihlen < IPv4HeaderSize || len(packet)-base < ihlen+TCPHeaderSize {
		return
	}
	if InternetChecksum(packet[base:base+ihlen]) != 0 {
		return
	}
	if packet[base+9] != 6 {
		return
	}
	ipTotal, found := ReadUint16(packet, base+2)
	if !found || int(ipTotal) < ihlen+TCPHeaderSize || int(ipTotal) > len(packet)-base {
		return
	}
	packetEnd := base + int(ipTotal)

	copy(sourceIP[:], packet[base+12:base+16])
	copy(destinationIP[:], packet[base+16:base+20])

	tcp := base + ihlen
	sourcePort, found = ReadUint16(packet, tcp)
	if !found {
		return
	}
	destinationPort, found = ReadUint16(packet, tcp+2)
	if !found {
		return
	}
	sequence, found = ReadUint32(packet, tcp+4)
	if !found {
		return
	}
	acknowledgement, found = ReadUint32(packet, tcp+8)
	if !found {
		return
	}
	headerLength := int(packet[tcp+12]>>4) * 4
	if headerLength < TCPHeaderSize || packetEnd-tcp < headerLength {
		return
	}
	flags = packet[tcp+13]
	payload = packet[tcp+headerLength : packetEnd]
	ok = true
	return
}
