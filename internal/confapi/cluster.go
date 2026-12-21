package confapi

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/dateo/testudo/internal/authz"
	"github.com/dateo/testudo/internal/confapply"
	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
)

// ClusterArea guards the cluster endpoints.
const ClusterArea = "cluster"

// ClusterAdmin is this node's cluster membership as the API uses it.
type ClusterAdmin interface {
	ClusterStatus() any
	ClusterInit(ctx context.Context) error
	ClusterJoin(ctx context.Context, token string) error
	ClusterToken(ttl time.Duration, voter bool) (string, error)
	ClusterMember(id, action string) error
	ClusterTransfer() error
	ClusterMoveSignIns(ctx context.Context, actor string) error
	ClusterSnapshot() error
	ClusterOverride(ctx context.Context, actor, reason string, ops []confstore.Op) (confapply.LocalOverride, error)
	ClusterResolveOverride(ctx context.Context, actor string) (confapply.LocalOverride, error)
}

func (s *Server) clusterWrite(w http.ResponseWriter, r *http.Request) bool {
	if s.Cluster == nil {
		fail(w, http.StatusServiceUnavailable, "unavailable", "clustering is not available on this node")
		return false
	}
	if !who(r).Can(ClusterArea, "write") {
		fail(w, http.StatusForbidden, "forbidden", "needs cluster:write")
		return false
	}
	return true
}

