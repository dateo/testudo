package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/dateo/testudo/internal/confstore"
	"io"
	"net/http"
	"net/netip"
	"sort"
	"strings"
	"time"

	"github.com/dateo/testudo/internal/confapi"
	"github.com/dateo/testudo/internal/fwrender"
	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/intel"
	"github.com/dateo/testudo/internal/model"
)

// mountConfig serves the configuration model's versioned API below /api/v1/.
// Its screens are tabs inside the console's sections (index.html, config.js).
//
// The API does its own authorisation per object kind, so it is not wrapped
// in protect (whose rules are per URL prefix). This wrapper only establishes
// who is calling and rejects cross-origin writes.
func (s *Server) mountConfig(mux *http.ServeMux) error {
	// The model's screens are part of the console. The old address keeps
	// working.
	mux.HandleFunc("/config", s.protect(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/#/filter-rules", http.StatusFound)
	}))

	if s.Engine.ConfigStore() == nil {
		mux.HandleFunc("/api/v1/", s.protect(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, fmt.Sprintf("configuration model unavailable: %v", s.Engine.ConfigError()), http.StatusServiceUnavailable)
		}))
		return nil
	}
	api := &confapi.Server{
		Store:       s.Engine.ConfigStore(),
		Engine:      s.Engine.ConfigApply(),
		Done:        s.stopping,
		Runtime:     s.Engine.ConfigRuntime,
		Enforcement: func(kind model.Kind, ids []string) any { return s.Engine.Enforcement(kind, ids) },
		Jobs:        s.Engine.Jobs(),
		Diagnose:    s.Engine.Diagnose,
		Logs:        s.Engine.Logs(),
		Scanner:     scanAPI{s.Engine},
		Infra:       infraAPI{s.Engine},
		NAC:         nacAPI{s.Engine},
		Topology:    s.topology,
		Decided:     s.auditDecision,
		IntelUpload: func(id string, r io.Reader) (any, error) { return s.Engine.UploadIntel(id, r) },
		DDNS:        s.Engine,
		IntelExport: func(w io.Writer, id, name, format string) error {
			if st := s.Engine.Intel(); st != nil {
				return st.Export(w, id, name, format)
			}
			return intel.ErrNoRecords
		},
		IntelPreview: func(ctx context.Context, src *model.IntelSource, content io.Reader) (any, error) {
			return s.Engine.PreviewIntel(ctx, src, content)
		},
		Naming:      func() any { return s.Engine.EffectiveNaming() },
		NamingTest:  func(r *http.Request, name string) any { return s.Engine.TestNaming(r.Context(), name) },
		Keys:        s.Engine,
		Certs:       s.Engine,
		Secrets:     s.Engine,
		Cluster:     s.Engine,
		SiteFlows:   s.Engine.SiteFlows,
		DHCPLeases:  s.Engine.DHCPLeases,
		Consistency: func(ctx context.Context) (any, error) { return s.Engine.ConsistencyFindings(ctx) },
		DevicePorts: func(addr, mac string) []uint16 {
			inv := s.Engine.Inventory()
			if inv == nil {
				return nil
			}
			if d, ok := inv.ByAddress(addr); ok && (mac == "" || strings.EqualFold(d.MAC, mac)) {
				return d.OpenPorts
			}
			return nil
		},
		Intel:          s.Engine.IntelIndex,
		ExtDataStatus:  s.Engine.ExtDataStatus,
		ExtDataHistory: s.Engine,
		ExtDataStore:   s.Engine,
		Assistant:      assistantAPI{s.Engine},
		AddressNames:   s.Engine.AddressNames,
		Enrichment: func() *intel.Enrichment {
			if st := s.Engine.Intel(); st != nil {
				return st.Enrichment()
			}
			return nil
		},
		Stonith:           s.Engine.Stonith,
		FenceStatus:       s.Engine.FenceStatus,
		VoucherCodes:      func(id string) (any, error) { return s.Engine.VoucherCodes(id) },
		LocalSecrets:      s.Engine.LocalSecrets(),
		Issuer:            s.Issuer,
		Prefs:             prefStore{s.shared},
		Connections:       s.connections,
		RecentConnections: s.recentConnections,
		Identities:        s.Engine.IdentityView,
		Locate: func(a netip.Addr) (string, uint32) {
			i := s.Engine.IntelIndex().Lookup(a)
			return i.Country, i.ASN
		},
		ProtectedTCPPorts: s.Engine.ProtectedTCPPorts,
		ClusterTCPPorts:   s.Engine.ClusterTCPPorts,
		Credentials:       s.Engine,
		RuleBase: func() (confapi.RuleBaseInput, error) {
			text, kernel, current, site, node, err := s.Engine.FirewallLines()
			if err != nil {
				return confapi.RuleBaseInput{}, err
			}
			in := confapi.RuleBaseInput{Listing: fwrender.ParseListing(text), Current: current, SiteID: site, NodeID: node, Kernel: map[string][]confapi.KernelLine{}}
			for chain, lines := range kernel {
				for _, l := range lines {
					in.Kernel[chain] = append(in.Kernel[chain], confapi.KernelLine{Comment: l.Comment, Packets: l.Packets, Bytes: l.Bytes, Counted: l.HasCounter})
				}
			}
			return in, nil
		},
		AuditWrite: s.Engine.Audit,
		Audit: func(ctx context.Context, limit int) ([]confapi.AuditRow, error) {
			entries, err := s.Engine.RecentAudit(ctx, limit)
			rows := make([]confapi.AuditRow, 0, len(entries))
			for _, e := range entries {
				rows = append(rows, confapi.AuditRow{Time: e.TS, Actor: e.Actor, Op: e.Op, Detail: e.Args, Result: e.Result, PeerUID: e.PeerUID})
			}
			return rows, err
		},
		Identify: func(r *http.Request) (confapi.Identity, bool) {
			rec, ok := r.Context().Value(sessionCtxKey).(*sessionRecord)
			if !ok || rec == nil {
				return confapi.Identity{}, false
			}
			return s.modelIdentity(rec), true
		},
	}
	s.Engine.SetConfigNotify(api.Notice)
	mux.HandleFunc("/api/v1/", func(w http.ResponseWriter, r *http.Request) {
		rec := s.session(r)
		if rec == nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if rec.enroll {
			http.Error(w, msgSetupFirst, http.StatusForbidden)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if !sameOrigin(r) {
				http.Error(w, "cross-origin request rejected", http.StatusForbidden)
				return
			}
			// In a cluster a change is decided by the leader. A member
			// that does not lead passes the request on, with who is asking.
			// What concerns this member alone stays here.
			if _, forward := s.Engine.ClusterWritable(); forward && !localOnly(r.URL.Path) {
				id, _ := json.Marshal(s.forwardedIdentity(r, rec))
				s.Engine.Cluster().Forward(w, r, string(id))
				return
			}
		}
		api.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), sessionCtxKey, rec)))
	})
	// The other side of that: requests members pass on to this one. Only
	// members reach the endpoint; even so the leader works out who is
	// asking itself (ADR Z1, ADR 0055): a session or a token it finds
	// again by the request's own credential, the system actor with write
	// on the kinds it changes only, and a member's break-glass access
	// scoped to that member's node; the last two are audited.
	s.Engine.SetClusterForwarded(func(w http.ResponseWriter, r *http.Request, id string) { s.serveMember(w, r, id, api) })
	s.Engine.SetClusterAsk(s.answerMember)
	return nil
}

