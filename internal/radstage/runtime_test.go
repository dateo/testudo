package radstage

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/netops"
)

// TestCertificatesAreRuntime: a renewed server certificate or a new CRL
// changes no artifact (no countdown, R11); Refresh writes them into the
// active configuration and restarts FreeRADIUS, which reads them only at
// its start.
func TestCertificatesAreRuntime(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	add := []model.Entity{
		&model.Certificate{Meta: meta(100, "radius", ""), Source: "import", Domains: []string{"radius.test"}, ChainPEM: "x"},
		&model.CertificateAuthority{Meta: meta(101, "corp-ca", ""), Source: "external", ChainPEM: "x", CRLURLs: []string{"http://pki.example/crl"}},
	}
	var ops []confstore.Op
	for _, e := range add {
		raw, _ := json.Marshal(e)
		ops = append(ops, confstore.Op{Type: confstore.OpCreate, Kind: e.Kind(), ID: e.GetMeta().ID, Object: raw})
	}
	if _, err := store.Commit(ctx, "test", "eap", ops); err != nil {
		t.Fatal(err)
	}
	set, _ := store.Current().Get(model.KindNACSettings, id(50))
	ns := set.(*model.NACSettings)
	ns.EAPTLS, ns.Server, ns.TrustedCAs = true, model.Ref[model.Certificate]{ID: id(100)}, []model.Ref[model.CertificateAuthority]{{ID: id(101)}}
	raw, _ := json.Marshal(ns)
	if _, err := store.Commit(ctx, "test", "eap on", []confstore.Op{{Type: confstore.OpUpdate, Kind: ns.Kind(), ID: ns.ID, Object: raw, IfMatch: ns.Version}}); err != nil {
		t.Fatal(err)
	}
	run := &fakeRunner{}
	s := newStage(t, run)
	server, crl := "SERVER-1", "CRL-1"
	s.ServerCert = func(*confstore.State, string) (string, string, error) {
		return "-----BEGIN CERTIFICATE-----\n" + server + "\n-----END CERTIFICATE-----\n", "KEY", nil
	}
	s.Authority = func(*model.CertificateAuthority) (string, string, error) { return "CA-CHAIN", crl, nil }
	a1, err := s.Render(store.Current())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(a1), "SERVER-1") || strings.Contains(string(a1), "CRL-1") || strings.Contains(string(a1), "KEY") {
		t.Fatal("the artifact holds a certificate, key or CRL")
	}
	if !strings.Contains(string(a1), "check_crl = yes") {
		t.Error("an authority with a CRL source does not turn on CRL checks")
	}
	if err := s.Apply(ctx, a1); err != nil {
		t.Fatal(err)
	}
	pem, _ := os.ReadFile(filepath.Join(s.dir(), "active", "certs", "server.pem"))
	if !strings.Contains(string(pem), "SERVER-1") {
		t.Fatalf("server.pem: %q", pem)
	}
	// Renewal and a new CRL: same artifact, Refresh restarts.
	server, crl = "SERVER-2", "CRL-2"
	a2, _ := s.Render(store.Current())
	if string(a1) != string(a2) {
		t.Error("a renewed certificate or a new CRL changed the artifact")
	}
	if err := s.Refresh(ctx, store.Current()); err != nil {
		t.Fatal(err)
	}
	pem, _ = os.ReadFile(filepath.Join(s.dir(), "active", "certs", "server.pem"))
	ca, _ := os.ReadFile(filepath.Join(s.dir(), "active", "certs", "ca.pem"))
	if !strings.Contains(string(pem), "SERVER-2") || !strings.Contains(string(ca), "CRL-2") || run.last() != netops.DaemonRestart {
		t.Errorf("refresh: %q %q %s", pem, ca, run.last())
	}
	// Nothing changed: nothing happens.
	n := len(run.modes)
	s.Refresh(ctx, store.Current())
	if len(run.modes) != n {
		t.Error("a refresh without a change touched the daemon")
	}
}

// TestEAPWaitsForItsCertificate: a server certificate ACME has not issued
// yet does not stop the stage (the lab's first apply was refused and the
// pair got no model at all): MAB is rendered, a finding says why, and
// Refresh applies the generation with EAP once the certificate is there.
func TestEAPWaitsForItsCertificate(t *testing.T) {
	store := testStore(t)
	ctx := context.Background()
	add := []model.Entity{
		&model.Certificate{Meta: meta(100, "radius", ""), Source: "acme", Domains: []string{"radius.test"}, Challenge: "http-01", Email: "lab@example.org"},
		&model.CertificateAuthority{Meta: meta(101, "corp-ca", ""), Source: "external", ChainPEM: "x"},
	}
	var ops []confstore.Op
	for _, e := range add {
		raw, _ := json.Marshal(e)
		ops = append(ops, confstore.Op{Type: confstore.OpCreate, Kind: e.Kind(), ID: e.GetMeta().ID, Object: raw})
	}
	if _, err := store.Commit(ctx, "test", "eap", ops); err != nil {
		t.Fatal(err)
	}
	set, _ := store.Current().Get(model.KindNACSettings, id(50))
	ns := set.(*model.NACSettings)
	ns.EAPTLS, ns.Server, ns.TrustedCAs = true, model.Ref[model.Certificate]{ID: id(100)}, []model.Ref[model.CertificateAuthority]{{ID: id(101)}}
	raw, _ := json.Marshal(ns)
	if _, err := store.Commit(ctx, "test", "eap on", []confstore.Op{{Type: confstore.OpUpdate, Kind: ns.Kind(), ID: ns.ID, Object: raw, IfMatch: ns.Version}}); err != nil {
		t.Fatal(err)
	}
	run := &fakeRunner{}
	s := newStage(t, run)
	// The material here is no real PEM: radiusd -XC would refuse it.
	s.CheckConfig = func(context.Context, string) error { return nil }
	issued := false
	s.ServerCert = func(*confstore.State, string) (string, string, error) {
		if !issued {
			return "", "", errors.New("certificate radius has not been issued yet")
		}
		return "-----BEGIN CERTIFICATE-----\nSERVER\n-----END CERTIFICATE-----\n", "KEY", nil
	}
	s.Authority = func(*model.CertificateAuthority) (string, string, error) { return "CA-CHAIN", "", nil }
	a1, err := s.Render(store.Current())
	if err != nil {
		t.Fatalf("a certificate not issued yet stops the stage: %v", err)
	}
	if !strings.Contains(string(a1), "EAP waits for its server certificate") || strings.Contains(string(a1), "mods-enabled/eap") {
		t.Fatalf("without the certificate: a finding and no EAP, got %.400s", a1)
	}
	if err := s.Apply(ctx, a1); err != nil {
		t.Fatal(err)
	}
	gen1 := s.applied.Generation
	// ACME issued it: the next Refresh applies EAP, without a change.
	issued = true
	if err := s.Refresh(ctx, store.Current()); err != nil {
		t.Fatal(err)
	}
	if s.applied.Generation == gen1 || run.last() != netops.DaemonRestart {
		t.Fatalf("the certificate arrived, generation %s (was %s), last %s", s.applied.Generation, gen1, run.last())
	}
	if _, err := os.Stat(filepath.Join(s.dir(), "active", "mods-enabled", "eap")); err != nil {
		t.Errorf("EAP is not in the active configuration: %v", err)
	}
	n := len(run.modes)
	s.Refresh(ctx, store.Current())
	if len(run.modes) != n {
		t.Error("a second refresh touched the daemon")
	}
}
