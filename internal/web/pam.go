package web

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/dateo/testudo/internal/model"
	"net/http"
	"time"

	"github.com/dateo/testudo/internal/auth"
	"github.com/dateo/testudo/internal/pam"
	"github.com/dateo/testudo/internal/storage"
)

// Privileged access (PAM). Role gating lives in protect: requests and
// revocations need operator, approve/deny need an approver (approverOnly),
// break-glass needs admin (adminOnly). Resources, policies and which peer
// belongs to whom are objects of the model (the Access section).
// The manager re-checks the subject's role anyway - the HTTP layer is not the
// only guard.

// subjectFrom builds the PAM subject for the logged-in user.
func (s *Server) subjectFrom(r *http.Request) pam.Subject {
	rec, _ := r.Context().Value(sessionCtxKey).(*sessionRecord)
	if rec == nil {
		return pam.Subject{Role: auth.RoleViewer}
	}
	return pam.Subject{Name: rec.user, Role: rec.role, MFA: s.hasFactor(rec.login)}
}

// accessManager is the engine's access manager, nil while it is off.
func (s *Server) accessManager() *pam.Manager {
	if s.testPAM != nil {
		return s.testPAM
	}
	return s.Engine.PAM()
}

const pamUnavailable = "privileged access unavailable: needs storage, netops and the firewall policy"

func (s *Server) pamManager(w http.ResponseWriter) (*pam.Manager, bool) {
	m := s.accessManager()
	if m == nil {
		http.Error(w, pamUnavailable, http.StatusServiceUnavailable)
		return nil, false
	}
	return m, true
}

// pamStatus is the HTTP status of an error of the access manager.
func pamStatus(err error) int {
	switch {
	case errors.Is(err, pam.ErrForbidden), errors.Is(err, pam.ErrSelfApproval):
		return http.StatusForbidden
	case errors.Is(err, pam.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, pam.ErrState):
		return http.StatusConflict
	default:
		return http.StatusUnprocessableEntity
	}
}

// decidable are the pending requests subj may decide, oldest first, with
// their resources' names: never their own, none for a role that cannot
// approve. The Access tab, its overview and the approver's phone all list
// these, so a request shows up for the same people everywhere.
func decidable(ctx context.Context, m *pam.Manager, subj pam.Subject) ([]approvalView, error) {
	pending, err := m.Pending(ctx, subj)
	if err != nil {
		return nil, err
	}
	names := map[string]string{}
	for _, res := range m.Resources() {
		names[res.ID] = res.Name
	}
	out := []approvalView{}
	for _, g := range pending {
		out = append(out, approvalView{ID: g.ID, User: g.User, ResourceID: g.ResourceID, Resource: names[g.ResourceID],
			Justification: g.Justification, Ticket: g.Ticket, TTL: g.TTL, RequestedAt: g.RequestedAt})
	}
	return out, nil
}

func writePAMErr(w http.ResponseWriter, err error) {
	http.Error(w, err.Error(), pamStatus(err))
}

// handlePAM returns the whole access picture for the Access tab.
func (s *Server) handlePAM(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	m, ok := s.pamManager(w)
	if !ok {
		return
	}
	ov, err := m.Overview(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	subj := s.subjectFrom(r)
	// The requests the caller may decide: the tab offers Approve and Deny
	// on these and on nothing else.
	pending, err := decidable(r.Context(), m, subj)
	if err != nil {
		writeErr(w, err)
		return
	}
	decide := map[string]bool{}
	for _, g := range pending {
		decide[g.ID] = true
	}
	// Brokered sessions: launch URLs for the requester's own active grants.
	launch := map[string]string{}
	for _, g := range ov.Grants {
		if g.User == subj.Name {
			if u := m.LaunchURL(g); u != "" {
				launch[g.ID] = u
			}
		}
	}
	caPub, caFP, hostPub, hostFP, prevUser, prevHost, caErr := "", "", "", "", "", "", ""
	if ca, err := s.Engine.SSHCA(); err == nil {
		caPub, caFP = ca.PublicKey(), ca.Fingerprint()
		hostPub, hostFP = ca.HostPublicKey(), ca.HostFingerprint()
		// This member's keys from before the CA was the cluster's (#21).
		prevUser, prevHost = ca.Previous()
	} else {
		caErr = err.Error()
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"overview":    ov,
		"me":          subj.Name,
		"role":        subj.Role,
		"can_approve": subj.Role.CanApprove(),
		"can_request": subj.Role.AtLeast(auth.RoleOperator),
		"is_admin":    subj.Role == auth.RoleAdmin,
		"mfa":         subj.MFA,
		"now":         time.Now().Format(time.RFC3339),
		"launch_urls": launch,
		"decidable":   decide,
		// Active grants that wait for another one, with why (ADR 0045).
		"waiting":    m.Waiting(ov.Grants),
		"ssh_ca_key": caPub,
		"ssh_ca_fp":  caFP,
		// The host CA (ADR 0036, DA6): what clients trust for the ssh
		// resources' names, and the known_hosts line that says so.
		"ssh_host_ca_key": hostPub,
		"ssh_ca_error":    caErr,
		"ssh_ca_previous": map[string]string{"user": prevUser, "host": prevHost},
		"ssh_host_ca_fp":  hostFP,
		"ssh_known_hosts": s.Engine.SSHKnownHosts(),
		"ssh_host_keys":   s.Engine.HostCertStatuses(r.Context()),
		// The node's remote gateway (ADR 0046): its mode, or "" for none.
		"gateway": gatewayMode(s.Engine.RemoteGateway("")),
	})
}

