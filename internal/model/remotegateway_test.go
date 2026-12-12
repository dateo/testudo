package model

import (
	"sort"
	"strings"
	"testing"
)

func TestRemoteGatewayRules(t *testing.T) {
	ext := func(g RemoteGateway) RemoteGateway {
		g.Mode, g.Enabled = GatewayExternal, true
		if g.URL == "" {
			g.URL = "https://guac.example/guacamole"
		}
		if g.APIUser == "" {
			g.APIUser = "api"
		}
		if g.APICredential.ID == "" {
			g.APICredential = Ref[Credential]{ID: "c"}
		}
		return g
	}
	for _, c := range []struct {
		name string
		g    RemoteGateway
		want string // field:rule, sorted, comma-separated
	}{
		{"managed, defaults", RemoteGateway{Mode: GatewayManaged}, ""},
		{"managed, recorded", RemoteGateway{Mode: GatewayManaged, Recording: true, RetentionDays: 30, RetentionMB: 4096, Typescript: true}, ""},
		{"managed on loopback v6", RemoteGateway{Mode: GatewayManaged, Listen: "[::1]:4822"}, ""},
		{"managed on a zone", RemoteGateway{Mode: GatewayManaged, Listen: "192.168.1.1:4822"}, "listen:loopback"},
		{"recording without retention", RemoteGateway{Mode: GatewayManaged, Recording: true}, "retention_days:required"},
		{"retention without recording", RemoteGateway{Mode: GatewayManaged, RetentionDays: 3}, "recording:gateway_recording"},
		{"typescript without recording", RemoteGateway{Mode: GatewayManaged, Typescript: true}, "typescript:gateway_recording"},
		{"managed with a URL", RemoteGateway{Mode: GatewayManaged, URL: "https://x", Trust: Ref[CertificateAuthority]{ID: "ca"}}, "trust:gateway_mode,url:gateway_mode"},
		{"external", ext(RemoteGateway{}), ""},
		{"external over http to loopback", ext(RemoteGateway{URL: "http://127.0.0.1:8080/guacamole"}), ""},
		{"external over http", ext(RemoteGateway{URL: "http://guac.example"}), "url:https"},
		{"external with recording", ext(RemoteGateway{Recording: true, MaxSessions: 3}), "max_sessions:gateway_mode,recording:gateway_mode"},
		{"external without an account", RemoteGateway{Mode: GatewayExternal, Enabled: true, URL: "https://g"}, "api_credential:required,api_user:required"},
		{"external, disabled, waiting for its account", RemoteGateway{Mode: GatewayExternal, URL: "https://g"}, ""},
		{"external without a URL", RemoteGateway{Mode: GatewayExternal}, "url:required"},
	} {
		var got []string
		for _, e := range c.g.Rules() {
			got = append(got, e.Field+":"+e.Rule)
		}
		sort.Strings(got)
		if g := strings.Join(got, ","); g != c.want {
			t.Errorf("%s: %s, want %s", c.name, g, c.want)
		}
	}
}

func TestRemoteGatewayDefaults(t *testing.T) {
	g := RemoteGateway{Mode: GatewayManaged}
	if g.GuacdAddr() != "127.0.0.1:4822" || g.Idle() != DefaultGatewayIdle {
		t.Fatal(g.GuacdAddr(), g.Idle())
	}
	if total, per := g.SessionLimits(); total != 32 || per != 4 {
		t.Fatal(total, per)
	}
	g = RemoteGateway{Listen: "127.0.0.2:5000", IdleTimeout: "2m", MaxSessions: 5, MaxPerUser: 1}
	if total, per := g.SessionLimits(); g.GuacdAddr() != "127.0.0.2:5000" || g.Idle().Minutes() != 2 || total != 5 || per != 1 {
		t.Fatal(g)
	}
}
