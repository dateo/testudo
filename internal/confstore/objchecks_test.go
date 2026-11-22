package confstore

import (
	"context"
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/model"
)

func TestObjectChecks(t *testing.T) {
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	g := model.Meta{Scope: model.ScopeGlobal}
	meta := func(n int, name string) model.Meta { m := g; m.ID, m.Name = rid(n), name; return m }
	for name, c := range map[string]struct {
		e    model.Entity
		want string
	}{
		"empty host":   {&model.Host{Meta: meta(1, "nothing")}, "needs an address"},
		"ports":        {&model.Service{Meta: meta(2, "ping"), Protocol: "icmp", Ports: []string{"80"}}, "has no ports"},
		"icmp on tcp":  {&model.Service{Meta: meta(3, "web"), Protocol: "tcp", Ports: []string{"443"}, ICMPType: "echo-request"}, "ICMP type"},
		"not in there": {&model.ServiceGroup{Meta: meta(4, "basics"), Catalog: []string{"Gopher+"}}, "not in the service catalogue"},
	} {
		if _, err := store.Create(ctx, "t", c.e); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
	}
	// A group that would contain itself.
	if _, err := store.Create(ctx, "t", &model.HostGroup{Meta: meta(10, "a")}); err != nil {
		t.Fatal(err)
	}
	b, err := store.Create(ctx, "t", &model.HostGroup{Meta: meta(11, "b"), Members: []model.ObjRef{{ID: rid(10)}}})
	if err != nil {
		t.Fatal(err)
	}
	a, _ := store.Current().Get(model.KindHostGroup, rid(10))
	a.(*model.HostGroup).Members = []model.ObjRef{{ID: b.GetMeta().ID}}
	if _, err := store.Update(ctx, "t", a, a.GetMeta().Version); err == nil || !strings.Contains(err.Error(), "contains itself") {
		t.Errorf("a cycle: %v", err)
	}
	// Good ones, and a host group that references a host by any kind.
	for _, e := range []model.Entity{
		&model.Host{Meta: meta(20, "nas"), Addresses: []string{"10.1.0.10"}, FQDNs: []string{"nas.example.org"}},
		&model.Service{Meta: meta(21, "smb"), Protocol: "tcp", Ports: []string{"445"}, Hosts: []model.ObjRef{{ID: rid(20)}}},
		&model.ServiceGroup{Meta: meta(22, "files"), Members: []model.ObjRef{{ID: rid(21)}}, Catalog: []string{"HTTPS"}},
		&model.HostGroup{Meta: meta(23, "servers"), Members: []model.ObjRef{{ID: rid(20)}}},
	} {
		if _, err := store.Create(ctx, "t", e); err != nil {
			t.Fatalf("%s: %v", e.GetMeta().Name, err)
		}
	}
	used := store.Current().UsedBy(model.KindHost, rid(20))
	if len(used) != 2 {
		t.Errorf("the host is used by the service and the group: %+v", used)
	}
	if _, err := store.Create(ctx, "t", &model.HostGroup{Meta: meta(24, "bad"), Members: []model.ObjRef{{ID: rid(21)}}}); err == nil {
		t.Error("a host group took a service as a member")
	}
}
