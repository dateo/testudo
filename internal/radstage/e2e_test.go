package radstage

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/nac"
	"github.com/noahzmr/testudo/internal/netops"
)

type e2ePKI struct {
	ca, crl, server, serverKey, client, clientKey string
}

func pemOf(typ string, der []byte) string {
	return string(pem.EncodeToMemory(&pem.Block{Type: typ, Bytes: der}))
}

func makePKI(t *testing.T) e2ePKI {
	t.Helper()
	now := time.Now()
	caKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	caT := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Testudo NAC test CA"},
		NotBefore: now.Add(-time.Hour), NotAfter: now.Add(48 * time.Hour), IsCA: true, BasicConstraintsValid: true,
		KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageCRLSign}
	caDER, _ := x509.CreateCertificate(rand.Reader, caT, caT, &caKey.PublicKey, caKey)
	caCert, _ := x509.ParseCertificate(caDER)
	leaf := func(serial int64, cn string, eku x509.ExtKeyUsage, email []string) (string, string) {
		k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		tm := &x509.Certificate{SerialNumber: big.NewInt(serial), Subject: pkix.Name{CommonName: cn}, DNSNames: []string{cn},
			EmailAddresses: email, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(24 * time.Hour),
			KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{eku}}
		der, err := x509.CreateCertificate(rand.Reader, tm, caCert, &k.PublicKey, caKey)
		if err != nil {
			t.Fatal(err)
		}
		kd, _ := x509.MarshalPKCS8PrivateKey(k)
		return pemOf("CERTIFICATE", der), pemOf("PRIVATE KEY", kd)
	}
	srv, srvKey := leaf(2, "radius.test", x509.ExtKeyUsageServerAuth, nil)
	cli, cliKey := leaf(0x391, "LT-0391", x509.ExtKeyUsageClientAuth, []string{"j.schmidt@corp.example"})
	crlDER, _ := x509.CreateRevocationList(rand.Reader, &x509.RevocationList{Number: big.NewInt(1),
		ThisUpdate: now.Add(-time.Hour), NextUpdate: now.Add(24 * time.Hour)}, caCert, caKey)
	return e2ePKI{ca: pemOf("CERTIFICATE", caDER), crl: pemOf("X509 CRL", crlDER), server: srv + pemOf("CERTIFICATE", caDER),
		serverKey: srvKey, client: cli, clientKey: cliKey}
}

