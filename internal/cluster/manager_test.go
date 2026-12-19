package cluster

import (
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/secrets"
)

// box is a node as the daemon sets it up: store, secrets, manager.
type box struct {
	id    string
	dir   string
	store *confstore.Store
	sec   secrets.Store
	mgr   *Manager
	cfg   Config
	// forwarded records what reached this node as the leader.
	forwarded []string
	// onForward, when set, runs as the leader serves a forwarded request.
	onForward func()
}

func newBox(t *testing.T, id string, tune ...func(*Config)) *box {
	t.Helper()
	b := &box{id: id, dir: t.TempDir()}
	b.cfg = Config{ID: id, Name: "node-" + id, Dir: filepath.Join(b.dir, "cluster"), RaftBind: freeAddr(t), APIBind: freeAddr(t),
		Build: "test", Heartbeat: 150 * time.Millisecond, Election: 150 * time.Millisecond, LeaderLease: 100 * time.Millisecond}
	for _, f := range tune {
		f(&b.cfg)
	}
	b.up(t)
	return b
}

// up opens the node's store and manager (again, after down).
func (b *box) up(t *testing.T) {
	t.Helper()
	store, err := confstore.Open(filepath.Join(b.dir, "config"))
	if err != nil {
		t.Fatal(err)
	}
	b.store, b.sec = store, secrets.Store{Dir: filepath.Join(b.dir, "secrets")}
	cfg := b.cfg
	cfg.Store, cfg.Secrets = store, b.sec
	cfg.Forwarded = func(w http.ResponseWriter, r *http.Request, identity string) {
		b.forwarded = append(b.forwarded, r.Method+" "+r.URL.RequestURI()+" as "+identity+" via "+r.Header.Get("X-Testudo-Via"))
		if b.onForward != nil {
			b.onForward()
		}
		if identity == "not-mine" {
			w.Header().Set(HereHeader, "1")
			w.WriteHeader(http.StatusMisdirectedRequest)
			return
		}
		// As the member API answers on a member that just lost the lead.
		if identity == "lost" || (identity == "lost-once" && len(b.forwarded) == 1) {
			w.Header().Set(NotLeaderHeader, "1")
			http.Error(w, "this member does not lead", http.StatusMisdirectedRequest)
			return
		}
		fmt.Fprintf(w, "served by %s cookie %q host %s", b.id, r.Header.Get("Cookie"), r.Host)
	}
	if cfg.Ask == nil {
		cfg.Ask = func(from, op string, body []byte) ([]byte, error) {
			if op == "refuse" {
				return nil, errors.New("no, " + from)
			}
			return []byte(fmt.Sprintf(`{"from":%q,"op":%q,"at":%q,"body":%s}`, from, op, b.id, body)), nil
		}
	}
	mgr, err := NewManager(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := mgr.Start(); err != nil {
		t.Fatal(err)
	}
	b.mgr = mgr
	t.Cleanup(b.down)
}

func (b *box) down() {
	if b.mgr != nil {
		b.mgr.Close()
		b.store.Close()
		b.mgr = nil
	}
}

func wait(t *testing.T, what string, cond func() bool) {
	t.Helper()
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if cond() {
			return
		}
	}
	t.Fatalf("never: %s", what)
}

func leaderOf(t *testing.T, boxes ...*box) *box {
	t.Helper()
	var l *box
	wait(t, "a leader", func() bool {
		for _, b := range boxes {
			if n := b.mgr.Node(); n != nil && n.IsLeader() {
				l = b
				return true
			}
		}
		return false
	})
	return l
}

func voters(b *box) int {
	servers, _ := b.mgr.Node().Servers()
	n := 0
	for _, s := range servers {
		if s.Voter {
			n++
		}
	}
	return n
}

// trio forms a cluster of three voters over TLS, the way an operator does:
// init on one node, a token for each of the others.
func trio(t *testing.T, tune ...func(*Config)) (a, b, c *box) {
	t.Helper()
	a, b, c = newBox(t, "a", tune...), newBox(t, "b", tune...), newBox(t, "c", tune...)
	if err := a.mgr.Init(ctx); err != nil {
		t.Fatal(err)
	}
	for _, n := range []*box{b, c} {
		tok, err := a.mgr.NewToken(time.Minute, true)
		if err != nil {
			t.Fatal(err)
		}
		if err := n.mgr.Join(ctx, tok); err != nil {
			t.Fatalf("join %s: %v", n.id, err)
		}
	}
	wait(t, "three voters", func() bool { return voters(a) == 3 })
	return a, b, c
}

