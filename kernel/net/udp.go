package net

const (
	MaxUDPEndpoints = 16
	MaxUDPDatagram  = 1472
)

type UDPDatagram struct {
	SourceIP        [4]byte
	SourcePort      uint16
	DestinationPort uint16
	Payload         [MaxUDPDatagram]byte
	Length          int
}

type UDPEndpoint struct {
	IP    [4]byte
	Port  uint16
	Used  bool
	Queue [32]UDPDatagram
	Head  int
	Tail  int
	Count int
}

var udpEndpoints [MaxUDPEndpoints]UDPEndpoint

func BindUDP(ip [4]byte, port uint16) bool {
	for i := 0; i < MaxUDPEndpoints; i++ {
		if udpEndpoints[i].Used && udpEndpoints[i].IP == ip && udpEndpoints[i].Port == port {
			return false
		}
	}
	for i := 0; i < MaxUDPEndpoints; i++ {
		if !udpEndpoints[i].Used {
			udpEndpoints[i] = UDPEndpoint{IP: ip, Port: port, Used: true}
			return true
		}
	}
	return false
}

func UnbindUDP(ip [4]byte, port uint16) bool {
	for i := 0; i < MaxUDPEndpoints; i++ {
		if udpEndpoints[i].Used && udpEndpoints[i].IP == ip && udpEndpoints[i].Port == port {
			udpEndpoints[i] = UDPEndpoint{}
			return true
		}
	}
	return false
}

func ReceiveUDP(packet Packet) bool {
	if packet.Size < 0 || packet.Size > len(packet.Data) {
		return false
	}
	sourceIP, destinationIP, sourcePort, destinationPort, payload, ok := ValidateIPv4UDP(packet.Data[:packet.Size])
	if !ok || len(payload) > MaxUDPDatagram {
		return false
	}
	var wildcard [4]byte
	for i := 0; i < MaxUDPEndpoints; i++ {
		endpoint := &udpEndpoints[i]
		if !endpoint.Used || endpoint.Port != destinationPort {
			continue
		}
		if endpoint.IP != wildcard && endpoint.IP != destinationIP {
			continue
		}
		if endpoint.Count >= len(endpoint.Queue) {
			return false
		}
		datagram := &endpoint.Queue[endpoint.Tail]
		*datagram = UDPDatagram{SourceIP: sourceIP, SourcePort: sourcePort, DestinationPort: destinationPort, Length: len(payload)}
		copy(datagram.Payload[:], payload)
		endpoint.Tail = (endpoint.Tail + 1) % len(endpoint.Queue)
		endpoint.Count++
		return true
	}
	return false
}

func ReadUDP(ip [4]byte, port uint16) (UDPDatagram, bool) {
	for i := 0; i < MaxUDPEndpoints; i++ {
		endpoint := &udpEndpoints[i]
		if !endpoint.Used || endpoint.IP != ip || endpoint.Port != port || endpoint.Count == 0 {
			continue
		}
		datagram := endpoint.Queue[endpoint.Head]
		endpoint.Head = (endpoint.Head + 1) % len(endpoint.Queue)
		endpoint.Count--
		return datagram, true
	}
	return UDPDatagram{}, false
}

func BuildUDPFrame(destinationMAC MACAddress, sourceIP [4]byte, destinationIP [4]byte,
	sourcePort uint16, destinationPort uint16, payload []byte) (Packet, bool) {
	if len(payload) > MaxUDPDatagram {
		return Packet{}, false
	}
	totalSize := EthernetHeaderSize + IPv4HeaderSize + UDPHeaderSize + len(payload)
	if totalSize > MaxPacketSize {
		return Packet{}, false
	}
	var frame Packet
	packet := frame.Data[:totalSize]
	for i := 0; i < 6; i++ {
		packet[i] = destinationMAC[i]
		packet[6+i] = 0
	}
	WriteUint16(packet, 12, EtherTypeIPv4)

	base := EthernetHeaderSize
	packet[base] = 0x45
	packet[base+1] = 0
	udpLength := uint16(UDPHeaderSize + len(payload))
	ipLength := uint16(IPv4HeaderSize + udpLength)
	WriteUint16(packet, base+2, ipLength)
	packet[base+8] = 64
	packet[base+9] = IPv4ProtocolUDP
	copy(packet[base+12:base+16], sourceIP[:])
	copy(packet[base+16:base+20], destinationIP[:])
	packetChecksum := InternetChecksum(packet[base : base+IPv4HeaderSize])
	WriteUint16(packet, base+10, packetChecksum)

	udp := base + IPv4HeaderSize
	WriteUint16(packet, udp, sourcePort)
	WriteUint16(packet, udp+2, destinationPort)
	WriteUint16(packet, udp+4, udpLength)
	WriteUint16(packet, udp+6, 0)
	copy(packet[udp+UDPHeaderSize:], payload)
	frame.Size = totalSize
	return frame, true
}
