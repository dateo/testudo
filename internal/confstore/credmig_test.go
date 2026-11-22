package confstore

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/model"
)

// TestSourceTokensMoveIntoCredentials: inline keys become credentials
// whose values went to the secret store, the sources reference them and
// keep no key, and a second run changes nothing.
func TestSourceTokensMoveIntoCredentials(t *testing.T) {
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	op := func(kind model.Kind, e model.Entity) Op {
		js, _ := json.Marshal(e)
		return Op{Type: OpCreate, Kind: kind, ID: e.GetMeta().ID, Object: js}
	}
	ops := []Op{
		op(model.KindIntelSource, &model.IntelSource{Meta: model.Meta{ID: rid(1), Name: "feed"}, Importer: "addresses",
			URL: "https://intel.example.com/list?key={token}", Token: "s3cret"}),
		op(model.KindIntelSource, &model.IntelSource{Meta: model.Meta{ID: rid(2), Name: "geo"}, Importer: "mmdb",
			URL: "https://geo.example.com/db?user={token}", Token: "acct:pw"}),
		op(model.KindIntelSource, &model.IntelSource{Meta: model.Meta{ID: rid(3), Name: "open"}, Importer: "addresses",
			URL: "https://open.example.com/list"}),
		op(model.KindIPSRuleSource, &model.IPSRuleSource{Meta: model.Meta{ID: rid(4), Name: "feed"}, URL: "https://rules.example.com/{token}.tar.gz", Token: "oink"}),
	}
	// A source that never had its key; written before the check existed.
	never := &model.IntelSource{Meta: model.Meta{ID: rid(5), Name: "never"}, Importer: "addresses", URL: "https://k.example.com/{token}", Enabled: true}
	if _, err := store.Commit(ctx, "test", "a source without its key", []Op{op(model.KindIntelSource, never)}); err == nil {
		t.Fatal("an enabled source without the key its URL takes was accepted")
	}
	never.Enabled = false
	ops = append(ops, op(model.KindIntelSource, never))
	if _, err := store.Commit(ctx, "test", "sources", ops); err != nil {
		t.Fatal(err)
	}
	put := map[string]string{}
	n, err := store.MoveSecrets(ctx, func(id string, v []byte) error { put[id] = string(v); return nil })
	if err != nil || n != 3 {
		t.Fatalf("moved %d: %v", n, err)
	}
	st := store.Current()
	names := map[string]bool{}
	check := func(kind model.Kind, id, wantType, wantValue string) {
		t.Helper()
		e, _ := st.Get(kind, id)
		var cred model.Ref[model.Credential]
		switch s := e.(type) {
		case *model.IntelSource:
			if s.Token != "" {
				t.Errorf("%s still keeps its token", s.Name)
			}
			cred = s.Credential
		case *model.IPSRuleSource:
			if s.Token != "" {
				t.Errorf("%s still keeps its token", s.Name)
			}
			cred = s.Credential
		}
		c, ok := st.Get(model.KindCredential, cred.ID)
		if !ok {
			t.Fatalf("%s references no credential", e.GetMeta().Name)
		}
		cr := c.(*model.Credential)
		if cr.Type != wantType || !cr.ValueSet || put[cr.ID] != wantValue || names[cr.Name] {
			t.Errorf("%s: %+v, value %q", e.GetMeta().Name, cr, put[cr.ID])
		}
		names[cr.Name] = true
	}
	check(model.KindIntelSource, rid(1), "bearer", "s3cret")
	check(model.KindIntelSource, rid(2), "basic", "pw")
	check(model.KindIPSRuleSource, rid(4), "bearer", "oink")
	if e, _ := st.Get(model.KindIntelSource, rid(3)); e.(*model.IntelSource).Credential.ID != "" {
		t.Error("a source without a key got a credential")
	}
	if n, err := store.MoveSecrets(ctx, func(string, []byte) error { t.Error("a second run wrote a value"); return nil }); n != 0 || err != nil {
		t.Errorf("second run: %d %v", n, err)
	}
}