func TestJoinWithTokenAndMutualTLS(t *testing.T) {
	a, b, c := trio(t)
	// A model made on the first node is on the others.
	if _, err := a.store.Create(ctx, "alice", alias("one")); err != nil {
		t.Fatal(err)
	}
	for _, n := range []*box{b, c} {
		wait(t, n.id+" has the model", func() bool { return n.store.Current().Index() == 1 })
	}
	// Each member has its own key and certificate, the cluster key, and
	// the authority (sealed in the log, opened locally).
	for _, n := range []*box{a, b, c} {
		for _, e := range []string{entryNodeKey, entryNodeCert, entryKey, entryCACert, entryCAKey} {
			n := n
			wait(t, n.id+" has "+e, func() bool { return n.sec.Has(e) })
		}
	}
	ka, _ := a.sec.Get(entryNodeKey)
	kb, _ := b.sec.Get(entryNodeKey)
	if string(ka) == string(kb) {
		t.Error("two members share a private key")
	}
	st := a.mgr.Node().State()
	for _, id := range []string{"a", "b", "c"} {
		m := st.Members[id]
		if m.API == "" || m.Serial == "" || m.Commands[CmdRecord] != 1 || m.Schema != model.SchemaVersion {
			t.Errorf("member %s is announced as %+v", id, m)
		}
	}
	if len(st.Tokens) != 0 {
		t.Errorf("used tokens are still there: %v", st.Tokens)
	}

	// A token works once.
	tok, _ := a.mgr.NewToken(time.Minute, false)
	d := newBox(t, "d")
	if err := d.mgr.Join(ctx, tok); err != nil {
		t.Fatal(err)
	}
	e := newBox(t, "e")
	if err := e.mgr.Join(ctx, tok); err == nil || !strings.Contains(err.Error(), "used or expired") {
		t.Errorf("second use of a token: %v", err)
	}
	// It was for a non-voter: the member gets the model and no vote.
	wait(t, "d has the model", func() bool { return d.store.Current().Index() == 1 })
	time.Sleep(3 * time.Second) // longer than the promotion loop
	if voters(a) != 3 {
		t.Errorf("a non-voter token made a voter: %d voters", voters(a))
	}
	// An expired token, a made-up one, and one that is not a token.
	old, _ := a.mgr.NewToken(-time.Second, true)
	for name, bad := range map[string]string{"expired": old, "garbage": "tdj1.AAAA", "not a token": "hello"} {
		if err := e.mgr.Join(ctx, bad); err == nil {
			t.Errorf("join with a token that is %s succeeded", name)
		}
	}
	if e.mgr.Member() || e.sec.Has(entryKey) {
		t.Error("a refused node holds cluster material")
	}
	// A node with a model of its own does not join.
	f := newBox(t, "f")
	f.store.Create(ctx, "x", alias("mine"))
	tok2, _ := a.mgr.NewToken(time.Minute, true)
	if err := f.mgr.Join(ctx, tok2); err == nil || !strings.Contains(err.Error(), "joins empty") {
		t.Errorf("join with an existing model: %v", err)
	}
}

func TestJoinerChecksWhoItTalksTo(t *testing.T) {
	a := newBox(t, "a")
	if err := a.mgr.Init(ctx); err != nil {
		t.Fatal(err)
	}
	other := newBox(t, "other")
	if err := other.mgr.Init(ctx); err != nil {
		t.Fatal(err)
	}
	// A token for cluster a, pointed at another cluster's member: the
	// joiner must notice before it sends its token.
	tok, _ := a.mgr.NewToken(time.Minute, true)
	body, _ := parseToken(tok)
	body.API = other.cfg.APIBind
	forged := forgeToken(body)
	j := newBox(t, "j")
	err := j.mgr.Join(ctx, forged)
	if err == nil || !strings.Contains(err.Error(), "not the cluster this token is for") {
		t.Fatalf("join against the wrong cluster: %v", err)
	}
	// The real token still works: it never left.
	if err := j.mgr.Join(ctx, tok); err != nil {
		t.Fatalf("join after the detour: %v", err)
	}
}

