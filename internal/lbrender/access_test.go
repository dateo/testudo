package lbrender

import (
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/model"
)

// TestAccessHTTPSResource: an https resource of the access layer becomes a
// router per proxy service it is offered on, for its names, with its
// certificate, to its one backend, behind the grant check for that
// resource (docs/decisions/0036-access-by-name.md, DA4).
func TestAccessHTTPSResource(t *testing.T) {
	vpn := service(80, "vpn-https", "https", 443)
	vpn.Address = "10.8.0.1"
	st := build(t, service(31, "https", "https", 443), vpn,
		&model.Certificate{Meta: meta(50, "internal"), Source: "internal_ca", Domains: []string{"*.corp.example"},
			ChainPEM: "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n", KeyRef: "cert-corp"},
		&model.AccessResource{Meta: meta(90, "wiki"), Type: "https", Target: "10.50.0.30", Names: []string{"wiki.corp.example"},
			Protocol: "tcp", Ports: "8080", Listeners: []model.Ref[model.LBService]{svc(31), svc(80)},
			Certificate: model.Ref[model.Certificate]{ID: id(50)}},
	)
	res, err := Render(st, opts())
	if err != nil {
		t.Fatal(err)
	}
	dyn := res.Files[DynamicFile]
	for _, want := range []string{
		"http://10.50.0.30:8080",
		"Host(`wiki.corp.example`)",
		"address: http://127.0.0.1:8080/api/v1/forward-auth?resource=" + id(90),
		"- X-Testudo-Grant",
	} {
		if !strings.Contains(dyn, want) {
			t.Errorf("dynamic configuration lacks %q:\n%s", want, dyn)
		}
	}
	// One router per service, both counted as the resource's.
	var routers int
	for _, rid := range res.Routers {
		if strings.HasPrefix(rid, id(90)+"/") {
			routers++
		}
	}
	if routers != 2 {
		t.Errorf("%d routers for the resource, want 2: %v", routers, res.Routers)
	}
}
