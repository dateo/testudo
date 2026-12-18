package netops

import "testing"

func TestFabricProbeCheck(t *testing.T) {
	ok := FabricProbe{Device: "tm03c0s0", SrcPort: 52003, Dst: "100.64.1.1:51999", Nonce: "0123456789abcdef0123456789abcdef"}
	if err := ok.Check(); err != nil {
		t.Fatalf("a valid probe: %v", err)
	}
	if got := string(ok.Payload()); got != "testudo-probe/1 0123456789abcdef0123456789abcdef" {
		t.Errorf("payload %q", got)
	}
	for name, edit := range map[string]func(*FabricProbe){
		"not a fabric device": func(p *FabricProbe) { p.Device = "wg0" },
		"privileged source":   func(p *FabricProbe) { p.SrcPort = 53 },
		"IPv6 destination":    func(p *FabricProbe) { p.Dst = "[2001:db8::1]:51999" },
		"destination port":    func(p *FabricProbe) { p.Dst = "100.64.1.1:22" },
		"multicast":           func(p *FabricProbe) { p.Dst = "239.1.1.1:51999" },
		"no port":             func(p *FabricProbe) { p.Dst = "100.64.1.1" },
		"nonce with text":     func(p *FabricProbe) { p.Nonce = "hello hello hello hello hello hel" },
		"short nonce":         func(p *FabricProbe) { p.Nonce = "abcd" },
	} {
		p := ok
		edit(&p)
		if p.Check() == nil {
			t.Errorf("%s: accepted %+v", name, p)
		}
	}
}

func TestFabricEndpointCheck(t *testing.T) {
	if err := (FabricEndpoint{Device: "tm03c0s0", Endpoint: "100.64.3.1:40000"}).Check(); err != nil {
		t.Fatal(err)
	}
	for _, f := range []FabricEndpoint{
		{Device: "wg0", Endpoint: "100.64.3.1:40000"},
		{Device: "tm03c0s0", Endpoint: "100.64.3.1"},
		{Device: "tm03c0s0", Endpoint: "[2001:db8::1]:40000"},
		{Device: "tm03c0s0", Endpoint: "0.0.0.0:40000"},
	} {
		if f.Check() == nil {
			t.Errorf("accepted %+v", f)
		}
	}
}
