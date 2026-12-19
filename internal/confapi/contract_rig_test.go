package confapi

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/confapply"
	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/diagnose"
	"github.com/dateo/testudo/internal/jobs"
	"github.com/dateo/testudo/internal/lanid"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/secrets"
)

// The rig of the contract matrix: newRig with every hook the routes
// answer 503 without, so that a request reaches the permission check.
// The fakes do as little as they can; what they answer does not matter,
// only that the handler gets past "not available on this node".

func newContractRig(t *testing.T) *rig {
	t.Helper()
	r := newRig(t)
	a := r.api
	done := make(chan struct{})
	close(done) // an event stream says hello and ends
	a.Done = done
	a.Prefs = &memPrefs{}
	a.Cluster = fakeCluster{}
	a.Keys = fakeKeys{}
	a.Certs = &fakeCerts{}
	a.Secrets = &fakeSecrets{stored: map[string]string{}}
	a.LocalSecrets = secrets.Store{Dir: t.TempDir()}
	a.Credentials = &fakeKeeper{values: map[string]string{}}
	a.Scanner = fakeScans{}
	a.Jobs = jobs.New(nil, nil)
	a.Audit = func(context.Context, int) ([]AuditRow, error) { return nil, nil }
	a.DHCPLeases = func(context.Context) (any, error) { return []any{}, nil }
	a.Diagnose = func(context.Context, diagnose.Query) (diagnose.Report, error) { return diagnose.Report{}, nil }
	a.Enforcement = func(model.Kind, []string) any { return map[string]any{} }
	a.RuleBase = func() (RuleBaseInput, error) { return RuleBaseInput{}, errors.New("no packet filter in the rig") }
	a.Naming = func() any { return map[string]any{} }
	a.NamingTest = func(*http.Request, string) any { return map[string]any{} }
	a.SiteFlows = func(context.Context, bool) any { return []any{} }
	a.Connections = func() []Conn { return nil }
	a.Identities = func() lanid.View { return lanid.View{} }
	a.Topology = func(context.Context, TopologyQuery) (any, error) { return map[string]any{}, nil }
	a.IntelUpload = func(string, io.Reader) (any, error) { return nil, errors.New("not in the rig") }
	a.IntelPreview = func(context.Context, *model.IntelSource, io.Reader) (any, error) {
		return nil, errors.New("not in the rig")
	}
	return r
}

// doTimed is do with a deadline: a handler that does not answer fails
// the test instead of hanging it.
func (r *rig) doTimed(user, method, path, body string, hdr ...string) resp {
	r.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, method, r.srv.URL+path, strings.NewReader(body))
	req.Header.Set("X-User", user)
	for _, h := range hdr {
		k, v, _ := strings.Cut(h, ": ")
		req.Header.Set(k, v)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		r.t.Fatalf("%s %s as %s: %v", method, path, user, err)
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	return resp{res.StatusCode, res.Header, data}
}

type fakeCluster struct{}

func (fakeCluster) ClusterStatus() any                        { return map[string]any{"enabled": true} }
func (fakeCluster) ClusterInit(context.Context) error         { return nil }
func (fakeCluster) ClusterJoin(context.Context, string) error { return nil }
func (fakeCluster) ClusterToken(time.Duration, bool) (string, error) {
	return "join-token", nil
}
func (fakeCluster) ClusterMember(string, string) error               { return nil }
func (fakeCluster) ClusterTransfer() error                           { return nil }
func (fakeCluster) ClusterMoveSignIns(context.Context, string) error { return nil }
func (fakeCluster) ClusterSnapshot() error                           { return nil }
func (fakeCluster) ClusterOverride(_ context.Context, actor, reason string, _ []confstore.Op) (confapply.LocalOverride, error) {
	return confapply.LocalOverride{Actor: actor, Reason: reason}, nil
}
func (fakeCluster) ClusterResolveOverride(context.Context, string) (confapply.LocalOverride, error) {
	return confapply.LocalOverride{}, errors.New("no override")
}

type fakeKeys struct{}

func (fakeKeys) NewTunnelKey() (string, string, error)     { return "wg-1", "pub", nil }
func (fakeKeys) NewPresharedKey() (string, string, error)  { return "psk-1", "psk", nil }
func (fakeKeys) NewClientKeypair() (string, string, error) { return "priv", "pub", nil }

// Setups for the matrix. Each runs on the route's own rig before every
// role's request, as the user "admin" (not one of the role users), and
// answers the path and body of the request; "" keeps the entry's.

var contractSeq int

func contractName(prefix string) string {
	contractSeq++
	return fmt.Sprintf("%s-%d", prefix, contractSeq)
}