func TestOnlyMembersGetIn(t *testing.T) {
	a, b, c := trio(t)
	l := leaderOf(t, a, b, c)
	// Without a certificate the member API answers nothing but join.
	anon := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	for _, path := range []string{"/cluster/v1/propose", "/cluster/v1/renew", "/cluster/v1/forward/api/v1/zones"} {
		res, err := anon.Post("https://"+l.cfg.APIBind+path, "application/json", strings.NewReader("{}"))
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s without a certificate: %d", path, res.StatusCode)
		}
	}
	// The consensus transport does not even finish the handshake.
	conn, err := tls.Dial("tcp", l.cfg.RaftBind, &tls.Config{InsecureSkipVerify: true})
	if err == nil {
		conn.SetDeadline(time.Now().Add(2 * time.Second))
		_, werr := conn.Write([]byte{0})
		buf := make([]byte, 1)
		_, rerr := conn.Read(buf)
		conn.Close()
		if werr == nil && rerr == nil {
			t.Error("the consensus transport talks to a stranger")
		}
	}
	// A certificate from another cluster's authority is a stranger's.
	other := newBox(t, "z")
	if err := other.mgr.Init(ctx); err != nil {
		t.Fatal(err)
	}
	foreign := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{TLSClientConfig: other.mgr.clientTLS()}}
	if res, err := foreign.Post("https://"+l.cfg.APIBind+"/cluster/v1/propose", "application/json", strings.NewReader("{}")); err == nil {
		res.Body.Close()
		if res.StatusCode != http.StatusUnauthorized {
			t.Errorf("a member of another cluster got %d", res.StatusCode)
		}
	}

	// A member may report for itself and for nobody else.
	var follower *box
	for _, n := range []*box{a, b, c} {
		if n != l {
			follower = n
			break
		}
	}
	if err := follower.mgr.SendResult(Result{Node: follower.id, Index: 1, OK: true}); err != nil {
		t.Errorf("a member's own report: %v", err)
	}
	if err := follower.mgr.SendResult(Result{Node: l.id, Index: 1, OK: false, Error: "made up"}); err == nil {
		t.Error("a member reported for another")
	}
	rec, _ := command(CmdRecord, "", RecordEntry{})
	if err := follower.mgr.send(ctx, "/cluster/v1/propose", rec, nil); err == nil {
		t.Error("a follower proposed a record through the member API")
	}
}

func TestRemovedMemberIsLockedOut(t *testing.T) {
	a, b, c := trio(t)
	l := leaderOf(t, a, b, c)
	var gone *box
	for _, n := range []*box{a, b, c} {
		if n != l {
			gone = n
			break
		}
	}
	serial := l.mgr.Node().State().Members[gone.id].Serial
	if err := l.mgr.Remove(gone.id); err != nil {
		t.Fatal(err)
	}
	wait(t, "the certificate is revoked", func() bool {
		_, ok := l.mgr.Node().State().Revoked[serial]
		return ok
	})
	// The removed node still has its key and certificate. They open
	// nothing any more.
	hc := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{TLSClientConfig: gone.mgr.clientTLS()}}
	res, err := hc.Post("https://"+l.cfg.APIBind+"/cluster/v1/propose", "application/json", strings.NewReader("{}"))
	if err == nil {
		res.Body.Close()
		if res.StatusCode != http.StatusUnauthorized {
			t.Errorf("a removed member's certificate got %d", res.StatusCode)
		}
	}
	// The cluster goes on with two.
	if _, err := l.store.Create(ctx, "alice", alias("after")); err != nil {
		t.Fatalf("write after the removal: %v", err)
	}
	if n := gone.store.Current().Index(); n != 0 {
		// It may have received earlier records; it must not get new ones.
		time.Sleep(500 * time.Millisecond)
		if gone.store.Current().Index() != n {
			t.Error("the removed member still receives the model")
		}
	}
}

