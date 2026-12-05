package v3

import (
	"flag"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dateo/testudo/internal/radrender"
)

var update = flag.Bool("update", false, "rewrite the golden files in testdata")

// The certificates here are placeholders: the golden files pin the text,
// scripts/freeradius/check-config.sh loads real ones into radiusd -XC.
const (
	pemServer = "-----BEGIN CERTIFICATE-----\nSERVER\n-----END CERTIFICATE-----\n"
	pemKey    = "-----BEGIN PRIVATE KEY-----\nKEY\n-----END PRIVATE KEY-----\n"
	pemCA     = "-----BEGIN CERTIFICATE-----\nCA\n-----END CERTIFICATE-----\n"
	pemCRL    = "-----BEGIN X509 CRL-----\nCRL\n-----END X509 CRL-----\n"
)

func vlanAttrs(vid string) []radrender.Attr {
	return []radrender.Attr{{Name: "Tunnel-Type", Value: "VLAN"}, {Name: "Tunnel-Medium-Type", Value: "IEEE-802"}, {Name: "Tunnel-Private-Group-Id", Value: vid}}
}

func base() radrender.Input {
	return radrender.Input{
		Prefix: "/usr/lib/testudo/freeradius", ConfDir: "/var/lib/testudo-radius/conf-0123456789abcdef",
		StateDir: "/var/lib/testudo-radius/state", LogDir: "/var/log/testudo-radius",
		Decision: "/var/lib/testudo-radius/decide.sock", FailMode: radrender.FailDefaults,
	}
}

// Cases are the inputs whose output is pinned under testdata/<name>.
func cases() map[string]radrender.Input {
	out := map[string]radrender.Input{}

	// MAB only, one generic switch, reject when Testudo cannot decide.
	mab := base()
	mab.FailMode = radrender.FailReject
	mab.Methods = radrender.Methods{MAB: true}
	mab.Clients = []radrender.Client{{Name: "sw-lab-01", Prefixes: []netip.Prefix{netip.MustParsePrefix("10.66.20.2/32")}, Secret: "lab-secret-1", Vendor: "generic"}}
	out["mab-reject"] = mab

	// Everything: three vendors, an access point, an accounting-only VPN
	// concentrator, every method, RadSec, the fallback table, on the HA
	// pair's shared address.
	full := base()
	full.Listen = []string{"10.66.1.18"}
	full.ExtraAcctPorts = []int{1646}
	full.RadSecPort = 2083
	full.Methods = radrender.Methods{EAPTLS: true, PEAP: true, TTLS: true, MAB: true}
	full.TLS = radrender.TLS{ServerChainPEM: pemServer, ServerKeyPEM: pemKey, MinVersion: "1.2", OCSP: true,
		Authorities: []radrender.Authority{{Name: "testudo-nac", ChainPEM: pemCA, CRLPEM: pemCRL}, {Name: "dc1", ChainPEM: pemCA, CRLPEM: pemCRL}}}
	full.Clients = []radrender.Client{
		{Name: "sw-exos", Prefixes: []netip.Prefix{netip.MustParsePrefix("10.66.20.11/32")}, Secret: "exos-secret", Vendor: "exos"},
		{Name: "sw-voss", Prefixes: []netip.Prefix{netip.MustParsePrefix("10.66.20.12/32"), netip.MustParsePrefix("fd00:66:20::12/128")}, Secret: `vo"ss\secret`, Vendor: "voss"},
		{Name: "chr", Prefixes: []netip.Prefix{netip.MustParsePrefix("10.66.20.13/32")}, Secret: "routeros-secret", Vendor: "routeros", RadSec: true},
		{Name: "ap-hostapd", Prefixes: []netip.Prefix{netip.MustParsePrefix("10.66.21.0/28")}, Secret: "hostapd-secret", Vendor: "hostapd"},
		{Name: "vpn-conc", Prefixes: []netip.Prefix{netip.MustParsePrefix("10.66.30.0/24")}, Secret: "vpn-accounting", Vendor: "generic", AccountingOnly: true},
	}
	corp := &radrender.Reply{Role: "Corporate", PerClient: map[string][]radrender.Attr{
		"sw-exos": {{Name: "Extreme-Netlogin-Vlan", Value: "clients"}}, "sw-voss": vlanAttrs("20"), "chr": vlanAttrs("20"), "ap-hostapd": vlanAttrs("21")}}
	reg := &radrender.Reply{Role: "Registration", PerClient: map[string][]radrender.Attr{"sw-voss": vlanAttrs("900"), "chr": vlanAttrs("900"), "sw-exos": {{Name: "Extreme-Netlogin-Vlan", Value: "registration"}}}}
	quar := &radrender.Reply{Role: "Quarantine", PerClient: map[string][]radrender.Attr{"sw-voss": vlanAttrs("999"), "chr": vlanAttrs("999"), "sw-exos": {{Name: "Extreme-Netlogin-Vlan", Value: "quarantine"}}}}
	full.Fallback = radrender.Fallback{
		Quarantined: []string{"B8:27:EB:44:10:C2", "00:1b:4f:00:00:01"}, Quarantine: quar, Registration: reg,
		Scopes: []radrender.FallbackScope{
			{Name: "Building B, floor 3", Clients: []string{"sw-voss"}, Ports: []string{"1/3", "1/4"}, Mode: "monitor", Default: corp},
			{Name: "Lab switch", Clients: []string{"chr"}, Mode: "off"},
			{Name: "Corp Wi-Fi", SSID: "Corp (5 GHz)", Mode: "enforce", Default: corp},
			{Name: "Clients zone", Zone: true, Mode: "monitor", Default: corp},
			{Name: "Frankfurt", Mode: "enforce", Default: corp},
		},
		ZonePorts: map[string]string{"sw-exos|1:7": "Clients zone", "sw-voss|1/9": "Clients zone", "sw-voss|Port 1/9": "Clients zone"},
	}
	out["full-defaults"] = full

	// No answer: the switches use their own critical VLAN.
	na := full
	na.FailMode = radrender.FailNoAnswer
	na.Methods = radrender.Methods{EAPTLS: true, MAB: true}
	na.RadSecPort = 0
	out["eaptls-noanswer"] = na

	// Passwords only (EAP-TTLS, the node's Wi-Fi): no authority to trust,
	// so no ca_file, which FreeRADIUS refuses empty.
	tt := na
	tt.Methods = radrender.Methods{TTLS: true}
	tt.TLS.Authorities = nil
	tt.Clients = nil
	for _, c := range na.Clients {
		if !c.RadSec {
			tt.Clients = append(tt.Clients, c)
		}
	}
	out["ttls-only"] = tt
	return out
}

