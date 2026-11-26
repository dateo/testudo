package discovery

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func nmapFixture(t *testing.T, name string) []Device {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "nmap", name))
	if err != nil {
		t.Fatal(err)
	}
	devs, err := parseNmapXML(b)
	if err != nil {
		t.Fatal(err)
	}
	return devs
}

func TestNmapFixtures(t *testing.T) {
	for _, c := range []struct {
		file                string
		ip, mac, os, family string
		osConf              int
		kind                string
		ports               []uint16
		services            map[string]int // service → confidence
		covers, notCovers   uint16
	}{
		{file: "linux-server.xml", ip: "10.0.0.10", mac: "00:1B:21:3A:4F:10", os: "Linux 5.0 - 5.14", family: "Linux 5.X", osConf: 96,
			ports:    []uint16{22, 80, 2049},
			services: map[string]int{"22/tcp ssh OpenSSH 9.6p1 Ubuntu 3ubuntu13": 100, "80/tcp http nginx 1.24.0": 100},
			covers:   2049, notCovers: 2050},
		{file: "windows.xml", ip: "10.0.0.21", mac: "3C:52:82:11:22:33", os: "Microsoft Windows 10 1709 - 21H2", family: "Windows 10", osConf: 100,
			ports:    []uint16{135, 445, 3389},
			services: map[string]int{"135/tcp msrpc Microsoft Windows RPC": 100, "3389/tcp ms-wbt-server Microsoft Terminal Services": 100},
			covers:   1000, notCovers: 1001},
		{file: "printer.xml", ip: "10.0.0.40", os: "HP LaserJet M402dn printer", family: "embedded", osConf: 88, kind: "printer",
			ports: []uint16{443, 9100}, services: map[string]int{"443/tcp http HP HTTP Server 2.0": 100},
			covers: 9100, notCovers: 22},
		{file: "router-guess.xml", ip: "10.0.0.1", mac: "00:0D:B9:4A:00:01", os: "OpenWrt 21.02 (Linux 5.4)", family: "Linux 5.X", osConf: 61, kind: "router",
			ports: []uint16{53}, services: map[string]int{"53/tcp domain Unbound": 100}, covers: 443, notCovers: 8080},
	} {
		t.Run(c.file, func(t *testing.T) {
			devs := nmapFixture(t, c.file)
			if len(devs) != 1 {
				t.Fatalf("hosts up: %d", len(devs))
			}
			d := devs[0]
			if d.IP != c.ip || d.MAC != c.mac || d.OSHint != c.os || d.OSFamily != c.family || d.OSConfidence != c.osConf || d.DeviceType != c.kind || d.Source != "nmap" {
				t.Errorf("parsed %+v", d)
			}
			if !slices.Equal(d.OpenPorts, c.ports) {
				t.Errorf("ports %v, want %v (closed ports are not open)", d.OpenPorts, c.ports)
			}
			for svc, conf := range c.services {
				if !slices.Contains(d.Services, svc) || d.ServiceConfidence[svc] != conf {
					t.Errorf("service %q conf %d: have %v %v", svc, conf, d.Services, d.ServiceConfidence)
				}
			}
			if !d.ScannedPorts.Covers(c.covers) || d.ScannedPorts.Covers(c.notCovers) {
				t.Errorf("scope %q: covers %d and not %d", d.ScannedPorts, c.covers, c.notCovers)
			}
		})
	}
}

// A port nmap only guessed by its number (conf 3) is open but names no
// service; one it identified carries nmap's confidence into the evidence.
func TestNmapEvidenceConfidence(t *testing.T) {
	in := NewInventory()
	for _, d := range nmapFixture(t, "linux-server.xml") {
		in.Observe(d)
	}
	d := in.Snapshot()[0]
	ev, _ := in.Evidence(d.ID)
	confOf := func(attr, value string) int {
		for _, e := range ev {
			if e.Attr == attr && e.Value == value {
				return e.Confidence
			}
		}
		return -1
	}
	if confOf(AttrOS, "Linux 5.0 - 5.14") != 96 || confOf(AttrService, "22/tcp ssh OpenSSH 9.6p1 Ubuntu 3ubuntu13") != 100 {
		t.Fatalf("evidence: %+v", ev)
	}
	if d.OSFamily != "Linux 5.X" || d.Hostname != "nas.home.arpa" || d.Vendor != "Intel Corporate" {
		t.Fatalf("resolved: %+v", d)
	}
}