// TestEndToEnd runs the whole path: a model, the stage rendering it, the
// decision API answering over the UNIX socket, Testudo's FreeRADIUS build
// in a container, and a supplicant (eapol_test) and a switch (radclient)
// talking to it. Needs Docker and the test image:
//
//	scripts/freeradius/build.sh && scripts/freeradius/test-image.sh
//	TESTUDO_FREERADIUS_TEST_IMAGE=testudo-freeradius-test:3.2.10-1 go test ./internal/radstage -run EndToEnd
func TestEndToEnd(t *testing.T) {
	image := os.Getenv("TESTUDO_FREERADIUS_TEST_IMAGE")
	if image == "" {
		t.Skip("TESTUDO_FREERADIUS_TEST_IMAGE is not set")
	}
	pki := makePKI(t)
	ctx := context.Background()
	store, err := confstore.Open(filepath.Join(t.TempDir(), "config"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	node := model.NodeScope(id(2))
	objs := []model.Entity{
		&model.Site{Meta: meta(1, "fra", "")},
		&model.ClusterNode{Meta: meta(2, "fw-fra-01", ""), Site: model.Ref[model.Site]{ID: id(1)}, Hostname: "fw-fra-01", Address: "10.255.0.1"},
		&model.Zone{Meta: meta(10, "clients", ""), DefaultAction: "drop"},
		&model.Zone{Meta: meta(11, "registration", ""), DefaultAction: "drop"},
		&model.Zone{Meta: meta(12, "quarantine", ""), DefaultAction: "drop"},
		&model.Interface{Meta: meta(20, "lan", node), Device: "eth1"},
		&model.Interface{Meta: meta(21, "lan20", node), Device: "eth1.20", Zone: model.Ref[model.Zone]{ID: id(10)}},
		&model.Interface{Meta: meta(22, "lan900", node), Device: "eth1.900", Zone: model.Ref[model.Zone]{ID: id(11)}},
		&model.Interface{Meta: meta(25, "lan999", node), Device: "eth1.999", Zone: model.Ref[model.Zone]{ID: id(12)}},
		&model.VLAN{Meta: meta(23, "v20", node), Enabled: true, Device: "eth1.20", Parent: model.Ref[model.Interface]{ID: id(20)}, VID: 20},
		&model.VLAN{Meta: meta(24, "v900", node), Enabled: true, Device: "eth1.900", Parent: model.Ref[model.Interface]{ID: id(20)}, VID: 900},
		&model.VLAN{Meta: meta(26, "v999", node), Enabled: true, Device: "eth1.999", Parent: model.Ref[model.Interface]{ID: id(20)}, VID: 999},
		&model.Credential{Meta: meta(30, "sw-secret", ""), Type: "password", ValueSet: true},
		&model.Group{Meta: meta(31, "all-staff", "")},
		&model.Certificate{Meta: meta(32, "radius", ""), Source: "import", Domains: []string{"radius.test"}, ChainPEM: pki.server},
		&model.CertificateAuthority{Meta: meta(33, "test-ca", ""), Source: "external", ChainPEM: pki.ca},
		&model.RADIUSClient{Meta: meta(40, "switch", ""), Enabled: true, Addresses: []string{"127.0.0.1"},
			Secret: model.Ref[model.Credential]{ID: id(30)}, Vendor: "generic"},
		&model.NACSettings{Meta: meta(50, "fra", ""), Enabled: true, MAB: true, EAPTLS: true,
			Server: model.Ref[model.Certificate]{ID: id(32)}, TrustedCAs: []model.Ref[model.CertificateAuthority]{{ID: id(33)}}},
		&model.NACRole{Meta: meta(60, "Corporate", ""), Zone: model.Ref[model.Zone]{ID: id(10)}},
		&model.NACRole{Meta: meta(61, "Registration", ""), Zone: model.Ref[model.Zone]{ID: id(11)}, Builtin: "registration"},
		&model.NACRole{Meta: meta(62, "Quarantine", ""), Zone: model.Ref[model.Zone]{ID: id(12)}, Builtin: "quarantine"},
		&model.NACScope{Meta: meta(70, "Frankfurt", ""), Applies: "site", Mode: "enforce", Site: model.Ref[model.Site]{ID: id(1)}},
		&model.NACScope{Meta: meta(71, "clients-zone", ""), Applies: "zone", Mode: "monitor", Zone: model.Ref[model.Zone]{ID: id(10)},
			Default: model.Ref[model.NACRole]{ID: id(60)}},
		&model.NACPolicy{Meta: meta(80, "Quarantined", ""), Enabled: true, Sequence: 1, When: model.NACCondition{State: "quarantined"}, Result: "quarantine"},
		&model.NACPolicy{Meta: meta(81, "staff-laptops", ""), Enabled: true, Sequence: 2, Result: "role", Role: model.Ref[model.NACRole]{ID: id(60)},
			When: model.NACCondition{Methods: []string{"eap-tls"}, Issuers: []model.Ref[model.CertificateAuthority]{{ID: id(33)}},
				Groups: []model.Ref[model.Group]{{ID: id(31)}}}},
		&model.NACPolicy{Meta: meta(89, "everything-else", ""), Enabled: true, Sequence: 9, Result: "registration"},
		&model.NACEndpoint{Meta: meta(90, "infected", ""), MAC: "aa:bb:cc:00:00:66", Quarantined: true},
	}
	var ops []confstore.Op
	for _, e := range objs {
		raw, _ := json.Marshal(e)
		ops = append(ops, confstore.Op{Type: confstore.OpCreate, Kind: e.Kind(), ID: e.GetMeta().ID, Object: raw})
	}
	if _, err := store.Commit(ctx, "test", "nac e2e", ops); err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	os.Chmod(dir, 0o755)
	run := &fakeRunner{}
	// The switch's last poll: port 1:7 is an access port in VLAN 20 (the
	// clients zone).
	var swMu sync.Mutex
	sw := nac.SwitchData{Ports: []nac.SwitchPort{{Names: []string{"1:7"}, VID: 20}}}
	s := &Stage{Runner: run,
		Switch: func(string) (nac.SwitchData, bool) { swMu.Lock(); defer swMu.Unlock(); return sw, true }, Dir: dir, LogDir: filepath.Join(dir, "log"), Verify: func() error { return nil },
		CheckConfig: func(context.Context, string) error { return nil },
		Locate:      func(*confstore.State) (string, string) { return id(1), id(2) },
		Listen:      func(*confstore.State) []string { return []string{"*"} },
		Secret:      func(string) (string, error) { return "switch-secret", nil },
		ServerCert:  func(*confstore.State, string) (string, string, error) { return pki.server, pki.serverKey, nil },
		Authority:   func(*model.CertificateAuthority) (string, string, error) { return pki.ca, pki.crl, nil },
	}
	for _, d := range []string{"log", "state/detail"} {
		os.MkdirAll(filepath.Join(dir, d), 0o777)
		os.Chmod(filepath.Join(dir, d), 0o777)
	}
	raw, err := s.Render(store.Current())
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Apply(ctx, raw); err != nil {
		t.Fatal(err)
	}
	if err := s.Refresh(ctx, store.Current()); err != nil {
		t.Fatal(err)
	}

	// The decision API, as the engine runs it.
	plan, _ := nac.Compile(store.Current(), id(1), id(2))
	var mu sync.Mutex
	var decisions []nac.Decision
	api := &nac.API{
		Plan: func() *nac.Plan { return plan },
		Env: nac.Env{
			Groups: func(user string) ([]string, bool) {
				if user == "j.schmidt" {
					return []string{"all-staff"}, false
				}
				return nil, false
			},
			Issuer: func(_ *model.CertificateAuthority, dn string) bool {
				return strings.Contains(dn, "Testudo NAC test CA")
			},
		},
		Record: func(_ nac.Request, d nac.Decision) { mu.Lock(); decisions = append(decisions, d); mu.Unlock() },
	}
	actx, cancel := context.WithCancel(ctx)
	defer cancel()
	go api.Listen(actx, s.DecisionSocket())
	time.Sleep(100 * time.Millisecond)
	os.Chmod(s.DecisionSocket(), 0o666)

	// -f -l stdout as the unit runs it: in debug mode (-X) FreeRADIUS
	// ignores a HUP, and the run-time files below need one.
	name := fmt.Sprintf("testudo-nac-e2e-%d", time.Now().UnixNano())
	out, err := exec.Command("docker", "run", "-d", "--rm", "--name", name, "--network", "none",
		"-v", dir+":"+dir, "--tmpfs", RunDir, image,
		"/usr/lib/testudo/freeradius/sbin/radiusd", "-f", "-l", "stdout", "-d", filepath.Join(dir, "active")).CombinedOutput()
	if err != nil {
		t.Fatalf("docker run: %v %s", err, out)
	}
	defer exec.Command("docker", "rm", "-f", name).Run()
	defer func() {
		if t.Failed() {
			logs, _ := exec.Command("docker", "logs", name).CombinedOutput()
			lines := strings.Split(string(logs), "\n")
			if len(lines) > 150 {
				lines = lines[len(lines)-150:]
			}
			t.Logf("radiusd:\n%s", strings.Join(lines, "\n"))
		}
	}()
	time.Sleep(1500 * time.Millisecond)

	// The supplicant's files, in the shared directory.
	sup := filepath.Join(dir, "sup")
	os.MkdirAll(sup, 0o755)
	os.WriteFile(filepath.Join(sup, "ca.pem"), []byte(pki.ca), 0o644)
	os.WriteFile(filepath.Join(sup, "client.pem"), []byte(pki.client), 0o644)
	os.WriteFile(filepath.Join(sup, "client.key"), []byte(pki.clientKey), 0o644)
	os.WriteFile(filepath.Join(sup, "tls.conf"), []byte(fmt.Sprintf(`network={
	key_mgmt=IEEE8021X
	eap=TLS
	identity="LT-0391"
	ca_cert="%[1]s/ca.pem"
	client_cert="%[1]s/client.pem"
	private_key="%[1]s/client.key"
	eapol_flags=0
}
`, sup)), 0o644)

	// EAP-TLS: the laptop of a staff member gets Corporate (VLAN 20).
	out, _ = exec.Command("docker", "exec", name, "eapol_test", "-c", filepath.Join(sup, "tls.conf"),
		"-a", "127.0.0.1", "-s", "switch-secret", "-M", "3c:7c:3f:12:aa:91", "-r", "0").CombinedOutput()
	if !strings.Contains(string(out), "SUCCESS") {
		t.Fatalf("EAP-TLS did not succeed:\n%s", lastLines(string(out), 30))
	}
	if !strings.Contains(string(out), "Tunnel-Private-Group-Id") || !strings.Contains(string(out), "20") {
		t.Errorf("EAP-TLS: no VLAN 20 in the Access-Accept:\n%s", lastLines(string(out), 30))
	}
	mu.Lock()
	last := decisions[len(decisions)-1]
	mu.Unlock()
	if last.Role != "Corporate" || last.Identity != "j.schmidt@corp.example" || last.Method != "eap-tls" {
		t.Errorf("EAP-TLS decision: %+v", last)
	}

	// MAB: an unknown device goes to registration, a quarantined one to
	// quarantine.
	for mac, vlan := range map[string]string{"AA-BB-CC-00-00-01": "900", "AA-BB-CC-00-00-66": "999"} {
		user := strings.ToLower(strings.ReplaceAll(mac, "-", ""))
		req := fmt.Sprintf(`User-Name = "%s", User-Password = "%s", Calling-Station-Id = "%s", Message-Authenticator = 0x00`, user, user, mac)
		out, _ := exec.Command("docker", "exec", name, "sh", "-c",
			"echo '"+req+"' | /usr/lib/testudo/freeradius/bin/radclient -x -t 2 -r 1 127.0.0.1:1812 auth switch-secret").CombinedOutput()
		if !strings.Contains(string(out), "Access-Accept") || !strings.Contains(string(out), vlan) {
			t.Errorf("MAB %s: want VLAN %s:\n%s", mac, vlan, out)
		}
	}

	// Testudo cannot be asked now: FreeRADIUS answers from its fallback
	// table, which the stage changes at run time with a HUP. The runner
	// sends the HUP to this FreeRADIUS from here on.
	cancel()
	time.Sleep(200 * time.Millisecond)
	s.Runner = hupRunner{name}
	mab := func(mac, port string) string {
		t.Helper()
		user := strings.ToLower(strings.ReplaceAll(mac, "-", ""))
		req := fmt.Sprintf(`User-Name = "%s", User-Password = "%s", Calling-Station-Id = "%s", NAS-Port-Id = "%s", Message-Authenticator = 0x00`, user, user, mac, port)
		out, _ := exec.Command("docker", "exec", name, "sh", "-c",
			"echo '"+req+"' | /usr/lib/testudo/freeradius/bin/radclient -x -t 3 -r 1 127.0.0.1:1812 auth switch-secret").CombinedOutput()
		for _, line := range strings.Split(string(out), "\n") {
			if l := strings.TrimSpace(line); strings.HasPrefix(l, "Tunnel-Private-Group-Id") {
				_, v, _ := strings.Cut(l, "=")
				v = strings.Trim(strings.TrimSpace(v), `"`)
				if i := strings.Index(v, ":"); i >= 0 {
					v = v[i+1:]
				}
				return v
			}
		}
		return "none: " + lastLines(string(out), 4)
	}
	waitFor := func(what, mac, port, want string) {
		t.Helper()
		deadline := time.Now().Add(hupGap + 10*time.Second)
		got := ""
		for time.Now().Before(deadline) {
			if got = mab(mac, port); got == want {
				return
			}
			time.Sleep(500 * time.Millisecond)
		}
		t.Errorf("%s: VLAN %s, want %s", what, got, want)
	}
	if got := mab("AA-BB-CC-00-00-07", "1:7"); got != "20" {
		t.Errorf("fallback, a port in the clients zone: VLAN %s, want 20 (monitor, Corporate)", got)
	}
	if got := mab("AA-BB-CC-00-00-77", "1:8"); got != "900" {
		t.Errorf("fallback, an unknown device elsewhere: VLAN %s, want 900", got)
	}
	// A quarantine while Testudo cannot be asked reaches FreeRADIUS.
	ep := &model.NACEndpoint{Meta: meta(91, "late", ""), MAC: "aa:bb:cc:00:00:77", Quarantined: true}
	obj, _ := json.Marshal(ep)
	if _, err := store.Commit(ctx, "test", "quarantine", []confstore.Op{{Type: confstore.OpCreate, Kind: ep.Kind(), ID: ep.ID, Object: obj}}); err != nil {
		t.Fatal(err)
	}
	if err := s.Refresh(ctx, store.Current()); err != nil {
		t.Fatal(err)
	}
	waitFor("fallback after a quarantine", "AA-BB-CC-00-00-77", "1:8", "999")
	// The switch's next poll moved port 1:7 to VLAN 900: out of the zone.
	swMu.Lock()
	sw = nac.SwitchData{Ports: []nac.SwitchPort{{Names: []string{"1:7"}, VID: 900}}}
	swMu.Unlock()
	if err := s.Refresh(ctx, store.Current()); err != nil {
		t.Fatal(err)
	}
	waitFor("fallback after the port left the zone", "AA-BB-CC-00-00-07", "1:7", "900")
}

// hupRunner controls the FreeRADIUS in a container: a reload is a HUP.
type hupRunner struct{ name string }

func (hupRunner) WritesAllowed() bool { return true }
func (h hupRunner) DaemonControl(r netops.DaemonRequest) error {
	if r.Mode != netops.DaemonReload {
		return fmt.Errorf("the test runner only reloads, not %s", r.Mode)
	}
	if out, err := exec.Command("docker", "kill", "-s", "HUP", h.name).CombinedOutput(); err != nil {
		return fmt.Errorf("HUP: %v %s", err, out)
	}
	return nil
}
func (hupRunner) DaemonStateOf(netops.DaemonRequest) (string, error) { return "running", nil }