func (s *Server) clusterDone(w http.ResponseWriter, err error) {
	if err != nil {
		fail(w, http.StatusConflict, "refused", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.Cluster.ClusterStatus())
}

// clusterStatus describes the cluster as this member sees it: members and
// their roles, what each one applied, what is pending, whether there is a
// quorum, and the consensus numbers.
func (s *Server) clusterStatus(w http.ResponseWriter, r *http.Request) {
	if s.Cluster == nil {
		writeJSON(w, http.StatusOK, map[string]any{"enabled": false, "member": false})
		return
	}
	if !who(r).Can(ClusterArea, "read") {
		fail(w, http.StatusForbidden, "forbidden", "needs cluster:read")
		return
	}
	writeJSON(w, http.StatusOK, s.Cluster.ClusterStatus())
}

func (s *Server) clusterInit(w http.ResponseWriter, r *http.Request) {
	if s.clusterWrite(w, r) {
		s.clusterDone(w, s.Cluster.ClusterInit(r.Context()))
	}
}

func (s *Server) clusterJoin(w http.ResponseWriter, r *http.Request) {
	if !s.clusterWrite(w, r) {
		return
	}
	var in struct {
		Token string `json:"token"`
	}
	body, err := readBody(w, r, 1<<14)
	if err != nil || json.Unmarshal(body, &in) != nil || in.Token == "" {
		fail(w, http.StatusBadRequest, "bad_request", "give the join token")
		return
	}
	s.clusterDone(w, s.Cluster.ClusterJoin(r.Context(), in.Token))
}

// clusterToken issues a join token: good once, for a limited time, for a
// voter or for a member that only receives the model.
func (s *Server) clusterToken(w http.ResponseWriter, r *http.Request) {
	if !s.clusterWrite(w, r) {
		return
	}
	var in struct {
		TTLMinutes int  `json:"ttl_minutes"`
		Voter      bool `json:"voter"`
	}
	body, err := readBody(w, r, 1<<10)
	if err != nil || (len(body) > 0 && json.Unmarshal(body, &in) != nil) || in.TTLMinutes < 0 || in.TTLMinutes > 24*60 {
		fail(w, http.StatusBadRequest, "bad_request", "ttl_minutes must be between 1 and 1440")
		return
	}
	if in.TTLMinutes == 0 {
		in.TTLMinutes = 30
	}
	token, err := s.Cluster.ClusterToken(time.Duration(in.TTLMinutes)*time.Minute, in.Voter)
	if err != nil {
		fail(w, http.StatusConflict, "refused", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"token": token, "voter": in.Voter, "expires_in_minutes": in.TTLMinutes})
}

func (s *Server) clusterMember(w http.ResponseWriter, r *http.Request) {
	if !s.clusterWrite(w, r) {
		return
	}
	action := r.PathValue("action")
	if r.Method == http.MethodDelete {
		action = "remove"
	}
	s.clusterDone(w, s.Cluster.ClusterMember(r.PathValue("id"), action))
}

func (s *Server) clusterTransfer(w http.ResponseWriter, r *http.Request) {
	if s.clusterWrite(w, r) {
		s.clusterDone(w, s.Cluster.ClusterTransfer())
	}
}

// clusterMoveSignIns moves the cluster's sign-ins to the leader without
// waiting for every member to run a build that keeps them so (ADR 0055):
// for a member that will never be upgraded, or one that is suspected.
func (s *Server) clusterMoveSignIns(w http.ResponseWriter, r *http.Request) {
	if s.clusterWrite(w, r) {
		s.clusterDone(w, s.Cluster.ClusterMoveSignIns(r.Context(), who(r).Name))
	}
}

// clusterSnapshot has the consensus state written to a snapshot, for a
// backup of this member.
func (s *Server) clusterSnapshot(w http.ResponseWriter, r *http.Request) {
	if s.clusterWrite(w, r) {
		s.clusterDone(w, s.Cluster.ClusterSnapshot())
	}
}

// clusterOverride changes what runs on this member only, while it is cut
// off from the cluster. It needs more than a permission: the caller has to
// be a break-glass administrator (the built-in account, or a host account
// in the break-glass group). The model is not touched; the override shows
// up for review when the member is back.
func (s *Server) clusterOverride(w http.ResponseWriter, r *http.Request) {
	if !s.clusterWrite(w, r) {
		return
	}
	id := who(r)
	if !id.BreakGlass {
		fail(w, http.StatusForbidden, "forbidden", "a local override needs a break-glass administrator: the built-in account or a host account in the break-glass group")
		return
	}
	var in struct {
		Reason string         `json:"reason"`
		Ops    []confstore.Op `json:"ops"`
	}
	body, err := readBody(w, r, 4<<20)
	if err != nil || json.Unmarshal(body, &in) != nil || in.Reason == "" || len(in.Ops) == 0 {
		fail(w, http.StatusBadRequest, "bad_request", "give a reason and the changes")
		return
	}
	o, err := s.Cluster.ClusterOverride(r.Context(), id.Name, in.Reason, in.Ops)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

// clusterResolveOverride ends the local override and returns its changes,
// to be made again as an ordinary change or dropped.
func (s *Server) clusterResolveOverride(w http.ResponseWriter, r *http.Request) {
	if !s.clusterWrite(w, r) {
		return
	}
	o, err := s.Cluster.ClusterResolveOverride(r.Context(), who(r).Name)
	if err != nil {
		fail(w, http.StatusConflict, "refused", "no local override is in force")
		return
	}
	writeJSON(w, http.StatusOK, o)
}

// siteFlows joins what the members of the cluster saw of the same
// connections: where each was seen, over which tunnel and path. The flows
// are fetched from the members when asked, not replicated. ?all=1 also
// lists connections only one member saw.
func (s *Server) siteFlows(w http.ResponseWriter, r *http.Request) {
	if s.SiteFlows == nil {
		fail(w, http.StatusServiceUnavailable, "unavailable", "flows are not available on this node")
		return
	}
	if !who(r).Can(ClusterArea, "read") {
		fail(w, http.StatusForbidden, "forbidden", "needs cluster:read")
		return
	}
	writeJSON(w, http.StatusOK, s.SiteFlows(r.Context(), r.URL.Query().Get("all") == "1"))
}

// stonith fences this node's HA partner if it does not answer.
func (s *Server) stonith(w http.ResponseWriter, r *http.Request) {
	if !who(r).Can(ClusterArea, "write") {
		fail(w, http.StatusForbidden, "forbidden", "needs cluster:write")
		return
	}
	if s.Stonith == nil {
		fail(w, http.StatusServiceUnavailable, "unavailable", "fencing is not available on this node")
		return
	}
	did, err := s.Stonith(r.Context())
	// The engine records the fencing as system; this row names who asked.
	if s.AuditWrite != nil {
		args, _ := json.Marshal(map[string]string{"result": did})
		s.AuditWrite(who(r).Name, "ha.stonith_request", string(args), err)
	}
	if err != nil {
		fail(w, http.StatusBadGateway, "fence_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"result": did})
}

// fenceStatus asks a fence device for its node's power state.
func (s *Server) fenceStatus(w http.ResponseWriter, r *http.Request) {
	if !who(r).Can(ClusterArea, "read") {
		fail(w, http.StatusForbidden, "forbidden", "needs cluster:read")
		return
	}
	if s.FenceStatus == nil {
		fail(w, http.StatusServiceUnavailable, "unavailable", "fencing is not available on this node")
		return
	}
	state, err := s.FenceStatus(r.Context(), r.PathValue("id"))
	if err != nil {
		fail(w, http.StatusBadGateway, "fence_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"power": state})
}

// voucherCodes lists a voucher batch's codes. They let devices onto the
// network, so seeing them takes the right to change access.
func (s *Server) voucherCodes(w http.ResponseWriter, r *http.Request) {
	// Printing a batch's codes is its export action, at the batch's scope:
	// a front desk prints the vouchers of its site (#154).
	st := s.Store.Current()
	exports := false
	if o, ok := st.Get(model.KindVoucherBatch, r.PathValue("id")); ok {
		exports = authz.Decide(who(r).Permissions, authz.Request{Action: "export", Resource: "access.voucher_batch",
			Scope: o.GetMeta().Scope, Object: o}, SiteOf(st)).Allow
	}
	if !exports && !who(r).Can("access", "write") {
		fail(w, http.StatusForbidden, "forbidden", "needs access.voucher_batch:export for the batch, or access:write")
		return
	}
	if s.VoucherCodes == nil {
		fail(w, http.StatusServiceUnavailable, "unavailable", "vouchers are not available on this node")
		return
	}
	codes, err := s.VoucherCodes(r.PathValue("id"))
	// Who saw a batch's codes (never the codes themselves).
	if s.AuditWrite != nil {
		args, _ := json.Marshal(map[string]string{"batch": r.PathValue("id")})
		s.AuditWrite(who(r).Name, "voucher_batch.codes", string(args), err)
	}
	if err != nil {
		fail(w, http.StatusConflict, "unavailable", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, codes)
}