func TestWritesAreForwardedToTheLeader(t *testing.T) {
	a, b, c := trio(t)
	l := leaderOf(t, a, b, c)
	var follower *box
	for _, n := range []*box{a, b, c} {
		if n != l {
			follower = n
			break
		}
	}
	req := httptest.NewRequest("POST", "/api/v1/zones?changeset=x", strings.NewReader(`{"name":"wan"}`))
	req.Header.Set("Cookie", "testudo_sid=secret-session")
	req.Header.Set("Authorization", "Bearer tdo_secret")
	rec := httptest.NewRecorder()
	follower.mgr.Forward(rec, req, `{"name":"alice","permissions":["firewall:write"]}`)
	body, _ := io.ReadAll(rec.Result().Body)
	if rec.Code != 200 || string(body) != `served by `+l.id+` cookie "" host example.com` {
		t.Fatalf("forwarded request: %d %q", rec.Code, body)
	}
	want := `POST /api/v1/zones?changeset=x as {"name":"alice","permissions":["firewall:write"]} via ` + follower.id
	if len(l.forwarded) != 1 || l.forwarded[0] != want {
		t.Fatalf("the leader saw %q", l.forwarded)
	}
	// The identity cannot be claimed from outside the cluster, and the
	// session's own credentials do not travel.
	anon := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	r2, _ := http.NewRequest("POST", "https://"+l.cfg.APIBind+"/cluster/v1/forward/api/v1/zones", strings.NewReader("{}"))
	r2.Header.Set("X-Testudo-Identity", `{"name":"root","permissions":["*:write"]}`)
	if res, err := anon.Do(r2); err == nil {
		res.Body.Close()
		if res.StatusCode != http.StatusUnauthorized || len(l.forwarded) != 1 {
			t.Errorf("identity claimed without a member certificate: %d", res.StatusCode)
		}
	}
	// Who passed a request on is the member its certificate names, not
	// what it says (GHSA-cmf6-w93v-4r68).
	r3, _ := http.NewRequest("POST", "https://"+l.cfg.APIBind+"/cluster/v1/forward/api/v1/zones", strings.NewReader("{}"))
	r3.Header.Set("X-Testudo-Identity", `{"name":"admin","break_glass":true}`)
	r3.Header.Set("X-Testudo-Via", l.id)
	if res, err := follower.mgr.client().Do(r3); err != nil {
		t.Fatal(err)
	} else {
		res.Body.Close()
	}
	if last := l.forwarded[len(l.forwarded)-1]; !strings.HasSuffix(last, " via "+follower.id) {
		t.Errorf("the leader saw %q", last)
	}
	// A secret made on a follower reaches every member.
	if err := follower.mgr.PutSecret("oidc-9", []byte("s3cret"), false); err != nil {
		t.Fatal(err)
	}
	for _, n := range []*box{a, b, c} {
		n := n
		wait(t, n.id+" has the secret", func() bool { v, _ := n.sec.Get("oidc-9"); return string(v) == "s3cret" })
	}
	// With the leader gone and no majority left, the member says so.
	for _, n := range []*box{a, b, c} {
		if n != follower {
			n.down()
		}
	}
	wait(t, "the member notices it is alone", func() bool { return follower.mgr.LeaderAPI() == "" })
	rec = httptest.NewRecorder()
	follower.mgr.Forward(rec, httptest.NewRequest("POST", "/api/v1/zones", strings.NewReader("{}")), "{}")
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "read-only") {
		t.Errorf("forward without a leader: %d %s", rec.Code, rec.Body)
	}
}

func TestRenewalAndRestart(t *testing.T) {
	a, b, c := trio(t)
	l := leaderOf(t, a, b, c)
	var follower *box
	for _, n := range []*box{a, b, c} {
		if n != l {
			follower = n
			break
		}
	}
	for _, n := range []*box{follower, l} {
		before, _ := n.sec.Get(entryNodeCert)
		oldSerial := l.mgr.Node().State().Members[n.id].Serial
		if err := n.mgr.Renew(ctx); err != nil {
			t.Fatalf("renew on %s: %v", n.id, err)
		}
		after, _ := n.sec.Get(entryNodeCert)
		if string(before) == string(after) {
			t.Errorf("%s has the same certificate after renewing", n.id)
		}
		n := n
		wait(t, n.id+"'s new serial is announced", func() bool {
			s := l.mgr.Node().State().Members[n.id].Serial
			return s != "" && s != oldSerial
		})
	}
	// Everything still talks to everything.
	if _, err := l.store.Create(ctx, "alice", alias("after-renewal")); err != nil {
		t.Fatal(err)
	}
	wait(t, "the follower has it", func() bool { return follower.store.Current().Index() == 1 })
	// A member that restarts finds its place again without a token.
	follower.down()
	if _, err := l.store.Create(ctx, "alice", alias("while-away")); err != nil {
		t.Fatal(err)
	}
	follower.up(t)
	wait(t, "the restarted member caught up", func() bool { return follower.store.Current().Index() == 2 })
	// Whoever leads next can admit a member: the authority is everywhere.
	l.down()
	rest := []*box{a, b, c}
	for i, n := range rest {
		if n == l {
			rest = append(rest[:i], rest[i+1:]...)
			break
		}
	}
	next := leaderOf(t, rest...)
	tok, err := next.mgr.NewToken(time.Minute, false)
	if err != nil {
		t.Fatalf("token from the new leader: %v", err)
	}
	d := newBox(t, "d")
	if err := d.mgr.Join(ctx, tok); err != nil {
		t.Fatalf("join through the new leader: %v", err)
	}
	wait(t, "the new member has the model", func() bool { return d.store.Current().Index() == 2 })
}

