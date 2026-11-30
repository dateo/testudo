package sshca

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

// TestHostCertificates: the host CA is a key of its own, kept 0600 and
// reloaded; a host certificate names the host's names and addresses, is
// valid for a year and checks against the host CA, not the user CA
// (docs/decisions/0036-access-by-name.md, DA6).
func TestHostCertificates(t *testing.T) {
	dir := t.TempDir()
	ca, err := OpenDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if st, err := os.Stat(filepath.Join(dir, HostKeyEntry)); err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("host CA key: %v %v", st, err)
	}
	if ca.HostPublicKey() == ca.PublicKey() {
		t.Fatal("the host CA is the user CA")
	}
	again, err := OpenDir(dir)
	if err != nil || again.HostPublicKey() != ca.HostPublicKey() {
		t.Fatalf("reload: %v", err)
	}
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	ca.now = func() time.Time { return now }
	line, until, err := ca.SignHost(HostRequest{HostPublicKey: userKey(t), KeyID: "db", Principals: []string{"db1.corp.example", "100.70.0.1"}})
	if err != nil {
		t.Fatal(err)
	}
	cert, err := Parse(line)
	if err != nil {
		t.Fatal(err)
	}
	if cert.CertType != ssh.HostCert || strings.Join(cert.ValidPrincipals, ",") != "db1.corp.example,100.70.0.1" ||
		!until.Equal(now.Add(HostValidity)) || cert.ValidBefore != uint64(until.Unix()) {
		t.Fatalf("certificate: %+v until %v", cert, until)
	}
	checker := &ssh.CertChecker{
		IsHostAuthority: func(auth ssh.PublicKey, _ string) bool {
			return string(auth.Marshal()) == string(ca.host.PublicKey().Marshal())
		},
		Clock: func() time.Time { return now },
	}
	if err := checker.CheckCert("db1.corp.example", cert); err != nil {
		t.Fatalf("check: %v", err)
	}
	if err := checker.CheckCert("other.corp.example", cert); err == nil {
		t.Fatal("valid for a name it does not carry")
	}
	if got := ca.KnownHostsLine([]string{"db1.corp.example", "100.70.0.1"}); got != "@cert-authority db1.corp.example,100.70.0.1 "+ca.HostPublicKey() {
		t.Fatalf("known_hosts: %q", got)
	}
	if ca.KnownHostsLine(nil) != "" {
		t.Fatal("a line without patterns")
	}
	for _, bad := range []HostRequest{
		{HostPublicKey: "nonsense", Principals: []string{"a"}},
		{HostPublicKey: userKey(t)},
		{HostPublicKey: userKey(t), Principals: []string{"a b"}},
	} {
		if _, _, err := ca.SignHost(bad); err == nil {
			t.Errorf("signed %+v", bad)
		}
	}
}

// TestUserCertExtensions: the resource's name travels in the user
// certificate; an extension without a domain is refused.
func TestUserCertExtensions(t *testing.T) {
	ca, err := OpenDir(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	req := Request{UserPublicKey: userKey(t), Principals: []string{"deploy"}, ValidAfter: time.Now(), ValidBefore: time.Now().Add(time.Hour),
		Extensions: map[string]string{"testudo-resource@testudo": "db"}}
	line, err := ca.Sign(req)
	if err != nil {
		t.Fatal(err)
	}
	cert, _ := Parse(line)
	if cert.Permissions.Extensions["testudo-resource@testudo"] != "db" || cert.Permissions.Extensions["permit-pty"] != "" {
		t.Fatalf("extensions: %v", cert.Permissions.Extensions)
	}
	req.Extensions = map[string]string{"plain": "x"}
	if _, err := ca.Sign(req); err == nil {
		t.Fatal("an extension without a domain")
	}
}
