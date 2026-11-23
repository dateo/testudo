package dirauth

import (
	"context"
	"errors"
	"net"
	"testing"
)

// A server named by its host goes through the resolver given; an
// address does not.
func TestResolveHostPort(t *testing.T) {
	asked := false
	r := &net.Resolver{PreferGo: true, Dial: func(context.Context, string, string) (net.Conn, error) {
		asked = true
		return nil, errors.New("no resolver here")
	}}
	ctx := context.Background()
	if got, err := resolveHostPort(ctx, nil, "radius.example:1812"); got != "radius.example:1812" || err != nil {
		t.Errorf("no resolver: %q %v", got, err)
	}
	if got, err := resolveHostPort(ctx, r, "192.0.2.7:1812"); got != "192.0.2.7:1812" || err != nil || asked {
		t.Errorf("an address: %q %v asked=%v", got, err, asked)
	}
	if _, err := resolveHostPort(ctx, r, "radius.example:1812"); err == nil || !asked {
		t.Errorf("a name: %v asked=%v", err, asked)
	}
}
