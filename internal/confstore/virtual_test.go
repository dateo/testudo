package confstore

import (
	"slices"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/model"
)

func resource(name string, names ...string) *model.AccessResource {
	return &model.AccessResource{Meta: model.Meta{Name: name}, Type: "network", Names: names, Target: "192.0.2.10", Protocol: "tcp", Ports: "22"}
}

func current[T model.Entity](t *testing.T, s *Store, kind model.Kind, id string) T {
	t.Helper()
	e, ok := s.Current().Get(kind, id)
	if !ok {
		t.Fatalf("%s %s is gone", kind, id)
	}
	return e.(T)
}

// TestVirtualAddresses: the first resource reached by a virtual address
// makes the access settings (the default IPv4 pool, a generated unique
// local /64); every such resource gets the lowest free address of each
// pool, keeps it across edits, and loses it when reached directly
// (ADR 0036, DA2).
func TestVirtualAddresses(t *testing.T) {
	s := open(t)

	direct := mustCreate(t, s, "a", resource("plain"))
	if len(direct.VirtualAddresses) != 0 || len(s.Current().List(model.KindAccessSettings)) != 0 {
		t.Fatalf("a resource without names stays direct and makes no settings: %+v", direct.VirtualAddresses)
	}

	db := mustCreate(t, s, "a", resource("db", "db1.corp.example"))
	settings := s.Current().List(model.KindAccessSettings)
	if len(settings) != 1 {
		t.Fatalf("settings: %d, want 1", len(settings))
	}
	set := settings[0].(*model.AccessSettings)
	if set.VirtualPoolV4 != "100.70.0.0/16" || !strings.HasPrefix(set.VirtualPoolV6, "fd") || !strings.HasSuffix(set.VirtualPoolV6, "::/64") {
		t.Fatalf("pools %q %q", set.VirtualPoolV4, set.VirtualPoolV6)
	}
	db = current[*model.AccessResource](t, s, model.KindAccessResource, db.ID)
	if len(db.VirtualAddresses) != 2 || db.VirtualAddresses[0] != "100.70.0.1" || !strings.HasSuffix(db.VirtualAddresses[1], "::1") {
		t.Fatalf("db: %v", db.VirtualAddresses)
	}

	// A write cannot set the address, and an edit keeps it.
	edit := model.Clone(db).(*model.AccessResource)
	edit.Ports, edit.VirtualAddresses = "22-23", []string{"100.70.9.9"}
	if _, err := s.Update(ctx, "a", edit, db.Version); err != nil {
		t.Fatal(err)
	}
	if got := current[*model.AccessResource](t, s, model.KindAccessResource, db.ID); !slices.Equal(got.VirtualAddresses, db.VirtualAddresses) {
		t.Fatalf("edit moved the address: %v -> %v", db.VirtualAddresses, got.VirtualAddresses)
	}

	// The next resource takes the next address; no second settings.
	web := mustCreate(t, s, "a", resource("web", "web.corp.example"))
	web = current[*model.AccessResource](t, s, model.KindAccessResource, web.ID)
	if web.VirtualAddresses[0] != "100.70.0.2" || len(s.Current().List(model.KindAccessSettings)) != 1 {
		t.Fatalf("web: %v", web.VirtualAddresses)
	}

	// Reached directly, it gives its addresses back.
	web2 := model.Clone(web).(*model.AccessResource)
	web2.Reach = model.ReachDirect
	if _, err := s.Update(ctx, "a", web2, web.Version); err != nil {
		t.Fatal(err)
	}
	if got := current[*model.AccessResource](t, s, model.KindAccessResource, web.ID); len(got.VirtualAddresses) != 0 {
		t.Fatalf("direct resource kept %v", got.VirtualAddresses)
	}

	// A new pool moves every resource outside it, as a change of its own.
	set = current[*model.AccessSettings](t, s, model.KindAccessSettings, set.ID)
	moved := model.Clone(set).(*model.AccessSettings)
	moved.VirtualPoolV4, moved.VirtualPoolV6 = "100.71.0.0/24", ""
	rec, err := s.Commit(ctx, "a", "new pool", []Op{{Type: OpUpdate, Kind: moved.Kind(), ID: moved.ID, Object: mustJSON(moved), IfMatch: set.Version}})
	if err != nil {
		t.Fatal(err)
	}
	if got := current[*model.AccessResource](t, s, model.KindAccessResource, db.ID); !slices.Equal(got.VirtualAddresses, []string{"100.71.0.1"}) {
		t.Fatalf("after the new pool: %v", got.VirtualAddresses)
	}
	var kinds []string
	for _, c := range rec.Changes {
		kinds = append(kinds, string(c.Kind)+":"+c.Name)
	}
	if !slices.Contains(kinds, "access_resource:db") {
		t.Fatalf("the record names no change of db: %v", kinds)
	}
}

