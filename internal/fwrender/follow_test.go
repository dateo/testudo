package fwrender

import (
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/model"
)

// J11 of docs/development/testing/journeys.md: a port forward to a host leads to
// the host's address as it is now (ADR I3).
func TestPortForwardFollowsItsHost(t *testing.T) {
	f := full(t)
	f.add(
		&model.Host{Meta: meta(90, "web"), Addresses: []string{"192.0.2.44"}},
		&model.NATRule{Meta: meta(91, "to-web"), Enabled: true, Sequence: 10, Type: "dnat", Zone: zone(wan), Protocol: "tcp",
			Port: "443", TranslateHost: model.Ref[model.Host]{ID: id(90)}, TranslatePort: "8443"},
	)
	out := f.render(opts())
	if !strings.Contains(out, "dnat ip to 192.0.2.44:8443") {
		t.Fatalf("the forward does not lead to the host's address:\n%s", out)
	}
}