// serveMember serves, on the leader, a request the member X-Testudo-Via
// passed on with who asks (id): a sign-in, a change of the session's own
// (leaderRoutes), or a request of the configuration API (api).
func (s *Server) serveMember(w http.ResponseWriter, r *http.Request, id string, api http.Handler) {
	var fw forwarded
	if json.Unmarshal([]byte(id), &fw) != nil || (fw.Name == "" && fw.Token == "" && !fw.SignIn) {
		http.Error(w, "no identity", http.StatusBadRequest)
		return
	}
	via := r.Header.Get("X-Testudo-Via")
	if fw.SignIn {
		s.serveForwarded(w, r, fw, via, nil)
		return
	}
	rec, err := s.verifyForwarded(s.modelState(), fw, via)
	if err == nil && rec.principal.Source == "system" && !systemPath(r.URL.Path) {
		err = errors.New("the system actor writes access grants, users, endpoints and device certificates only")
	}
	if err != nil {
		http.Error(w, "forbidden: "+err.Error(), http.StatusForbidden)
		return
	}
	if s.serveForwarded(w, r, fw, via, rec) {
		return
	}
	api.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), sessionCtxKey, rec)))
}

// modelIdentity is a session as the configuration API sees it. A sign-in
// only its member checked reaches the model as far as that member's node,
// wherever it is used, on the leader too (ADR 0055).
func (s *Server) modelIdentity(rec *sessionRecord) confapi.Identity {
	id := apiIdentity(rec)
	if rec.member != "" {
		id.Permissions = nodeScoped(id.Permissions, nodeIDOf(s.modelState(), rec.member))
	}
	return id
}

