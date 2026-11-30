package config

import "testing"

func TestParseFactoryNetwork(t *testing.T) {
	f, err := ParseFactoryNetwork("wan=port1, lan=port2, lan-address=192.168.1.1/24")
	if err != nil || f.WAN != "port1" || f.LAN != "port2" || f.LANAddress.String() != "192.168.1.1/24" {
		t.Fatalf("%+v %v", f, err)
	}
	if from, to := f.Pool(); from.String() != "192.168.1.100" || to.String() != "192.168.1.199" {
		t.Fatalf("pool %s-%s", from, to)
	}
	if f, err := ParseFactoryNetwork("  "); f != nil || err != nil {
		t.Fatalf("empty: %+v %v", f, err)
	}
	for _, bad := range []string{
		"wan=port1,lan=port1,lan-address=192.168.1.1/24", // one device
		"wan=port1,lan=port2",                            // no address
		"wan=port1,lan=port2,lan-address=192.168.1.1",    // no prefix
		"wan=port1,lan=port2,lan-address=192.168.1.1/28", // too small for the pool
		"wan=port1,lan=port2,lan-address=192.168.1.150/24",
		"wan=port1,lan=port2,lan-address=192.168.1.0/24",
		"wan=port1,lan=port2,lan-address=192.168.1.255/24",
		"wan=port1,lan=port2,lan-address=fd00::1/64",
		"wan=port1,lan=a-device-name-too-long,lan-address=192.168.1.1/24",
		"wan=port1,lan=port2,lan-address=192.168.1.1/24,mtu=1500",
		"wan:port1",
	} {
		if f, err := ParseFactoryNetwork(bad); err == nil {
			t.Errorf("%q: accepted as %+v", bad, f)
		}
	}
	// A host address ending in .0 is fine in a larger network.
	if _, err := ParseFactoryNetwork("wan=port1,lan=port2,lan-address=10.0.1.0/16"); err != nil {
		t.Fatal(err)
	}
}
