package infra

import (
	"context"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/testnet"
)

// TestPollsARealAgent: net-snmp's agent with an SNMPv3 user (SHA-256,
// AES); the poller finds the profile that answers, reads the system, the
// ports, the addresses and the ARP table, and a wrong password gets
// nothing.
//
//	[agent] port1 10.90.0.1 ── eth0 10.90.0.2 [peer]
func TestPollsARealAgent(t *testing.T) {
	if _, err := exec.LookPath("snmpd"); err != nil {
		t.Skip("snmpd is not installed")
	}
	if testnet.Isolate(t) {
		return
	}
	peer := testnet.NewNS(t, "peer")
	testnet.Veth(t, "port1", peer, "eth0")
	testnet.Must(t, testnet.Addr("port1", "10.90.0.1/24"))
	testnet.Must(t, peer.Do(func() error { return testnet.Addr("eth0", "10.90.0.2/24") }))
	// An ARP entry for the agent to report.
	testnet.Must(t, exec.Command("ping", "-c1", "-W2", "10.90.0.2").Run())

	dir := t.TempDir()
	conf := filepath.Join(dir, "snmpd.conf")
	testnet.Must(t, os.WriteFile(conf, []byte(`agentAddress udp:127.0.0.1:16161
createUser lab SHA-256 "auth-pass-1" AES "priv-pass-1"
rouser lab authpriv
sysName testsw
sysLocation lab rack 1
`), 0o600))
	cmd := exec.Command("snmpd", "-f", "-Lo", "-C", "-c", conf, "-p", filepath.Join(dir, "pid"))
	cmd.Env = append(os.Environ(), "SNMP_PERSISTENT_DIR="+dir, "MIBS=")
	testnet.Must(t, cmd.Start())
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })

	good := Profile{Name: "lab", Version: "v3", Username: "lab", AuthProtocol: "SHA-256", AuthPassword: "auth-pass-1",
		PrivProtocol: "AES", PrivPassword: "priv-pass-1", Port: 16161, Timeout: time.Second}
	wrong := good
	wrong.Name, wrong.AuthPassword = "wrong", "not-the-password"
	ctx := context.Background()
	var p Profile
	var err error
	for i := 0; i < 20; i++ { // the agent is starting
		if p, err = Probe(ctx, "127.0.0.1", []Profile{wrong, good}); err == nil {
			break
		}
		time.Sleep(250 * time.Millisecond)
	}
	if err != nil || p.Name != "lab" {
		t.Fatalf("probe: %q %v", p.Name, err)
	}
	if _, err := Probe(ctx, "127.0.0.1", []Profile{wrong}); err == nil {
		t.Error("a wrong password was answered")
	}
	w, err := Dial("127.0.0.1", p)
	testnet.Must(t, err)
	defer w.(*client).Close()
	d, err := Poll(ctx, w, "127.0.0.1", p.Name)
	testnet.Must(t, err)
	if d.System.Name != "testsw" || d.System.Location != "lab rack 1" || d.ID != "testsw" {
		t.Errorf("system: %q %+v", d.ID, d.System)
	}
	var port *Port
	for i := range d.Ports {
		if d.Ports[i].Name == "port1" {
			port = &d.Ports[i]
		}
	}
	if port == nil || port.Oper != "up" || port.Admin != "up" || port.MAC == "" {
		t.Fatalf("port1: %+v (ports %+v)", port, d.Ports)
	}
	if !slices.ContainsFunc(d.Addresses, func(a IfAddress) bool { return a.Address == "10.90.0.1/24" && a.IfIndex == port.IfIndex }) {
		t.Errorf("addresses: %+v", d.Addresses)
	}
	var peerMAC string
	testnet.Must(t, peer.Do(func() error {
		i, err := net.InterfaceByName("eth0")
		if err == nil {
			peerMAC = i.HardwareAddr.String()
		}
		return err
	}))
	if !slices.Contains(d.ARP, ARPEntry{IP: "10.90.0.2", MAC: peerMAC, IfIndex: port.IfIndex}) {
		t.Errorf("arp: %+v, want 10.90.0.2 %s", d.ARP, peerMAC)
	}
	// Linux's agent has no bridge tables; that is listed, not an error.
	if !slices.Contains(d.Missing, "dot1qTpFdbTable") {
		t.Errorf("missing: %v", d.Missing)
	}
}