// TestPartnerTakesTheVoteOfADeadVoter: three sites vote; the third site is
// an HA pair whose second node is a non-voter. When the pair's voter stays
// away, the leader hands the site's vote to the partner; when the old voter
// returns it stays a non-voter (ADR 0004).
func TestPartnerTakesTheVoteOfADeadVoter(t *testing.T) {
	var mu sync.Mutex
	var events []string
	tune := func(c *Config) {
		c.Partner = func(id string) string { return map[string]string{"c": "d", "d": "c"}[id] }
		c.FailoverAfter = time.Second
		c.FailedOver = func(dead, partner string) {
			mu.Lock()
			events = append(events, dead+"->"+partner)
			mu.Unlock()
		}
	}
	a, b, c := trio(t, tune)
	d := newBox(t, "d", tune)
	tok, err := a.mgr.NewToken(time.Minute, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.mgr.Join(ctx, tok); err != nil {
		t.Fatal(err)
	}
	isVoter := func(from *box, id string) bool {
		servers, _ := from.mgr.Node().Servers()
		for _, s := range servers {
			if s.ID == id {
				return s.Voter
			}
		}
		return false
	}
	wait(t, "d announced as a non-voter", func() bool {
		m, ok := a.mgr.Node().State().Members["d"]
		return ok && m.Commands != nil && !isVoter(a, "d")
	})
	// The voter that fails must not be the leader itself.
	if l := leaderOf(t, a, b, c); l == c {
		if err := c.mgr.Node().TransferLeadership(); err != nil {
			t.Fatal(err)
		}
	}
	wait(t, "a leader other than c", func() bool {
		l := leaderOf(t, a, b, c)
		return l != c
	})
	c.down()
	l := leaderOf(t, a, b)
	wait(t, "d votes in c's place", func() bool { return isVoter(l, "d") && !isVoter(l, "c") && voters(l) == 3 })
	mu.Lock()
	if len(events) != 1 || events[0] != "c->d" {
		t.Errorf("failover events: %v", events)
	}
	mu.Unlock()
	if m := l.mgr.Node().State().Members; m["c"].Voter || !m["d"].Voter {
		t.Errorf("member list: c voter %v, d voter %v", m["c"].Voter, m["d"].Voter)
	}
	// The cluster still takes changes.
	if _, err := l.store.Create(ctx, "a", &model.Site{Meta: model.Meta{Name: "after-failover"}}); err != nil {
		t.Fatalf("write after failover: %v", err)
	}
	// c returns and catches up as a non-voter.
	c.up(t)
	want := l.store.Current().Index()
	wait(t, "c caught up", func() bool { return c.store.Current().Index() >= want })
	time.Sleep(time.Second)
	if isVoter(leaderOf(t, a, b, c, d), "c") {
		t.Errorf("the returning voter took its vote back")
	}
}

// A change made through a member that does not lead is there on that
// member when the answer comes back: the lab's seed set a credential on
// the follower, asked the same follower right after whether a change
// waited for confirmation, was told no, and the change rolled back.
func TestAForwardedChangeIsReadableOnTheMemberRightAfter(t *testing.T) {
	a, b, c := trio(t)
	l := leaderOf(t, a, b, c)
	for _, follower := range []*box{a, b, c} {
		if follower == l {
			continue
		}
		for i := 0; i < 5; i++ {
			name := fmt.Sprintf("rw-%s-%d", follower.id, i)
			var want uint64
			l.onForward = func() {
				if err := l.mgr.PutSecret(name, []byte("v"), false); err != nil {
					t.Error(err)
				}
				want = l.mgr.Node().AppliedCommand()
			}
			rec := httptest.NewRecorder()
			follower.mgr.Forward(rec, httptest.NewRequest("PUT", "/api/v1/credentials/x/value", strings.NewReader("{}")), "{}")
			if rec.Code != 200 {
				t.Fatalf("forward: %d %s", rec.Code, rec.Body)
			}
			if rec.Header().Get(IndexHeader) != "" {
				t.Error("the leader's index leaked into the member's answer")
			}
			if got := follower.mgr.Node().AppliedCommand(); got < want {
				t.Fatalf("%s answered at applied index %d, before the change at %d reached it", follower.id, got, want)
			}
			if v, _ := follower.sec.Get(name); string(v) != "v" {
				t.Fatalf("%s answered before it had the secret %s", follower.id, name)
			}
		}
	}
}

// A secret a member that does not lead writes (a session at a login there)
// is readable on that member as soon as the write returns.
func TestAMemberReadsTheSecretItJustWrote(t *testing.T) {
	a, b, c := trio(t)
	l := leaderOf(t, a, b, c)
	for _, follower := range []*box{a, b, c} {
		if follower == l {
			continue
		}
		for i := 0; i < 20; i++ {
			name := fmt.Sprintf("session-%s-%d", follower.id, i)
			if err := follower.mgr.PutSecret(name, []byte("s"), false); err != nil {
				t.Fatal(err)
			}
			if v, _ := follower.sec.Get(name); string(v) != "s" {
				t.Fatalf("%s: the secret %s it wrote is not there right after (applied %d, leader at %d)",
					follower.id, name, follower.mgr.Node().AppliedCommand(), l.mgr.Node().AppliedCommand())
			}
		}
	}
}

// A member that does not lead may create secrets and change those the
// configuration names as its own; the cluster's entries, the secrets the
// cluster has and join tokens are the leader's (GHSA-7fc2-j2m6-3r6q).
func TestMembersChangeOnlyWhatIsTheirs(t *testing.T) {
	a, b, c := trio(t, func(cfg *Config) {
		cfg.MemberSecret = func(from, name string, exists, remove bool) bool {
			// Each member its own sessions.
			if rest, ok := strings.CutPrefix(name, "session-"); ok {
				return strings.HasPrefix(rest, from+"-")
			}
			return !exists
		}
	})
	l := leaderOf(t, a, b, c)
	var f *box
	for _, n := range []*box{a, b, c} {
		if n != l {
			f = n
			break
		}
	}
	own, other := "session-"+f.id+"-1", "session-"+l.id+"-1"
	for name, v := range map[string]string{"cred-1": "leader's", own: "leader's", other: "leader's"} {
		if err := l.mgr.PutSecret(name, []byte(v), false); err != nil {
			t.Fatal(err)
		}
		wait(t, f.id+" has "+name, func() bool { _, err := f.sec.Get(name); return err == nil })
	}
	if err := f.mgr.PutSecret("cred-2", []byte("new"), false); err != nil {
		t.Errorf("a member creates a secret: %v", err)
	}
	if err := f.mgr.PutSecret(own, []byte("member's"), false); err != nil {
		t.Errorf("a member changes its own kind of secret: %v", err)
	}
	if err := f.mgr.PutSecret(own, nil, true); err != nil {
		t.Errorf("a member deletes its own kind of secret: %v", err)
	}
	// The member is the one its certificate names (ADR 0051).
	if err := f.mgr.PutSecret(other, []byte("member's"), false); err == nil {
		t.Errorf("%s wrote another member's session", f.id)
	}
	for _, try := range []struct {
		name   string
		remove bool
	}{{"cred-1", false}, {"cred-1", true}, {entryCAKey, false}, {entryCACert, false}, {"cluster-new", false}} {
		if err := f.mgr.PutSecret(try.name, []byte("member's"), try.remove); err == nil {
			t.Errorf("a member wrote %s (remove %v)", try.name, try.remove)
		}
	}
	if v, _ := l.sec.Get("cred-1"); string(v) != "leader's" {
		t.Errorf("cred-1 is %q on the leader", v)
	}
	// Join tokens: on the leader only, and not through the member API.
	if _, err := f.mgr.NewToken(time.Minute, true); err == nil {
		t.Error("a member that does not lead issued a join token")
	}
	tok, _ := command(CmdToken, "", Token{Hash: tokenHash("made-up"), Expires: time.Now().Add(time.Hour), Voter: true})
	if err := f.mgr.send(ctx, "/cluster/v1/propose", tok, nil); err == nil {
		t.Error("a member proposed a join token")
	}
	if _, ok := l.mgr.Node().State().Tokens[tokenHash("made-up")]; ok {
		t.Error("the made-up token is in the state")
	}
}

// A sign-in goes to the leader with its cookies and comes back to the
// member when the leader passes it back, has gone, or cannot be reached
// (ADR 0051).
func TestSignInsGoToTheLeaderWithTheirProof(t *testing.T) {
	a, b, c := trio(t)
	l := leaderOf(t, a, b, c)
	var f *box
	for _, n := range []*box{a, b, c} {
		if n != l {
			f = n
			break
		}
	}
	served := ""
	here := func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		served = string(body)
		fmt.Fprint(w, "served here")
	}
	signIn := func(identity string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "/login", strings.NewReader("username=alice"))
		req.Header.Set("Cookie", "testudo_step=s1")
		req.GetBody = func() (io.ReadCloser, error) { return io.NopCloser(strings.NewReader("username=alice")), nil }
		rec := httptest.NewRecorder()
		f.mgr.ForwardWith(rec, req, ForwardOptions{Identity: identity, Credentials: true, Here: here})
		return rec
	}
	rec := signIn(`{"sign_in":true}`)
	if body := rec.Body.String(); rec.Code != 200 || body != `served by `+l.id+` cookie "testudo_step=s1" host example.com` {
		t.Fatalf("sign-in at the leader: %d %q", rec.Code, body)
	}
	rec = signIn("not-mine")
	if rec.Body.String() != "served here" || served != "username=alice" {
		t.Fatalf("passed back: %q, the member read %q", rec.Body.String(), served)
	}
	// The leader gone: the member answers.
	served = ""
	l.down()
	wait(t, f.id+" sees no leader", func() bool { return f.mgr.LeaderAPI() == "" || f.mgr.LeaderAPI() != l.cfg.APIBind })
	if rec = signIn(`{"sign_in":true}`); rec.Body.String() != "served here" && !strings.HasPrefix(rec.Body.String(), "served by ") {
		t.Fatalf("without the old leader: %q", rec.Body.String())
	}
}

