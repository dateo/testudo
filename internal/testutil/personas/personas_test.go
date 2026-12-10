package personas

import (
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/dateo/testudo/internal/authz"
	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/model"
)

// A check is "<action> <resource>@<scope>", the scope a site's name or
// "global": "create firewall.filter_rule@hamburg-branch".
type expect struct {
	err  error
	can  []string
	cant []string
}

// The claims of personas.md that the permission model decides.
var expectations = map[string]expect{
	"P01": {can: []string{"create iam.user@global", "update settings.node_settings@global", "create firewall.filter_rule@berlin-hq"}},
	"P02": {
		can:  []string{"create firewall.filter_rule@global", "create firewall.nat_rule@berlin-hq", "create vpn.wg_peer@global", "create objects.host@hamburg-branch", "view access.access_grant@global"},
		cant: []string{"update objects.credential@global", "credential.use objects.credential@global", "create iam.user@global", "update iam.role@global", "update settings.node_settings@global"},
	},
	"P03": {
		can:  []string{"create firewall.filter_rule@global", "create firewall.alias@global", "create objects.host@global"},
		cant: []string{"update interfaces.interface@berlin-hq", "create routing.route@global", "create vpn.wg_tunnel@global", "update access.access_grant@global"},
	},
	"P04": {
		can:  []string{"update interfaces.interface@berlin-hq", "create routing.route@global", "create vpn.wg_tunnel@global"},
		cant: []string{"create firewall.filter_rule@global", "update access.access_grant@global"},
	},
	"P05": {
		can:  []string{"create firewall.filter_rule@hamburg-branch", "create objects.host@hamburg-branch", "view firewall.alias@global"},
		cant: []string{"create firewall.filter_rule@global", "create firewall.filter_rule@berlin-hq", "view firewall.filter_rule@berlin-hq", "view objects.host@customer-acme"},
	},
	"P06": {
		can:  []string{"view firewall.filter_rule@customer-acme", "create firewall.filter_rule@customer-acme", "create access.voucher_batch@customer-acme", "view firewall.alias@global"},
		cant: []string{"view firewall.filter_rule@berlin-hq", "create firewall.filter_rule@global", "view.personal iam.user@global"},
	},
	"P07": {
		can:  []string{"update access.access_grant@global", "delete access.access_grant@global", "view firewall.filter_rule@global"},
		cant: []string{"create firewall.filter_rule@global", "create routing.route@global"},
	},
	"P08": {
		can:  []string{"view firewall.filter_rule@global", "capture.start firewall.filter_rule@global", "scan.start discovery.network_device@global"},
		cant: []string{"create firewall.filter_rule@global", "update firewall.filter_rule@global"},
	},
	"P09": {
		can:  []string{"update nac.nac_policy@global", "nac.reauthenticate nac.nac_endpoint@global", "nac.quarantine nac.nac_endpoint@global"},
		cant: []string{"create firewall.filter_rule@global", "create vpn.wg_peer@global"},
	},
	"P10": {
		can:  []string{"view firewall.filter_rule@global", "view access.access_grant@global"},
		cant: []string{"create firewall.filter_rule@global"},
	},
	"P11": {
		can:  []string{"view iam.user@global", "view.personal iam.user@global", "view access.access_grant@global"},
		cant: []string{"create firewall.filter_rule@global", "update iam.user@global"},
	},
	"P12": {
		can:  []string{"view access.voucher_batch@berlin-hq", "create access.voucher_batch@berlin-hq", "export access.voucher_batch@berlin-hq", "view access.captive_portal@berlin-hq"},
		cant: []string{"create access.voucher_batch@hamburg-branch", "view firewall.filter_rule@berlin-hq", "update access.captive_portal@berlin-hq"},
	},
	"P13": {err: identity.ErrNoRole},
	"P14": {cant: []string{"view firewall.filter_rule@global", "view vpn.wg_peer@global"}},
	"P15": {cant: []string{"view firewall.filter_rule@global", "view access.access_resource@global"}},
	"P18": {can: []string{"create iam.user@global", "update firewall.firewall_policy@global"}},
	"P20": {err: identity.ErrDisabled},
	"P21": {err: identity.ErrNoRole},
}

