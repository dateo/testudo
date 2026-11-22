package xdpstage

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/netops"
	"github.com/noahzmr/testudo/internal/xdp"
)

type fake struct{ last netops.XDPSpec }

func (f *fake) SyncXDP(s netops.XDPSpec) error { f.last = s; return nil }
func (f *fake) XDPStatus() (xdp.Status, error) { return xdp.Status{}, nil }

func id(n int) string { return fmt.Sprintf("00000000-0000-4000-8000-%012d", n) }

func TestStage(t *testing.T) {
	s, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	static := &model.Alias{Meta: model.Meta{ID: id(1), Name: "static"}, Type: "network", Entries: []string{"192.0.2.0/24"}}
	feed := &model.Alias{Meta: model.Meta{ID: id(2), Name: "feed"}, Type: "intel", Entries: []string{"category:attacker"}}
	f := &model.XDPFilter{Meta: model.Meta{ID: id(3), Name: "uplink"}, Enabled: true, Interfaces: model.IfaceNames("wan0"),
		Aliases: []model.Ref[model.Alias]{{ID: id(1)}, {ID: id(2)}}}
	for _, e := range []model.Entity{static, feed, f} {
		if _, err := s.Create(ctx, "test", e); err != nil {
			t.Fatal(err)
		}
	}
	elements := map[string][]string{id(2): {"198.51.100.0/24"}}
	r := &fake{}
	st := &Stage{Runner: r, State: s.Current, Elements: func(*confstore.State) map[string][]string { return elements }}
	raw, err := st.Render(s.Current())
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Apply(ctx, raw); err != nil {
		t.Fatal(err)
	}
	if r.last.Interfaces[0].Name != "wan0" || !slices.Equal(r.last.Networks, []string{"192.0.2.0/24", "198.51.100.0/24"}) {
		t.Errorf("spec %+v", r.last)
	}
	// The intel content changes: a refresh carries it.
	elements = map[string][]string{id(2): {"203.0.113.0/24"}}
	if err := st.Refresh(s.Current()); err != nil || !slices.Contains(r.last.Networks, "203.0.113.0/24") {
		t.Errorf("refresh %+v %v", r.last, err)
	}
	// A static entry changes: the artifact does, so the change applies.
	cur, _ := s.Current().Get(model.KindAlias, id(1))
	upd := *cur.(*model.Alias)
	upd.Entries = []string{"192.0.2.0/25"}
	if _, err := s.Update(ctx, "test", &upd, upd.Version); err != nil {
		t.Fatal(err)
	}
	raw2, err := st.Render(s.Current())
	if err != nil || string(raw2) == string(raw) {
		t.Errorf("a static change left the artifact as it was: %v", err)
	}
	// Disabled: released.
	cf, _ := s.Current().Get(model.KindXDPFilter, id(3))
	off := *cf.(*model.XDPFilter)
	off.Enabled = false
	if _, err := s.Update(ctx, "test", &off, off.Version); err != nil {
		t.Fatal(err)
	}
	raw3, _ := st.Render(s.Current())
	if err := st.Apply(ctx, raw3); err != nil || len(r.last.Interfaces) != 0 {
		t.Errorf("disabled: %+v %v", r.last, err)
	}
}

// TestPortsAndRate: the node's filters' ports go together, the strictest
// rate wins, and a filter that drops nothing is refused.
func TestPortsAndRate(t *testing.T) {
	s, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	for _, e := range []model.Entity{
		&model.XDPFilter{Meta: model.Meta{ID: id(1), Name: "a"}, Enabled: true, Interfaces: model.IfaceNames("wan0"),
			TCPPorts: []string{"23", "135-139"}, UDPSourcePorts: []string{"11211"}, SYNRate: 50},
		&model.XDPFilter{Meta: model.Meta{ID: id(2), Name: "b"}, Enabled: true, Interfaces: model.IfaceNames("wan1"),
			TCPPorts: []string{"23"}, UDPPorts: []string{"1900"}, SYNRate: 20},
	} {
		if _, err := s.Create(ctx, "test", e); err != nil {
			t.Fatal(err)
		}
	}
	r := &fake{}
	st := &Stage{Runner: r, State: s.Current}
	raw, err := st.Render(s.Current())
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Apply(ctx, raw); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(r.last.Ports, []string{"tcp/135-139", "tcp/23", "udp/1900"}) || !slices.Equal(r.last.SourcePorts, []string{"udp/11211"}) ||
		r.last.SYNRate != 20 || len(r.last.Interfaces) != 2 {
		t.Errorf("spec %+v", r.last)
	}
	if _, err := s.Create(ctx, "test", &model.XDPFilter{Meta: model.Meta{ID: id(3), Name: "empty"}, Enabled: true, Interfaces: model.IfaceNames("wan2")}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Render(s.Current()); err == nil {
		t.Error("a filter that drops nothing was accepted")
	}
}