// nodeScoped limits each permission to the node id.
func nodeScoped(perms []string, node string) []string {
	out := make([]string, 0, len(perms))
	for _, p := range perms {
		base, _, _ := strings.Cut(p, "@")
		out = append(out, base+"@node:"+node)
	}
	return out
}

// apiIdentity is a session as the API sees it.
func apiIdentity(rec *sessionRecord) confapi.Identity {
	p := rec.principal
	return confapi.Identity{Name: rec.user, Permissions: p.Permissions, Token: p.Source == identity.SourceToken,
		// The built-in administrator and the host's break-glass group may
		// act when the cluster cannot.
		BreakGlass: p.BreakGlass || (p.Source == identity.SourceLocal && p.Can("*", "write")),
		// verifyForwarded makes this principal for the system actor only.
		System: p.Source == "system" && rec.user == "system"}
}

// localOnly reports whether a write concerns this member alone and is
// never passed on to the leader. Preferences replicate with the secret
// store; they need no leader.
func localOnly(path string) bool {
	if strings.HasPrefix(path, "/api/v1/preferences/") {
		return true
	}
	// "Update now" of a dynamic DNS entry is this member's own runner and
	// address (ADR 0035): the leader may not even hold the address.
	if strings.HasPrefix(path, "/api/v1/dynamic-dns/") && strings.HasSuffix(path, "/update") {
		return true
	}
	switch path {
	case "/api/v1/cluster/init", "/api/v1/cluster/join", "/api/v1/cluster/override", "/api/v1/ha/stonith",
		// A member's backup holds its own consensus state.
		"/api/v1/cluster/snapshot":
		return true
	}
	return false
}

// forwarded is who asks, as a member passes a request on to the leader:
// the identity it decided on, and what the leader needs to decide again.
type forwarded struct {
	confapi.Identity
	// Token is the request's credential: its session's token, or its API
	// token. The leader finds the session or the token by it itself (ADR
	// 0055); the name a session is stored by proves nothing, every
	// member can list it.
	Token string `json:"token,omitempty"`
	// Login is the sign-in as the member states it: what the builds from
	// before ADR 0055 go by, sent and taken only while one of them is a
	// member (former).
	Login      *identity.Login `json:"login,omitempty"`
	TokenOwner string          `json:"token_owner,omitempty"`
	TokenName  string          `json:"token_name,omitempty"`
	// System is the member's own engine acting as the actor system (access
	// grants; users a sign-in registers; device certificates), not a person.
	System bool `json:"system,omitempty"`
	// SignIn is a sign-in, with its proof in the request: Client is the
	// browser's address, TLS whether it reached the member over TLS.
	SignIn bool   `json:"sign_in,omitempty"`
	Client string `json:"client,omitempty"`
	TLS    bool   `json:"tls,omitempty"`
}

// systemKinds are what the system actor writes through the leader: a
// forward as the system reaches these kinds' endpoints and the
// confirmation only, with write on their areas, whatever the member
// claims (GHSA-cmf6-w93v-4r68).
var systemKinds = []model.Kind{model.KindAccessGrant, model.KindUser, model.KindNACEndpoint, model.KindDeviceCertificate}

// systemPath reports whether a forward as the system may reach path: the
// collection or an object of a systemKinds kind, or the confirmation.
func systemPath(path string) bool {
	if path == "/api/v1/apply/confirm" {
		return true
	}
	rest, ok := strings.CutPrefix(path, "/api/v1/")
	if !ok {
		return false
	}
	plural, id, _ := strings.Cut(rest, "/")
	for _, k := range systemKinds {
		if info, ok := model.Lookup(string(k)); ok && info.Plural == plural && !strings.Contains(id, "/") {
			return true
		}
	}
	return false
}

// forwardedIdentity is who asks, as a member passes the request r of the
// session rec on to the leader.
func (s *Server) forwardedIdentity(r *http.Request, rec *sessionRecord) forwarded {
	fw := forwarded{Identity: apiIdentity(rec)}
	if rec.principal.Source == identity.SourceToken {
		fw.TokenOwner, fw.TokenName, _ = strings.Cut(rec.principal.Name, "/")
	}
	if rec.key != "" || fw.TokenOwner != "" {
		fw.Token = requestToken(r)
	}
	if s.former() {
		fw.Login = rec.login
	}
	return fw
}