// A forward that reaches a member which just lost the lead goes once more
// to the leader; then a sign-in is the member's own, and anything else is
// refused as unavailable, never the old leader's refusal as the answer.
func TestAForwardToAFormerLeaderGoesAgain(t *testing.T) {
	a, b, c := trio(t)
	l := leaderOf(t, a, b, c)
	var f *box
	for _, n := range []*box{a, b, c} {
		if n != l {
			f = n
			break
		}
	}
	send := func(identity string, here http.HandlerFunc) *httptest.ResponseRecorder {
		l.forwarded = nil
		req := httptest.NewRequest("POST", "/login", strings.NewReader("username=alice"))
		req.GetBody = func() (io.ReadCloser, error) { return io.NopCloser(strings.NewReader("username=alice")), nil }
		rec := httptest.NewRecorder()
		f.mgr.ForwardWith(rec, req, ForwardOptions{Identity: identity, Credentials: true, Here: here})
		return rec
	}
	if rec := send("lost-once", nil); rec.Code != 200 || !strings.HasPrefix(rec.Body.String(), "served by "+l.id) || len(l.forwarded) != 2 {
		t.Errorf("the leader again: %d %q after %d tries", rec.Code, rec.Body.String(), len(l.forwarded))
	}
	if rec := send("lost", nil); rec.Code != http.StatusServiceUnavailable || len(l.forwarded) != 2 {
		t.Errorf("no leader to take it: %d %q after %d tries", rec.Code, rec.Body.String(), len(l.forwarded))
	}
	body := ""
	rec := send("lost", func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		fmt.Fprint(w, "served here")
	})
	if rec.Body.String() != "served here" || body != "username=alice" {
		t.Errorf("a sign-in the leader could not take: %q, read %q", rec.Body.String(), body)
	}
}