// handlePAMSSHCert signs the caller's SSH public key for one of their active
// ssh grants (principal = resource login, validity = grant window,
// source-address = their peer addresses). The certificate contains no secret.
func (s *Server) handlePAMSSHCert(w http.ResponseWriter, r *http.Request) {
	var b struct {
		GrantID   string `json:"grant_id"`
		PublicKey string `json:"public_key"`
	}
	if !readJSON(w, r, &b) {
		return
	}
	cert, principals, err := s.Engine.IssueSSHCert(r.Context(), actorFrom(r), b.GrantID, b.PublicKey)
	if err != nil {
		writePAMErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"certificate": cert,
		"principals":  principals,
		"hint":        "save as ~/.ssh/<key>-cert.pub next to your private key; ssh " + principals[0] + "@<target> then uses it automatically",
	})
}

// handlePAMSSHHostCert signs an ssh resource's host key with the host CA
// for its names and addresses (ADR 0036, DA6). The certificate goes on the
// target as its HostCertificate; it holds no secret.
func (s *Server) handlePAMSSHHostCert(w http.ResponseWriter, r *http.Request) {
	var b struct {
		ResourceID string `json:"resource_id"`
	}
	if !readJSON(w, r, &b) {
		return
	}
	cert, principals, until, err := s.Engine.IssueSSHHostCert(r.Context(), actorFrom(r), b.ResourceID)
	if err != nil {
		writePAMErr(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"certificate": cert,
		"principals":  principals,
		"valid_until": until.UTC().Format(time.RFC3339),
		"hint": "on the target: save as /etc/ssh/ssh_host_ed25519_key-cert.pub (next to the host key it signs), add HostCertificate " +
			"with that path to sshd_config and reload sshd; renew before " + until.UTC().Format("2006-01-02"),
	})
}

func (s *Server) handlePAMRequest(w http.ResponseWriter, r *http.Request) {
	var b struct {
		ResourceID    string `json:"resource_id"`
		TTLSec        int    `json:"ttl_sec"`
		Justification string `json:"justification"`
		Ticket        string `json:"ticket"`
	}
	if !readJSON(w, r, &b) {
		return
	}
	m, ok := s.pamManager(w)
	if !ok {
		return
	}
	g, err := m.Request(r.Context(), s.subjectFrom(r), b.ResourceID, time.Duration(b.TTLSec)*time.Second, b.Justification, b.Ticket)
	if err != nil {
		writePAMErr(w, err)
		return
	}
	writeGrant(w, g)
}

func (s *Server) handlePAMApprove(w http.ResponseWriter, r *http.Request) {
	var b struct {
		GrantID string `json:"grant_id"`
	}
	if !readJSON(w, r, &b) {
		return
	}
	m, ok := s.pamManager(w)
	if !ok {
		return
	}
	g, err := m.Approve(r.Context(), s.subjectFrom(r), b.GrantID)
	if err != nil {
		writePAMErr(w, err)
		return
	}
	writeGrant(w, g)
}

func (s *Server) handlePAMDeny(w http.ResponseWriter, r *http.Request) {
	var b struct {
		GrantID string `json:"grant_id"`
		Reason  string `json:"reason"`
	}
	if !readJSON(w, r, &b) {
		return
	}
	m, ok := s.pamManager(w)
	if !ok {
		return
	}
	g, err := m.Deny(r.Context(), s.subjectFrom(r), b.GrantID, b.Reason)
	if err != nil {
		writePAMErr(w, err)
		return
	}
	writeGrant(w, g)
}

func (s *Server) handlePAMRevoke(w http.ResponseWriter, r *http.Request) {
	var b struct {
		GrantID string `json:"grant_id"`
		Reason  string `json:"reason"`
	}
	if !readJSON(w, r, &b) {
		return
	}
	m, ok := s.pamManager(w)
	if !ok {
		return
	}
	g, err := m.Revoke(r.Context(), s.subjectFrom(r), b.GrantID, b.Reason)
	if err != nil {
		writePAMErr(w, err)
		return
	}
	writeGrant(w, g)
}

func (s *Server) handlePAMBreakGlass(w http.ResponseWriter, r *http.Request) {
	var b struct {
		ResourceID    string `json:"resource_id"`
		TTLSec        int    `json:"ttl_sec"`
		Justification string `json:"justification"`
	}
	if !readJSON(w, r, &b) {
		return
	}
	m, ok := s.pamManager(w)
	if !ok {
		return
	}
	g, err := m.BreakGlass(r.Context(), s.subjectFrom(r), b.ResourceID, time.Duration(b.TTLSec)*time.Second, b.Justification)
	if err != nil {
		writePAMErr(w, err)
		return
	}
	writeGrant(w, g)
}

func writeGrant(w http.ResponseWriter, g storage.PAMGrant) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(g)
}

// ensure the context import is used even if handlers change shape.
var _ = context.Background

// gatewayMode is managed, external, or "" without a gateway.
func gatewayMode(g *model.RemoteGateway) string {
	if g == nil {
		return ""
	}
	return g.Mode
}
