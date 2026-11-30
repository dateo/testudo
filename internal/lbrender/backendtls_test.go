package lbrender

import (
	"strings"
	"testing"

	"github.com/noahzmr/testudo/internal/model"
)

const testPEM = "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n"

// TestBackendTLS: a pool can speak HTTPS to its backends (issue #12):
// checked against an external authority or one of the appliance's, or
// without the check when asked to; an https resource passes it on to its
// pool; a TCP service refuses it.
func TestBackendTLS(t *testing.T) {
	tlsPool := func(n int, name, mode, ca, server string) *model.LBBackendPool {
		p := &model.LBBackendPool{Meta: meta(n, name), Algorithm: "weighted_round_robin", HealthCheck: model.LBHealthCheck{Type: "none"},
			Backends: []model.LBBackend{{Address: "10.50.0.9:8443"}}, BackendTLS: mode, BackendServerName: server}
		if ca != "" {
			p.BackendCA = model.Ref[model.CertificateAuthority]{ID: ca}
		}
		return p
	}
	httpsSvc := service(31, "https", "https", 443)
	router := func(n int, name, host string, p int) *model.LBRouter {
		return &model.LBRouter{Meta: meta(n, name), Enabled: true, Service: svc(31), Hosts: []string{host}, TLS: "terminate",
			Certificate: model.Ref[model.Certificate]{ID: id(50)}, Pool: pool(p)}
	}
	st := build(t, httpsSvc,
		&model.Certificate{Meta: meta(50, "internal"), Source: "internal_ca", Domains: []string{"*.corp.example"}, ChainPEM: testPEM, KeyRef: "cert-corp"},
		&model.CertificateAuthority{Meta: meta(60, "corp-root"), Source: "external", ChainPEM: testPEM},
		&model.CertificateAuthority{Meta: meta(61, "own"), Source: "testudo", Authority: "nac"},
		tlsPool(70, "ext", "verify", id(60), "app.internal"),
		tlsPool(71, "own", "verify", id(61), ""),
		tlsPool(72, "system", "verify", "", ""),
		tlsPool(73, "selfsigned", "skip_verify", "", ""),
		router(80, "ext", "ext.corp.example", 70), router(81, "own", "own.corp.example", 71),
		router(82, "system", "system.corp.example", 72), router(83, "selfsigned", "self.corp.example", 73),
		&model.AccessResource{Meta: meta(90, "wiki"), Type: "https", Target: "10.50.0.30", Names: []string{"wiki.corp.example"}, Protocol: "tcp", Ports: "8443",
			Listeners: []model.Ref[model.LBService]{svc(31)}, Certificate: model.Ref[model.Certificate]{ID: id(50)},
			BackendTLS: "verify", BackendServerName: "wiki.internal"},
	)
	o := opts()
	asked := ""
	o.AuthorityPEM = func(name string) (string, error) { asked = name; return testPEM, nil }
	res, err := Render(st, o)
	if err != nil {
		t.Fatal(err)
	}
	dyn := res.Files[DynamicFile]
	for _, want := range []string{
		"url: https://10.50.0.9:8443",
		"url: https://10.50.0.30:8443",
		"serverName: app.internal",
		"serverName: wiki.internal",
		"insecureSkipVerify: true",
		"serversTransport: tls-ext-",
		"/var/lib/testudo/proxy/backend-ca-",
	} {
		if !strings.Contains(dyn, want) {
			t.Errorf("dynamic configuration lacks %q:\n%s", want, dyn)
		}
	}
	if asked != "nac" {
		t.Errorf("the appliance's authority asked: %q", asked)
	}
	var files int
	for f, pem := range res.Files {
		if strings.HasPrefix(f, "backend-ca-") && pem == testPEM {
			files++
		}
	}
	if files != 2 {
		t.Errorf("%d authority files, want 2 (the external and the appliance's)", files)
	}
	// The system's authorities: a transport without rootCAs.
	if strings.Count(dyn, "rootCAs") != 2 {
		t.Errorf("rootCAs: %d, want 2", strings.Count(dyn, "rootCAs"))
	}

	// Without a reader for the appliance's authorities, that pool fails.
	if _, err := Render(st, opts()); err == nil || !strings.Contains(err.Error(), "not readable here") {
		t.Errorf("without AuthorityPEM: %v", err)
	}

	// A TCP service passes TLS through: HTTPS to its backends is refused.
	tcp := service(32, "tls", "tcp", 8443)
	tcp.DefaultPool = pool(73)
	st2 := build(t, tlsPool(73, "selfsigned", "skip_verify", "", ""), tcp)
	if _, err := Render(st2, opts()); err == nil || !strings.Contains(err.Error(), "HTTP services") {
		t.Errorf("a tcp service with HTTPS to its backends: %v", err)
	}
}