// Sign-ins move to the leader only once every member runs a build that
// keeps them so; a cluster upgraded one member at a time keeps the
// former way until the last one is, and shows who holds the move back.
// Moved, the cluster stays so: a member may not announce, and a node may
// not join with, a build that cannot.
func TestSignInsMoveWhenTheLastMemberCan(t *testing.T) {
	var mu sync.Mutex
	var told []string
	tell := func(moved bool, held []string) {
		mu.Lock()
		told = append(told, fmt.Sprint(moved, held))
		mu.Unlock()
	}
	a, b, c := trio(t, func(cfg *Config) { cfg.beforeSignIns = true; cfg.SignIns = tell })
	all := []*box{a, b, c}
	for i, n := range all {
		n.down()
		n.cfg.beforeSignIns = false
		n.up(t)
		if i < len(all)-1 {
			time.Sleep(3 * time.Second)
			for _, m := range all {
				if m.mgr != nil && m.mgr.SignInsAtLeader() {
					t.Fatalf("%s moved with %d of %d members upgraded", m.id, i+1, len(all))
				}
			}
			if st := leaderOf(t, all...).mgr.Status(); st.SignIns || len(st.SignInsHeldBy) != len(all)-1-i {
				t.Errorf("status with %d upgraded: moved %v, held by %v", i+1, st.SignIns, st.SignInsHeldBy)
			}
		}
	}
	for _, n := range all {
		n := n
		wait(t, n.id+" moves", func() bool { return n.mgr.SignInsAtLeader() && n.mgr.Node().State().SignIns })
	}
	wait(t, "the leader tells of the move", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(told) > 0 && told[len(told)-1] == "true []"
	})
	mu.Lock()
	if !slices.ContainsFunc(told, func(s string) bool { return strings.HasPrefix(s, "false [") && s != "false []" }) {
		t.Errorf("never told who held the move back: %v", told)
	}
	mu.Unlock()

	// A member that announces an older build is refused.
	l := leaderOf(t, all...)
	var x *box
	for _, n := range all {
		if n != l {
			x = n
			break
		}
	}
	lower := map[string]int{}
	for k, v := range Supported {
		if k != CapSignIns {
			lower[k] = v
		}
	}
	me := l.mgr.Node().State().Members[x.id]
	me.Commands = lower
	cmd, _ := command(CmdMember, "", me)
	if err := x.mgr.propose(ctx, cmd); err == nil {
		t.Error("a member announced a build that keeps sign-ins the former way")
	}
	if got := l.mgr.Node().State().Members[x.id].Commands[CapSignIns]; got < 1 {
		t.Error("the announcement went through")
	}
	// A node of such a build does not join; one that can does, and is in
	// the new mode.
	old := newBox(t, "d", func(cfg *Config) { cfg.beforeSignIns = true })
	tok, _ := l.mgr.NewToken(time.Minute, false)
	if err := old.mgr.Join(ctx, tok); err == nil {
		t.Error("a node of an older build joined")
	}
	e := newBox(t, "e")
	tok, _ = l.mgr.NewToken(time.Minute, false)
	if err := e.mgr.Join(ctx, tok); err != nil {
		t.Fatal(err)
	}
	wait(t, "e moved", func() bool { return e.mgr.Node() != nil && e.mgr.Node().State().SignIns && e.mgr.SignInsAtLeader() })
}

