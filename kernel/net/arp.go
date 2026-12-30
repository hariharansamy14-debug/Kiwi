package net

const MaxARPEntries = 32

type MACAddress [6]byte

type ARPEntry struct {
	IP   [4]byte
	MAC  MACAddress
	Used bool
}

var arpTable [MaxARPEntries]ARPEntry

func addARP(ip [4]byte, mac MACAddress) bool {
	for i := 0; i < MaxARPEntries; i++ {
		if arpTable[i].Used && arpTable[i].IP == ip {
			arpTable[i].MAC = mac
			return true
		}
	}
	for i := 0; i < MaxARPEntries; i++ {
		if !arpTable[i].Used {
			arpTable[i] = ARPEntry{IP: ip, MAC: mac, Used: true}
			return true
		}
	}
	return false
}

func lookupARP(ip [4]byte) (MACAddress, bool) {
	for i := 0; i < MaxARPEntries; i++ {
		if arpTable[i].Used && arpTable[i].IP == ip {
			return arpTable[i].MAC, true
		}
	}
	return MACAddress{}, false
}

// ParseARP learns sender IP/MAC mappings from valid ARP Ethernet payloads.
func ParseARP(packet []byte) bool {
	if len(packet) < EthernetHeaderSize+28 {
		return false
	}
	if packet[12] != 0x08 || packet[13] != 0x06 {
		return false
	}
	base := EthernetHeaderSize
	if packet[base] != 0 || packet[base+1] != 1 { // Ethernet hardware
		return false
	}
	if packet[base+2] != 0x08 || packet[base+3] != 0x00 { // IPv4 protocol
		return false
	}
	if packet[base+4] != 6 || packet[base+5] != 4 { // fixed lengths
		return false
	}
	var ip [4]byte
	var mac MACAddress
	copy(ip[:], packet[base+14:base+18])
	copy(mac[:], packet[base+8:base+14])
	return addARP(ip, mac)
}
