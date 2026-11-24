package lbstage

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/noahzmr/testudo/internal/lbrender"
)

// A node that becomes the active one of its pair gets its partner's copy
// into its own ACME store, once, so its proxy renews that certificate
// instead of ordering a new one.
func TestSeedStoresPutsTheCopyIntoTheStore(t *testing.T) {
	dir, sec := t.TempDir(), t.TempDir()
	os.WriteFile(filepath.Join(sec, lbrender.ACMECertRef("c1")), []byte("CERT"), 0o600)
	os.WriteFile(filepath.Join(sec, lbrender.ACMEKeyRef("c1")), []byte("KEY"), 0o600)
	store := filepath.Join(dir, "acme.json")
	os.WriteFile(store, []byte(`{"acme-http-01": {"Account": {"Email": "o@example.com"}, "Certificates": null}}`), 0o600)
	s := &Stage{Dir: dir, SecretsDir: sec}
	res := lbrender.Result{ACME: []lbrender.ACMECert{{ID: "c1", Resolver: "acme-http-01", Store: store, Domains: []string{"a.example.com", "b.example.com"}}}}
	changed, err := s.seedStores(res)
	if err != nil || !changed {
		t.Fatalf("seed: changed=%v err=%v", changed, err)
	}
	var got map[string]struct {
		Account      map[string]any
		Certificates []struct {
			Domain struct {
				Main string
				Sans []string
			} `json:"domain"`
			Certificate, Key string
		}
	}
	raw, _ := os.ReadFile(store)
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	r := got["acme-http-01"]
	if r.Account["Email"] != "o@example.com" || len(r.Certificates) != 1 {
		t.Fatalf("store: %s", raw)
	}
	c := r.Certificates[0]
	cert, _ := base64.StdEncoding.DecodeString(c.Certificate)
	key, _ := base64.StdEncoding.DecodeString(c.Key)
	if c.Domain.Main != "a.example.com" || len(c.Domain.Sans) != 1 || string(cert) != "CERT" || string(key) != "KEY" {
		t.Fatalf("seeded entry: %+v", c)
	}
	if fi, _ := os.Stat(store); fi.Mode().Perm() != 0o600 {
		t.Errorf("store mode %v", fi.Mode().Perm())
	}
	if changed, err := s.seedStores(res); err != nil || changed {
		t.Errorf("a second seed changed the store again: %v %v", changed, err)
	}
	// Without a copy nothing happens.
	other := lbrender.Result{ACME: []lbrender.ACMECert{{ID: "c2", Resolver: "acme-http-01", Store: store, Domains: []string{"c.example.com"}}}}
	if changed, _ := s.seedStores(other); changed {
		t.Error("seeded without a copy")
	}
}