// TestAccessChecks: the pool may not overlap the installation's networks,
// and there is one settings object.
func TestAccessChecks(t *testing.T) {
	s := open(t)
	mustCreate(t, s, "a", &model.Site{Meta: model.Meta{Name: "branch"}, Networks: []string{"100.70.4.0/24"}})
	if _, err := s.Create(ctx, "a", resource("db", "db1.corp.example")); err == nil || !strings.Contains(err.Error(), "overlaps site branch") {
		t.Fatalf("overlap with a tunnel: %v", err)
	}
	set := mustCreate(t, s, "a", &model.AccessSettings{Meta: model.Meta{Name: "access"}, VirtualPoolV4: "100.72.0.0/16"})
	mustCreate(t, s, "a", resource("db", "db1.corp.example"))
	if _, err := s.Create(ctx, "a", &model.AccessSettings{Meta: model.Meta{Name: "more"}}); err == nil || !strings.Contains(err.Error(), "one access settings") {
		t.Fatalf("second settings: %v", err)
	}
	bad := model.Clone(set).(*model.AccessSettings)
	bad.VirtualPoolV4 = "100.70.0.0/16"
	if _, err := s.Update(ctx, "a", bad, set.Version); err == nil || !strings.Contains(err.Error(), "overlaps") {
		t.Fatalf("pool onto the site: %v", err)
	}
}

// TestHTTPSResourceChecks: an https resource is offered on https proxy
// services, with a certificate that covers each of its names.
func TestHTTPSResourceChecks(t *testing.T) {
	s := open(t)
	wan := mustCreate(t, s, "a", &model.Zone{Meta: model.Meta{Name: "wan"}, DefaultAction: "drop"})
	svc := func(name, proto string, port int) *model.LBService {
		return mustCreate(t, s, "a", &model.LBService{Meta: model.Meta{Name: name}, Enabled: true, Zone: model.Ref[model.Zone]{ID: wan.ID}, Port: port, Protocol: proto, Mode: "proxy"})
	}
	https, tcp := svc("https", "https", 443), svc("tls", "tcp", 8443)
	cert := mustCreate(t, s, "a", &model.Certificate{Meta: model.Meta{Name: "corp"}, Source: "internal_ca", Domains: []string{"*.corp.example", "corp.example"},
		ChainPEM: "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n", KeyRef: "cert-corp"})
	wiki := func(listener string, names ...string) *model.AccessResource {
		return &model.AccessResource{Meta: model.Meta{Name: "wiki"}, Type: "https", Target: "10.50.0.30", Names: names, Protocol: "tcp", Ports: "8080",
			Listeners: []model.Ref[model.LBService]{{ID: listener}}, Certificate: model.Ref[model.Certificate]{ID: cert.ID}}
	}
	for _, c := range []struct {
		r    *model.AccessResource
		want string
	}{
		{wiki(tcp.ID, "wiki.corp.example"), `service "tls" is not an https service`},
		{wiki(https.ID, "a.b.corp.example"), `does not cover a.b.corp.example`},
		{wiki(https.ID, "wiki.other.example"), `does not cover wiki.other.example`},
	} {
		if _, err := s.Create(ctx, "a", c.r); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v: %v, want %q", c.r.Names, err, c.want)
		}
	}
	mustCreate(t, s, "a", wiki(https.ID, "wiki.corp.example", "corp.example"))
}