func TestGolden(t *testing.T) {
	for cname, in := range cases() {
		files, err := New().Render(in)
		if err != nil {
			t.Fatalf("%s: %v", cname, err)
		}
		dir := filepath.Join("testdata", cname)
		if *update {
			os.RemoveAll(dir)
			for _, p := range files.Paths() {
				path := filepath.Join(dir, p)
				os.MkdirAll(filepath.Dir(path), 0o755)
				if err := os.WriteFile(path, files[p].Data, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			continue
		}
		var onDisk []string
		filepath.Walk(dir, func(p string, fi os.FileInfo, err error) error {
			if err == nil && !fi.IsDir() {
				rel, _ := filepath.Rel(dir, p)
				onDisk = append(onDisk, rel)
			}
			return nil
		})
		if strings.Join(onDisk, ",") != strings.Join(files.Paths(), ",") {
			t.Errorf("%s: files %v, golden %v (go test ./internal/radrender/... -update)", cname, files.Paths(), onDisk)
			continue
		}
		for _, p := range files.Paths() {
			want, _ := os.ReadFile(filepath.Join(dir, p))
			if string(want) != string(files[p].Data) {
				t.Errorf("%s/%s differs from the golden file (go test ./internal/radrender/... -update)", cname, p)
			}
		}
	}
}

// TestDeterministic: the same input renders the same bytes, whatever the
// order of clients and scopes' lists.
func TestDeterministic(t *testing.T) {
	in := cases()["full-defaults"]
	a, _ := New().Render(in)
	rev := in
	rev.Clients = append([]radrender.Client(nil), in.Clients...)
	for i, j := 0, len(rev.Clients)-1; i < j; i, j = i+1, j-1 {
		rev.Clients[i], rev.Clients[j] = rev.Clients[j], rev.Clients[i]
	}
	b, _ := New().Render(rev)
	for _, p := range a.Paths() {
		if string(a[p].Data) != string(b[p].Data) {
			t.Errorf("%s depends on the order of the clients", p)
		}
	}
}

// TestSecretsAreMarked: shared secrets and the key are in secret files
// only.
func TestSecretsAreMarked(t *testing.T) {
	files, _ := New().Render(cases()["full-defaults"])
	for _, p := range files.Paths() {
		f := files[p]
		has := strings.Contains(string(f.Data), "exos-secret") || strings.Contains(string(f.Data), "PRIVATE KEY")
		if has && !f.Secret {
			t.Errorf("%s holds a secret but is not marked secret", p)
		}
	}
}

func TestValidateRefuses(t *testing.T) {
	in := base()
	in.Methods = radrender.Methods{EAPTLS: true}
	if _, err := New().Render(in); err == nil {
		t.Error("EAP-TLS without a server certificate rendered")
	}
	in = base()
	in.Clients = []radrender.Client{{Name: "x", Prefixes: []netip.Prefix{netip.MustParsePrefix("10.0.0.1/32")}, Secret: "short"}}
	if _, err := New().Render(in); err == nil {
		t.Error("a 5-character secret rendered")
	}
}
