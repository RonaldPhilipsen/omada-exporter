package snapshot

import "testing"

func p64(v int64) *int64 { return &v }

func TestPortPeers(t *testing.T) {
	s := Site{
		Devices: []Device{
			{MAC: "AP-1", Name: "ap1", UplinkMAC: "aa:bb", UplinkPort: p64(1)},
			// Two devices on port 2: no peer.
			{MAC: "AP-2", Name: "ap2", UplinkMAC: "AA-BB", UplinkPort: p64(2)},
			{MAC: "AP-3", Name: "ap3", UplinkMAC: "AA-BB", UplinkPort: p64(2)},
			// No uplink port: ignored.
			{MAC: "SW", Name: "sw", UplinkMAC: "AA-BB"},
		},
		Clients: []Client{
			// A client behind ap1 does not replace the device.
			{MAC: "C0", Name: "behind-ap", SwitchMAC: "AA-BB", SwitchPort: p64(1)},
			{MAC: "C1", Name: "camera", SwitchMAC: "AA-BB", SwitchPort: p64(3)},
			// Two clients on port 4: no peer.
			{MAC: "C2", Name: "a", SwitchMAC: "AA-BB", SwitchPort: p64(4)},
			{MAC: "C3", Name: "b", SwitchMAC: "AA-BB", SwitchPort: p64(4)},
			// Wireless and incomplete clients: ignored.
			{MAC: "C4", Name: "phone", Wireless: true, SwitchMAC: "AA-BB", SwitchPort: p64(5)},
			{MAC: "C5", Name: "gw-client", SwitchPort: p64(6)},
			{MAC: "C6", Name: "no-port", SwitchMAC: "AA-BB"},
			// The same port number on another switch is a different port.
			{MAC: "C7", Name: "other", SwitchMAC: "CC-DD", SwitchPort: p64(3)},
		},
	}
	want := map[PortKey]Peer{
		{"AA-BB", 1}: {MAC: "AP-1", Name: "ap1"},
		{"AA-BB", 3}: {MAC: "C1", Name: "camera"},
		{"CC-DD", 3}: {MAC: "C7", Name: "other"},
	}
	got := s.PortPeers()
	if len(got) != len(want) {
		t.Errorf("peers = %v, want %v", got, want)
	}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("peer %v = %v, want %v", k, got[k], w)
		}
	}
}

func TestNewPortKeyNormalizesMAC(t *testing.T) {
	if NewPortKey("aa:bb:cc", 1) != NewPortKey("AA-BB-CC", 1) {
		t.Error("MAC formats do not compare equal")
	}
}