// verifyForwarded works out on the leader who a forwarded request is
// from and what they may do: a session the leader looks up itself, a
// token it finds again, the member's engine as the system actor, or the
// member's break-glass access without a session (its control socket).
func (s *Server) verifyForwarded(st *confstore.State, fw forwarded, via string) (*sessionRecord, error) {
	principal := func(p identity.Principal) *sessionRecord {
		return &sessionRecord{user: p.Name, role: p.LegacyRole(), principal: p}
	}
	if st == nil && !fw.BreakGlass {
		return nil, errors.New("the leader has no model to check against")
	}
	switch {
	case fw.TokenOwner != "":
		// The token itself, checked against its hash as on any request;
		// a member from before ADR 0055 names it only.
		t, ok := confapi.FindToken(st, fw.Token, time.Now())
		if fw.Token == "" && s.former() {
			t, ok = namedToken(st, fw.TokenOwner, fw.TokenName)
		}
		if !ok || t.Owner != fw.TokenOwner || t.Name != fw.TokenName {
			return nil, errors.New("the token is not valid on the leader")
		}
		return principal(identity.Principal{Name: t.Owner + "/" + t.Name, Source: identity.SourceToken, Permissions: t.Permissions}), nil
	case fw.Token != "":
		// A cluster session, or one of the forwarding member's own, whose
		// rights then reach that member only (ADR 0055).
		tok := strings.TrimPrefix(fw.Token, mobileTokenPrefix)
		if !validEntryID(tok) {
			return nil, errors.New("the leader does not know this session")
		}
		key := s.keyOf(tok)
		rec := s.sessionAt("", key)
		if rec == nil && via != "" {
			rec = s.sessionAt(via, key)
		}
		if rec == nil || time.Now().After(rec.expiresAt) || !s.current(rec) {
			return nil, errors.New("the leader does not know this session")
		}
		if rec.member != "" && s.Engine != nil && rec.principal.BreakGlass {
			s.Engine.Audit(rec.user, "authz_forwarded_breakglass", fmt.Sprintf(`{"via":%q}`, via), nil)
		}
		return rec, nil
	case fw.Login != nil && s.former():
		// A member from before ADR 0055 states the login.
		p, err := identity.Resolve(st, *fw.Login)
		if err != nil {
			return nil, err
		}
		return principal(p), nil
	case fw.System:
		allowed := map[string]bool{}
		for _, k := range systemKinds {
			if info, ok := model.Lookup(string(k)); ok {
				area, _, _ := strings.Cut(info.Menu, "/")
				allowed[area+":write"] = true
			}
		}
		// The rights are the leader's to give, not the member's to state.
		perms := make([]string, 0, len(allowed))
		for p := range allowed {
			perms = append(perms, p)
		}
		sort.Strings(perms)
		if fw.Name != "system" {
			return nil, errors.New("the system actor is called system")
		}
		if s.Engine != nil {
			s.Engine.Audit("system", "authz_forwarded_system", fmt.Sprintf(`{"via":%q,"permissions":%q}`, via, strings.Join(perms, ",")), nil)
		}
		return principal(identity.Principal{Name: "system", Source: "system", Permissions: perms}), nil
	case fw.BreakGlass:
		// A member's break-glass account is that member's: through the
		// leader it reaches what is scoped to that node and nothing else
		// (GHSA-cmf6-w93v-4r68).
		if via == "" {
			return nil, errors.New("a break-glass login names its member")
		}
		p := identity.Principal{Name: fw.Name, Source: "cluster", Permissions: nodeScoped(fw.Permissions, nodeIDOf(st, via)), BreakGlass: true}
		if s.Engine != nil {
			s.Engine.Audit(fw.Name, "authz_forwarded_breakglass", fmt.Sprintf(`{"via":%q}`, via), nil)
		}
		return principal(p), nil
	}
	return nil, errors.New("the leader cannot tell who this is")
}

// namedToken is the API token owner/name, while it is good.
func namedToken(st *confstore.State, owner, name string) (*model.APIToken, bool) {
	for _, e := range st.List(model.KindAPIToken) {
		t := e.(*model.APIToken)
		if t.Owner == owner && t.Name == name && !t.Disabled && (t.ExpiresAt == nil || time.Now().Before(*t.ExpiresAt)) {
			return t, true
		}
	}
	return nil, false
}
