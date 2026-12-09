package wgrender

import (
	"context"
	"slices"
	"testing"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
)

// TestResourceRoutes: what a resource routes into a tunnel. A resource
// behind the proxy and one that follows lookups route nothing; a virtual
// one routes its virtual addresses; a direct one its target and every
// address its more targets name, through hosts, host groups and nested
// aliases (each object once, a loop ends), in CIDR form without repeats.
func TestResourceRoutes(t *testing.T) {
	s, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	for _, e := range []model.Entity{
		&model.Host{Meta: meta(60, "db1"), Addresses: []string{"10.70.0.1", "2001:db8::1"}},
		&model.Host{Meta: meta(61, "db2"), Addresses: []string{"10.70.0.2"}},
		&model.HostGroup{Meta: meta(62, "dbs"), Members: []model.ObjRef{{ID: id(60)}, {ID: id(61)}}},
		&model.Alias{Meta: meta(63, "lab-nets"), Type: "network", Entries: []string{"10.71.0.0/16"}},
		&model.Alias{Meta: meta(64, "lab"), Type: "network", Entries: []string{"10.70.0.1/32"}, Members: []model.Ref[model.Alias]{{ID: id(63)}}},
		&model.Alias{Meta: meta(65, "ports"), Type: "port", Entries: []string{"443"}},
	} {
		if _, err := s.Create(context.Background(), "test", e); err != nil {
			t.Fatalf("create %s: %v", e.GetMeta().Name, err)
		}
	}
	st := s.Current()
	cases := []struct {
		name string
		res  model.AccessResource
		want []string
	}{
		{"behind the proxy", model.AccessResource{Type: "https", Target: "10.70.0.9"}, nil},
		{"follows lookups", model.AccessResource{Type: "network", FollowLookups: true, Names: []string{"app.example.com"}}, nil},
		{"virtual", model.AccessResource{Type: "network", Reach: model.ReachVirtual, VirtualAddresses: []string{"100.64.0.5", "100.64.0.0/30"}},
			[]string{"100.64.0.0/30", "100.64.0.5/32"}},
		{"direct target only", model.AccessResource{Type: "network", Target: "10.70.0.9"}, []string{"10.70.0.9/32"}},
		{"more targets through objects", model.AccessResource{Type: "network", Target: "10.70.0.9", Targets: []model.Match{
			{Ref: id(62)}, {Ref: id(64)}, {Ref: id(62)}, {Ref: id(65)}, {Literal: "192.0.2.0/24"}, {Ref: id(61), Negate: true},
		}}, []string{"10.70.0.1/32", "10.70.0.2/32", "10.70.0.9/32", "10.71.0.0/16", "192.0.2.0/24", "2001:db8::1/128"}},
	}
	for _, c := range cases {
		if got := ResourceRoutes(st, &c.res); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}