// TestPrivacyVariantsOfARealAgent: each privacy protocol a profile offers
// talks to net-snmp's agent with the matching user, and the standard and
// the Cisco key extension are not mixed up (a profile with the one is
// refused by a user of the other). SHA-1 authentication: its 20-byte key
// is shorter than AES-192/256 need, so the key extension is used (with
// SHA-512 both extensions give the same key).
// It runs in the real-kernel suite: needs snmpd, which the netns image has.
//
//testudo:netns
func TestPrivacyVariantsOfARealAgent(t *testing.T) {
	if _, err := exec.LookPath("snmpd"); err != nil {
		t.Skip("snmpd is not installed")
	}
	variants := []struct{ user, agent, profile string }{
		{"aes128", "AES", "AES"},
		{"aes192", "AES-192", "AES-192"},
		{"aes256", "AES-256", "AES-256"},
		{"aes192c", "AES-192-C", "AES-192-C"},
		{"aes256c", "AES-256-C", "AES-256-C"},
	}
	dir := t.TempDir()
	conf := "agentAddress udp:127.0.0.1:16162\nsysName privsw\n"
	for _, v := range variants {
		conf += "createUser " + v.user + " SHA \"auth-pass-" + v.user + "\" " + v.agent + " \"priv-pass-" + v.user + "\"\nrouser " + v.user + " authpriv\n"
	}
	path := filepath.Join(dir, "snmpd.conf")
	testnet.Must(t, os.WriteFile(path, []byte(conf), 0o600))
	cmd := exec.Command("snmpd", "-f", "-Lo", "-C", "-c", path, "-p", filepath.Join(dir, "pid"))
	cmd.Env = append(os.Environ(), "SNMP_PERSISTENT_DIR="+dir, "MIBS=")
	testnet.Must(t, cmd.Start())
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })

	profile := func(user, priv string) Profile {
		return Profile{Name: user + "/" + priv, Version: "v3", Username: user, AuthProtocol: "SHA", AuthPassword: "auth-pass-" + user,
			PrivProtocol: priv, PrivPassword: "priv-pass-" + user, Port: 16162, Timeout: time.Second}
	}
	ctx := context.Background()
	var err error
	for i := 0; i < 20; i++ { // the agent is starting
		if _, err = Probe(ctx, "127.0.0.1", []Profile{profile("aes128", "AES")}); err == nil {
			break
		}
		time.Sleep(250 * time.Millisecond)
	}
	testnet.Must(t, err)
	for _, v := range variants {
		if _, err := Probe(ctx, "127.0.0.1", []Profile{profile(v.user, v.profile)}); err != nil {
			t.Errorf("%s with %s: %v", v.user, v.profile, err)
		}
	}
	for user, other := range map[string]string{"aes256": "AES-256-C", "aes256c": "AES-256"} {
		if _, err := Probe(ctx, "127.0.0.1", []Profile{profile(user, other)}); err == nil {
			t.Errorf("%s answered %s: the key extensions are mixed up", user, other)
		}
	}
}

// TestRecordARealAgent: a recording of net-snmp's agent, anonymised,
// written and read back, polls to the same ports as the agent itself, and
// its file holds neither the agent's name nor its location.
// It runs in the real-kernel suite: needs snmpd, which the netns image has.
//
//testudo:netns
func TestRecordARealAgent(t *testing.T) {
	if _, err := exec.LookPath("snmpd"); err != nil {
		t.Skip("snmpd is not installed")
	}
	dir := t.TempDir()
	conf := filepath.Join(dir, "snmpd.conf")
	testnet.Must(t, os.WriteFile(conf, []byte(`agentAddress udp:127.0.0.1:16163
createUser rec SHA-256 "auth-pass-r" AES "priv-pass-r"
rouser rec authpriv
sysName secretsw
sysLocation building 7 room 12
sysContact jane@example.com
`), 0o600))
	cmd := exec.Command("snmpd", "-f", "-Lo", "-C", "-c", conf, "-p", filepath.Join(dir, "pid"))
	cmd.Env = append(os.Environ(), "SNMP_PERSISTENT_DIR="+dir, "MIBS=")
	testnet.Must(t, cmd.Start())
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
	p := Profile{Name: "rec", Version: "v3", Username: "rec", AuthProtocol: "SHA-256", AuthPassword: "auth-pass-r",
		PrivProtocol: "AES", PrivPassword: "priv-pass-r", Port: 16163, Timeout: time.Second}
	ctx := context.Background()
	var err error
	for i := 0; i < 20; i++ {
		if _, err = Probe(ctx, "127.0.0.1", []Profile{p}); err == nil {
			break
		}
		time.Sleep(250 * time.Millisecond)
	}
	testnet.Must(t, err)
	dial := func(int) (Walker, error) { return Dial("127.0.0.1", p) }
	rec, err := Record(ctx, dial, nil, nil)
	testnet.Must(t, err)
	if rec.Get("device") != "secretsw" || len(rec.Contexts[""]) < 50 {
		t.Fatalf("recording: %+v, %d variables", rec.Header, len(rec.Contexts[""]))
	}
	NewAnonymiser([]byte("k")).Recording(rec)
	path := filepath.Join(dir, "agent.snmprec")
	f, err := os.Create(path)
	testnet.Must(t, err)
	testnet.Must(t, rec.WriteSnmprec(f))
	f.Close()
	body, _ := os.ReadFile(path)
	for _, secret := range []string{"secretsw", "building 7", "jane@example.com"} {
		if strings.Contains(string(body), secret) {
			t.Errorf("%q is in the recording", secret)
		}
	}
	f, _ = os.Open(path)
	back, err := ReadSnmprec(f)
	f.Close()
	testnet.Must(t, err)
	w, err := Dial("127.0.0.1", p)
	testnet.Must(t, err)
	defer w.(*client).Close()
	live, err := Poll(ctx, w, "127.0.0.1", "rec")
	testnet.Must(t, err)
	replayed, err := Poll(ctx, NewReplay(back), "127.0.0.1", "rec")
	testnet.Must(t, err)
	if len(live.Ports) != len(replayed.Ports) || len(live.Ports) == 0 {
		t.Fatalf("ports: live %d, replayed %d", len(live.Ports), len(replayed.Ports))
	}
	for i := range live.Ports {
		l, r := live.Ports[i], replayed.Ports[i]
		if l.IfIndex != r.IfIndex || l.Name != r.Name || l.Oper != r.Oper || l.SpeedMbps != r.SpeedMbps || l.Type != r.Type {
			t.Errorf("port %d: live %+v, replayed %+v", i, l, r)
		}
	}
}
