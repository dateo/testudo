package engine

import (
	"crypto/ed25519"
	"crypto/rand"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/sshca"
	"github.com/noahzmr/testudo/internal/storage"
)

func hostKeyLine(t *testing.T) string {
	t.Helper()
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	k, _ := ssh.NewPublicKey(pub)
	return strings.TrimSpace(string(ssh.MarshalAuthorizedKey(k)))
}

// TestHostCertState: a resource's newest host certificate is ok, about to
// end (within 30 days), ended, or stale when the resource gained a name
// or address or its host key changed (issue #13).
func TestHostCertState(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	key, other := hostKeyLine(t), hostKeyLine(t)
	res := &model.AccessResource{Meta: model.Meta{ID: "r", Name: "db"}, Type: "ssh", Target: "10.50.0.20",
		Names: []string{"db1.corp.example"}, VirtualAddresses: []string{"100.70.0.1"}, HostKey: key}
	cert := func(until time.Time, principals ...string) *storage.SSHHostCert {
		return &storage.SSHHostCert{Serial: "01", Principals: principals, HostKeyFP: sshca.KeyFingerprint(key), ValidUntil: until}
	}
	all := []string{"db1.corp.example", "100.70.0.1", "10.50.0.20"}
	for _, c := range []struct {
		name    string
		res     *model.AccessResource
		cert    *storage.SSHHostCert
		state   string
		missing string
	}{
		{"none", res, nil, HostCertNone, ""},
		{"ok", res, cert(now.AddDate(0, 6, 0), all...), HostCertOK, ""},
		{"expiring", res, cert(now.AddDate(0, 0, 20), all...), HostCertExpiring, ""},
		{"expired", res, cert(now.Add(-time.Hour), all...), HostCertExpired, ""},
		{"new name", res, cert(now.AddDate(0, 6, 0), "db1.corp.example", "10.50.0.20"), HostCertStale, "100.70.0.1"},
		{"new key", func() *model.AccessResource { r := *res; r.HostKey = other; return &r }(), cert(now.AddDate(0, 6, 0), all...), HostCertStale, ""},
	} {
		got := hostCertState(c.res, c.cert, now)
		if got.State != c.state || strings.Join(got.Missing, ",") != c.missing || got.Message == "" {
			t.Errorf("%s: %+v", c.name, got)
		}
	}
}

// TestHostCertAlertsOnce: each state of a resource is told once; ok and
// "nothing issued" raise nothing; a resource that went is forgotten.
func TestHostCertAlertsOnce(t *testing.T) {
	w := &hostCertWatch{alerted: map[string]string{}}
	st := func(state string) []HostCertStatus {
		return []HostCertStatus{{ResourceID: "r", Name: "db", State: state, Message: state}}
	}
	for i, c := range []struct {
		state string
		sev   string
		bad   int
	}{
		{HostCertNone, "", 0}, {HostCertOK, "", 0}, {HostCertExpiring, "WARN", 1}, {HostCertExpiring, "", 1},
		{HostCertExpired, "ERROR", 1}, {HostCertOK, "", 0}, {HostCertStale, "WARN", 1},
	} {
		alerts, bad := w.update(st(c.state))
		sev := ""
		if len(alerts) == 1 {
			sev = alerts[0].Severity
		}
		if len(alerts) > 1 || sev != c.sev || len(bad) != c.bad {
			t.Errorf("%d %s: alerts %v, bad %v", i, c.state, alerts, bad)
		}
	}
	w.update(nil)
	if len(w.alerted) != 0 {
		t.Errorf("a resource that went is remembered: %v", w.alerted)
	}
}