// settlePending confirms whatever change waits, so the next write is
// taken.
func settlePending(t *testing.T, r *rig) {
	t.Helper()
	if _, ok := r.eng.Pending(); ok {
		if err := r.eng.Confirm("admin"); err != nil {
			t.Fatalf("settle: %v", err)
		}
	}
}

// pendingAliasChange leaves a firewall change of "admin" waiting for
// confirmation: someone else's, to be settled with confirm.any or
// rollback.any on the firewall.
func pendingAliasChange(t *testing.T, r *rig) (string, string) {
	t.Helper()
	if p, ok := r.eng.Pending(); ok && p.Actor == "admin" {
		return "", ""
	}
	settlePending(t, r)
	res := r.do("admin", "POST", "/api/v1/aliases", map[string]any{"name": contractName("pending"), "type": "geoip", "entries": []string{"DE"}})
	if res.status != 201 {
		t.Fatalf("pending change: %d %s", res.status, res.body)
	}
	return "", ""
}

// aliasRecord creates an alias as "admin" and answers the path that
// reverts its record: a firewall change to undo.
func aliasRecord(t *testing.T, r *rig) (string, string) {
	t.Helper()
	settlePending(t, r)
	res := r.do("admin", "POST", "/api/v1/aliases", map[string]any{"name": contractName("revert"), "type": "geoip", "entries": []string{"DE"}})
	if res.status != 201 {
		t.Fatalf("alias: %d %s", res.status, res.body)
	}
	settlePending(t, r)
	return fmt.Sprintf("/api/v1/history/%d/revert", r.store.Current().Index()), ""
}

// aliasChangeSet is a change set of "admin" that creates an alias.
func aliasChangeSet(t *testing.T, r *rig) string {
	t.Helper()
	settlePending(t, r)
	res := r.do("admin", "POST", "/api/v1/changesets", map[string]any{"name": contractName("draft")})
	if res.status != 201 {
		t.Fatalf("change set: %d %s", res.status, res.body)
	}
	cs := res.json(t)["id"].(string)
	if res := r.do("admin", "POST", "/api/v1/aliases?changeset="+cs, map[string]any{"name": contractName("drafted"), "type": "geoip"}); res.status != 202 {
		t.Fatalf("draft: %d %s", res.status, res.body)
	}
	return cs
}

// changeSetPath answers the path of a fresh change set of "admin".
func changeSetPath(t *testing.T, r *rig) (string, string) {
	return "/api/v1/changesets/" + aliasChangeSet(t, r), ""
}

// changeSetBody answers the body naming a fresh change set of "admin",
// for plan, apply and impact.
func changeSetBody(t *testing.T, r *rig) (string, string) {
	return "", `{"changesets": ["` + aliasChangeSet(t, r) + `"]}`
}

// discoveryJob starts a job of "admin" in discovery that waits until it
// is cancelled or the test ends.
func discoveryJob(t *testing.T, r *rig) (string, string) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	j := r.api.Jobs.Start(ctx, jobs.Spec{Kind: "scan", Title: "Scan", Actor: "admin", Area: "discovery", Cancellable: true},
		func(ctx context.Context, _ *jobs.Handle) (jobs.Result, error) {
			<-ctx.Done()
			return jobs.Result{}, ctx.Err()
		})
	return "/api/v1/jobs/" + j.ID, ""
}

// contractCredential answers the path of a credential's value; the
// credential exists, so the request reaches the decision on it.
func contractCredential(t *testing.T, r *rig) (string, string) {
	t.Helper()
	settlePending(t, r)
	c, err := r.store.Create(context.Background(), "admin", &model.Credential{Meta: model.Meta{Name: contractName("cred")}, Type: "bearer"})
	if err != nil {
		t.Fatal(err)
	}
	return "/api/v1/credentials/" + c.GetMeta().ID + "/value", ""
}

// hostPath answers a path below a host that exists.
func hostPath(suffix string) func(t *testing.T, r *rig) (string, string) {
	return func(t *testing.T, r *rig) (string, string) {
		t.Helper()
		h, err := r.store.Create(context.Background(), "admin", &model.Host{Meta: model.Meta{Name: contractName("host")}, Addresses: []string{"192.0.2.10"}})
		if err != nil {
			t.Fatal(err)
		}
		return "/api/v1/hosts/" + h.GetMeta().ID + suffix, ""
	}
}

// tokenBody names each role's token differently.
func tokenBody(*testing.T, *rig) (string, string) {
	return "", `{"name": "` + contractName("token") + `", "permissions": ["*:read"]}`
}
