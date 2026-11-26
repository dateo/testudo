package discovery

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestScanTarget(t *testing.T) {
	for in, want := range map[string]string{"10.1.2.3": "10.1.2.3", "10.1.2.0/24": "10.1.2.0/24", "10.1.2.9/24": "10.1.2.0/24", " 10.0.0.0/16 ": "10.0.0.0/16", "2001:db8::/112": "2001:db8::/112"} {
		if got, err := ScanTarget(in); err != nil || got != want {
			t.Errorf("%q: %q %v", in, got, err)
		}
	}
	for _, bad := range []string{"10.0.0.0/8", "2001:db8::/64", "example.com", "10.0.0.1; rm -rf /", "-sS"} {
		if _, err := ScanTarget(bad); err == nil {
			t.Errorf("%q passed", bad)
		}
	}
}

// Profiles are fixed arguments; only checked ports come from outside.
func TestScanArgs(t *testing.T) {
	a, err := ScanArgs("ports", "22, 80,8000-8100", "10.0.0.1")
	if err != nil || !strings.Contains(strings.Join(a, " "), "-p 22,80,8000-8100 10.0.0.1") {
		t.Fatalf("%v %v", a, err)
	}
	for _, bad := range []string{"22;ls", "0", "70000", "22,--script=x"} {
		if _, err := ScanArgs("ports", bad, "10.0.0.1"); err == nil {
			t.Errorf("ports %q passed", bad)
		}
	}
	if _, err := ScanArgs("nope", "", "10.0.0.1"); err == nil {
		t.Error("an unknown profile passed")
	}
	if a, _ := ScanArgs("ping", "", "2001:db8::1"); !strings.Contains(strings.Join(a, " "), "-6") {
		t.Errorf("IPv6 without -6: %v", a)
	}
	// The networks of an interface or a zone go as targets of their own.
	if a, _ := ScanArgs("ping", "", "192.168.1.0/24 192.168.2.0/24"); a[len(a)-2] != "192.168.1.0/24" || a[len(a)-1] != "192.168.2.0/24" {
		t.Errorf("two networks: %q", a)
	}
}

func TestProgressLine(t *testing.T) {
	m := progressRe.FindStringSubmatch(`<taskprogress task="SYN Stealth Scan" time="1700000000" percent="42.17" remaining="12" etc="1700000012"/>`)
	if m == nil || m[1] != "SYN Stealth Scan" || m[2] != "42.17" || m[3] != "12" {
		t.Fatalf("%v", m)
	}
}

// A real scan of this node's loopback, where nmap is installed.
func TestRunScanLoopback(t *testing.T) {
	if !NmapAvailable() {
		t.Skip("nmap is not installed")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	hosts, err := RunScan(ctx, "ping", "", "127.0.0.1", nil)
	if err != nil || len(hosts) != 1 || hosts[0].IP != "127.0.0.1" {
		t.Fatalf("%+v %v", hosts, err)
	}
	// Stopped at once: nothing is left running.
	ctx2, cancel2 := context.WithCancel(context.Background())
	cancel2()
	if _, err := RunScan(ctx2, "quick", "", "127.0.0.0/24", nil); err == nil {
		t.Fatal("a stopped scan finished")
	}
}

// What answers on a port, when nmap found out (-sV).
func TestParseServices(t *testing.T) {
	x := `<nmaprun><host><status state="up"/><address addr="10.1.0.5" addrtype="ipv4"/>
	<ports><port protocol="tcp" portid="22"><state state="open"/><service name="ssh" product="OpenSSH" version="9.6"/></port>
	<port protocol="tcp" portid="80"><state state="open"/><service name="http"/></port></ports></host></nmaprun>`
	hosts, err := parseNmapXML([]byte(x))
	if err != nil || len(hosts) != 1 || len(hosts[0].OpenPorts) != 2 || len(hosts[0].Services) != 1 || hosts[0].Services[0] != "22/tcp ssh OpenSSH 9.6" {
		t.Fatalf("%+v %v", hosts, err)
	}
}

// The OS profile needs raw sockets: refused without them, and nmap is
// told --privileged when the daemon has the capability but is not root.
func TestScanArgsRawSockets(t *testing.T) {
	keep := RawSockets
	defer func() { RawSockets = keep }()
	for mode, want := range map[RawSocketAccess]string{RawRoot: "", RawCapability: "--privileged"} {
		RawSockets = func() RawSocketAccess { return mode }
		a, err := ScanArgs("os", "", "10.0.0.1")
		if err != nil || !strings.Contains(strings.Join(a, " "), "-O") || (want != "" && !slices.Contains(a, want)) || (want == "" && slices.Contains(a, "--privileged")) {
			t.Fatalf("mode %d: %v %v", mode, a, err)
		}
	}
	RawSockets = func() RawSocketAccess { return RawNone }
	if _, err := ScanArgs("os", "", "10.0.0.1"); !errors.Is(err, ErrNoRawSockets) {
		t.Fatalf("without raw sockets: %v", err)
	}
	if _, err := ScanArgs("quick", "", "10.0.0.1"); err != nil {
		t.Fatalf("a profile without -O needs no raw sockets: %v", err)
	}
	for _, p := range Profiles {
		if p.Intrusiveness == "" {
			t.Errorf("profile %s does not say how intrusive it is", p.Name)
		}
	}
}