// TestStateWithSecrets: the renderers' view has each secret from its
// credential, an override's from the credential the override names, and
// the stored state stays without them.
func TestStateWithSecrets(t *testing.T) {
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	op := func(kind model.Kind, e model.Entity) Op {
		js, _ := json.Marshal(e)
		return Op{Type: OpCreate, Kind: kind, ID: e.GetMeta().ID, Object: js}
	}
	site := &model.Site{Meta: model.Meta{ID: rid(1), Name: "hq"}}
	node := model.SiteScope(rid(1))
	ldap := &model.LDAPDirectory{Meta: model.Meta{ID: rid(4), Name: "corp", Overrides: []model.Override{{Scope: node, Values: map[string]any{"credential": rid(3)}}}},
		URL: "ldaps://dc.example.com", BindDN: "cn=svc", UserBase: "dc=example,dc=com", Credential: model.Ref[model.Credential]{ID: rid(2)}, Enabled: true}
	if _, err := store.Commit(context.Background(), "test", "objects", []Op{op(model.KindSite, site),
		op(model.KindCredential, &model.Credential{Meta: model.Meta{ID: rid(2), Name: "bind"}, Type: "password", ValueSet: true}),
		op(model.KindCredential, &model.Credential{Meta: model.Meta{ID: rid(3), Name: "bind-node"}, Type: "password", ValueSet: true}),
		op(model.KindLDAPDirectory, ldap)}); err != nil {
		t.Fatal(err)
	}
	values := map[string]string{rid(2): "base-pw", rid(3): "node-pw"}
	st := store.Current()
	hyd := st.WithSecrets(func(id string) ([]byte, error) { return []byte(values[id]), nil })
	got, _ := hyd.Get(model.KindLDAPDirectory, rid(4))
	if got.(*model.LDAPDirectory).BindPassword != "base-pw" {
		t.Errorf("base: %q", got.(*model.LDAPDirectory).BindPassword)
	}
	eff, _, _ := model.Effective(got, rid(1), "")
	if eff.(*model.LDAPDirectory).BindPassword != "node-pw" {
		t.Errorf("site override: %q", eff.(*model.LDAPDirectory).BindPassword)
	}
	if plain, _ := st.Get(model.KindLDAPDirectory, rid(4)); plain.(*model.LDAPDirectory).BindPassword != "" {
		t.Error("the stored state got the secret")
	}
}

// TestInlineSecretsMoveIntoCredentials: a directory's password and a
// site override of it each become a credential the object or the override
// names, and the stored objects keep no secret.
func TestInlineSecretsMoveIntoCredentials(t *testing.T) {
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	op := func(kind model.Kind, e model.Entity) Op {
		js, _ := json.Marshal(e)
		return Op{Type: OpCreate, Kind: kind, ID: e.GetMeta().ID, Object: js}
	}
	site := &model.Site{Meta: model.Meta{ID: rid(1), Name: "hq"}}
	ldap := &model.LDAPDirectory{Meta: model.Meta{ID: rid(4), Name: "corp",
		Overrides: []model.Override{{Scope: model.SiteScope(rid(1)), Values: map[string]any{"bind_password": "site-pw", "order": 2}}}},
		URL: "ldaps://dc.example.com", BindDN: "cn=svc", UserBase: "dc=example,dc=com", BindPassword: "base-pw", Enabled: true}
	ctx := context.Background()
	if _, err := store.Commit(ctx, "test", "objects", []Op{op(model.KindSite, site), op(model.KindLDAPDirectory, ldap)}); err != nil {
		t.Fatal(err)
	}
	put := map[string]string{}
	if n, err := store.MoveSecrets(ctx, func(id string, v []byte) error { put[id] = string(v); return nil }); n != 1 || err != nil {
		t.Fatalf("moved %d: %v", n, err)
	}
	e, _ := store.Current().Get(model.KindLDAPDirectory, rid(4))
	d := e.(*model.LDAPDirectory)
	over := d.Overrides[0].Values
	if d.BindPassword != "" || put[d.Credential.ID] != "base-pw" || over["bind_password"] != nil || put[over["credential"].(string)] != "site-pw" || over["order"] == nil {
		t.Errorf("after the move: %+v, overrides %v, values %v", d, over, put)
	}
	if bytes, _ := json.Marshal(store.Current().List(model.KindLDAPDirectory)); strings.Contains(string(bytes), "-pw") {
		t.Error("a secret stayed in the model")
	}
}
