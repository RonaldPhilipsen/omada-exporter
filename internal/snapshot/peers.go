package snapshot

import "strings"

// PortKey identifies a port of a switch that is not stacked.
type PortKey struct {
	SwitchMAC string
	Number    int64
}

// Peer is the Omada device or wired client that connects to a switch port.
type Peer struct {
	MAC, Name string
}

// NewPortKey builds a key that compares MAC addresses without regard to
// letter case or separator.
func NewPortKey(switchMAC string, number int64) PortKey {
	return PortKey{SwitchMAC: normMAC(switchMAC), Number: number}
}

func normMAC(mac string) string {
	return strings.ToUpper(strings.ReplaceAll(mac, ":", "-"))
}

// PortPeers returns the peer of each switch port that has exactly one known
// peer. An Omada device with its uplink on the port wins over wired clients,
// because clients of that device can show on the same port. A port with two
// or more devices, or with no device and two or more wired clients, has no
// entry.
func (s Site) PortPeers() map[PortKey]Peer {
	type found struct {
		peer Peer
		n    int
	}
	add := func(m map[PortKey]found, k PortKey, p Peer) {
		f := m[k]
		if f.n == 0 {
			f.peer = p
		}
		f.n++
		m[k] = f
	}
	devices := map[PortKey]found{}
	for _, d := range s.Devices {
		if d.UplinkMAC != "" && d.UplinkPort != nil {
			add(devices, NewPortKey(d.UplinkMAC, *d.UplinkPort), Peer{MAC: d.MAC, Name: d.Name})
		}
	}
	clients := map[PortKey]found{}
	for _, c := range s.Clients {
		if !c.Wireless && c.SwitchMAC != "" && c.SwitchPort != nil {
			add(clients, NewPortKey(c.SwitchMAC, *c.SwitchPort), Peer{MAC: c.MAC, Name: c.Name})
		}
	}
	out := make(map[PortKey]Peer, len(devices)+len(clients))
	for k, f := range clients {
		if _, isDevicePort := devices[k]; !isDevicePort && f.n == 1 {
			out[k] = f.peer
		}
	}
	for k, f := range devices {
		if f.n == 1 {
			out[k] = f.peer
		}
	}
	return out
}