func TestPersonasHaveWhatTheDocSays(t *testing.T) {
	w := Load(t)
	for _, p := range All {
		e, ok := expectations[p.ID]
		if !ok {
			continue
		}
		pr, err := w.SignIn(t, p.ID)
		if !errors.Is(err, e.err) {
			t.Errorf("%s %s: sign-in error %v, want %v", p.ID, p.Name, err, e.err)
			continue
		}
		for _, c := range e.can {
			if d := w.decide(t, pr, c); !d.Allow {
				t.Errorf("%s %s may not %s: %s", p.ID, p.Name, c, d.Reason)
			}
		}
		for _, c := range e.cant {
			if d := w.decide(t, pr, c); d.Allow {
				t.Errorf("%s %s may %s (by %s)", p.ID, p.Name, c, d.Permission)
			}
		}
	}
}

func (w *World) decide(t *testing.T, p identity.Principal, check string) authz.Decision {
	t.Helper()
	action, rest, ok1 := strings.Cut(check, " ")
	resource, scope, ok2 := strings.Cut(rest, "@")
	if !ok1 || !ok2 {
		t.Fatalf("bad check %q", check)
	}
	s := model.ScopeGlobal
	if scope != "global" {
		id, ok := w.Sites[scope]
		if !ok {
			t.Fatalf("check %q: no site %s", check, scope)
		}
		s = model.SiteScope(id)
	}
	return authz.Decide(p.Permissions, authz.Request{Action: action, Resource: resource, Scope: s}, nil)
}

// Who reads the audit and identity logs (who signed in, who changed
// what): a plain *:read shows personal fields of objects, not these logs.
func TestAuditLogReaders(t *testing.T) {
	w := Load(t)
	want := map[string]bool{"P01": true, "P11": true, "P18": true, "P02": false, "P07": false, "P10": false}
	for id, reads := range want {
		p, err := w.SignIn(t, id)
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		if got := authz.ReadsAudit(p.Permissions); got != reads {
			t.Errorf("%s %s reads the audit log: %v, want %v", id, ByID(t, id).Name, got, reads)
		}
	}
}

// A token never carries more than the user who makes it: ci-deploy (P19)
// is made by Nora (P04).
func TestCIDeployTokenIsNoWiderThanNora(t *testing.T) {
	w := Load(t)
	nora, err := w.SignIn(t, "P04")
	if err != nil {
		t.Fatal(err)
	}
	granted, refused := identity.Cap(nora, []string{"routing:write", "services:write", "firewall:write", "*:write"}, nil)
	if strings.Join(granted, ",") != "routing:write,services:write" || strings.Join(refused, ",") != "firewall:write,*:write" {
		t.Errorf("ci-deploy's token: granted %v, refused %v", granted, refused)
	}
}

func TestEveryBuiltinRoleHasAPersona(t *testing.T) {
	used := map[string]bool{}
	for _, p := range All {
		for _, r := range p.Roles {
			used[r] = true
		}
	}
	for r := range identity.BuiltinRoles {
		if !used[r] {
			t.Errorf("no persona has the built-in role %q: add one to personas.md and All", r)
		}
	}
}

// The doc and the fixture name the same personas.
func TestDocMatchesFixture(t *testing.T) {
	b, err := os.ReadFile("../../../docs/development/testing/personas.md")
	if err != nil {
		t.Fatal(err)
	}
	doc := map[string]string{}
	for _, m := range regexp.MustCompile(`(?m)^\| (P\d\d) \| ([^|]+?) \| ([^|]+?) \|`).FindAllStringSubmatch(string(b), -1) {
		doc[m[1]] = m[2] + " / " + m[3]
	}
	for _, p := range All {
		want := p.Name + " / " + p.JobTitle
		if p.ID == "P19" {
			want = "`ci-deploy` / " + p.JobTitle
		}
		if doc[p.ID] != want {
			t.Errorf("%s: personas.md says %q, the fixture %q", p.ID, doc[p.ID], want)
		}
		delete(doc, p.ID)
	}
	for id := range doc {
		t.Errorf("personas.md has %s, the fixture does not", id)
	}
}
