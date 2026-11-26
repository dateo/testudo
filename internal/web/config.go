package web

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"strings"

	"github.com/noahzmr/testudo/internal/confapi"
	"github.com/noahzmr/testudo/internal/fwrender"
	"github.com/noahzmr/testudo/internal/identity"
	"github.com/noahzmr/testudo/internal/intel"
	"github.com/noahzmr/testudo/internal/model"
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
		IntelExport: func(w io.Writer, id, name, format string) error {
			if st := s.Engine.Intel(); st != nil {
				return st.Export(w, id, name, format)
			}
			return intel.ErrNoRecords
		},
		IntelPreview: func(ctx context.Context, src *model.IntelSource, content io.Reader) (any, error) {
			return s.Engine.PreviewIntel(ctx, src, content)
		},
		Naming:            func() any { return s.Engine.EffectiveNaming() },
		NamingTest:        func(r *http.Request, name string) any { return s.Engine.TestNaming(r.Context(), name) },
		Keys:              s.Engine,
		Certs:             s.Engine,
		Secrets:           s.Engine,
		Cluster:           s.Engine,
		SiteFlows:         s.Engine.SiteFlows,
		DHCPLeases:        s.Engine.DHCPLeases,
		Intel:             s.Engine.IntelIndex,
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
			return apiIdentity(rec), true
		},
	}
	s.Engine.SetConfigNotify(api.Notice)
	mux.HandleFunc("/api/v1/", func(w http.ResponseWriter, r *http.Request) {
		rec := s.session(r)
		if rec == nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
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
				id, _ := json.Marshal(apiIdentity(rec))
				s.Engine.Cluster().Forward(w, r, string(id))
				return
			}
		}
		api.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), sessionCtxKey, rec)))
	})
	// The other side of that: requests members pass on to this one. Only
	// members can reach the endpoint, so the identity they name is the one
	// they authenticated.
	s.Engine.SetClusterForwarded(func(w http.ResponseWriter, r *http.Request, id string) {
		var who confapi.Identity
		if json.Unmarshal([]byte(id), &who) != nil || who.Name == "" {
			http.Error(w, "no identity", http.StatusBadRequest)
			return
		}
		p := identity.Principal{Name: who.Name, Source: "cluster", Permissions: who.Permissions, BreakGlass: who.BreakGlass}
		if who.Token {
			p.Source = identity.SourceToken
		}
		rec := &sessionRecord{user: who.Name, role: p.LegacyRole(), principal: p}
		api.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), sessionCtxKey, rec)))
	})
	return nil
}

// apiIdentity is a session as the API sees it.
func apiIdentity(rec *sessionRecord) confapi.Identity {
	p := rec.principal
	return confapi.Identity{Name: rec.user, Permissions: p.Permissions, Token: p.Source == identity.SourceToken,
		// The built-in administrator and the host's break-glass group may
		// act when the cluster cannot.
		BreakGlass: p.BreakGlass || (p.Source == identity.SourceLocal && p.Can("*", "write"))}
}

// localOnly reports whether a write concerns this member alone and is
// never passed on to the leader. Preferences replicate with the secret
// store; they need no leader.
func localOnly(path string) bool {
	if strings.HasPrefix(path, "/api/v1/preferences/") {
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