// An administrator moves the sign-ins without a member that will never
// be upgraded; that member then announces nothing that holds it back.
func TestSignInsMovedByAnAdministrator(t *testing.T) {
	a, b, c := trio(t, func(cfg *Config) { cfg.beforeSignIns = true })
	// a and b are upgraded; c never will be.
	for _, n := range []*box{a, b} {
		n.down()
		n.cfg.beforeSignIns = false
		n.up(t)
	}
	time.Sleep(3 * time.Second)
	for _, n := range []*box{a, b} {
		if n.mgr.SignInsAtLeader() {
			t.Fatalf("%s moved while c holds it back", n.id)
		}
	}
	all := []*box{a, b, c}
	l := leaderOf(t, all...)
	for _, n := range all {
		if n != l {
			if err := n.mgr.MoveSignIns(ctx); err == nil {
				t.Errorf("%s, which does not lead, moved the sign-ins", n.id)
			}
			break
		}
	}
	if err := l.mgr.MoveSignIns(ctx); err != nil {
		t.Fatal(err)
	}
	for _, n := range []*box{a, b} {
		n := n
		wait(t, n.id+" moved", n.mgr.SignInsAtLeader)
	}
	if st := l.mgr.Status(); !st.SignIns {
		t.Error("the status does not show the move")
	}
}

// A join a member of an older build passes on loses what the node runs;
// the node joins, and its own announcement decides.
func TestAJoinPassedOnByAnOlderMember(t *testing.T) {
	a, b, c := trio(t, func(cfg *Config) { cfg.beforeSignIns = true })
	for _, n := range []*box{b, c} {
		n.down()
		n.cfg.beforeSignIns = false
		n.up(t)
	}
	all := []*box{a, b, c}
	// a, of the older build, leads, moves the sign-ins without itself,
	// hands out a token, and then leads no more: it passes the join on.
	for i := 0; leaderOf(t, all...) != a; i++ {
		if i > 10 {
			t.Skip("a never came to lead")
		}
		_ = leaderOf(t, all...).mgr.TransferLeadership()
		time.Sleep(time.Second)
	}
	if err := a.mgr.MoveSignIns(ctx); err != nil {
		t.Fatal(err)
	}
	wait(t, "moved", func() bool { return a.mgr.Node().State().SignIns })
	tok, err := a.mgr.NewToken(time.Minute, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.mgr.TransferLeadership(); err != nil {
		t.Fatal(err)
	}
	wait(t, "a new leader", func() bool { l := leaderOf(t, all...); return l != a && a.mgr.LeaderAPI() == l.cfg.APIBind })
	e := newBox(t, "e")
	if err := e.mgr.Join(ctx, tok); err != nil {
		t.Fatalf("a node of this build, passed on by a: %v", err)
	}
	wait(t, "e announced", func() bool {
		return e.mgr.Node() != nil && leaderOf(t, all...).mgr.Node().State().Members["e"].Commands[CapSignIns] == 1
	})
}

// AskLeader runs the question on the leader, with the asker as its
// certificate names it; on the leader it runs there.
func TestAskLeader(t *testing.T) {
	a, b, c := trio(t)
	l := leaderOf(t, a, b, c)
	for _, n := range []*box{a, b, c} {
		out, err := n.mgr.AskLeader(ctx, "ping", []byte(`{"x":1}`))
		want := fmt.Sprintf(`{"from":%q,"op":"ping","at":%q,"body":{"x":1}}`, n.id, l.id)
		if err != nil || string(out) != want {
			t.Errorf("%s asked: %s %v, want %s", n.id, out, err, want)
		}
		_, err = n.mgr.AskLeader(ctx, "refuse", nil)
		var le *LeaderError
		if !errors.As(err, &le) || le.Msg != "no, "+n.id {
			t.Errorf("%s: refusal %v", n.id, err)
		}
	}
	// Not without a member certificate.
	anon := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	if res, err := anon.Post("https://"+l.cfg.APIBind+"/cluster/v1/ask", "application/json", strings.NewReader(`{"op":"ping"}`)); err == nil {
		res.Body.Close()
		if res.StatusCode != http.StatusUnauthorized {
			t.Errorf("asked without a certificate: %d", res.StatusCode)
		}
	}
}
