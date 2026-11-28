package engine

import (
	"context"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/namewatch"
)

func TestEndpointNames(t *testing.T) {
	for ep, want := range map[string]string{"home.example.org:51820": "home.example.org", "Home.Example.org.:1": "home.example.org", "198.51.100.7:51820": "", "[2001:db8::1]:51820": "", "nonsense": ""} {
		h, _, ok := endpointHost(ep)
		if h != want || ok != (want != "") {
			t.Errorf("%s: %q %v", ep, h, ok)
		}
	}
	e := &Engine{}
	e.conf.dnsNames = namewatch.New(func(context.Context, string) ([]string, time.Duration, error) {
		return []string{"2001:db8::9", "198.51.100.9"}, time.Minute, nil
	})
	e.conf.dnsNames.Resolve(context.Background(), []string{"home.example.org"})
	if got := e.endpointResolved("home.example.org:51820"); got != "198.51.100.9:51820" {
		t.Fatalf("IPv4 first: %s", got)
	}
	if got := e.endpointResolved("198.51.100.7:51820"); got != "" {
		t.Fatalf("an address is not resolved: %s", got)
	}
}
