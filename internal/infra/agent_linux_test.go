package infra

import (
	"context"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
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
