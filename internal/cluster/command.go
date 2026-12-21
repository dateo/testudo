// Package cluster replicates the control plane between nodes with Raft:
// the configuration model, change sets, the state of a rollout, secrets
// (sealed), and who the members are. Packets, sessions and flow records
// never go through it.
//
// The configuration store is the state machine. A write is prepared on the
// leader, agreed on, and applied by every member; an object's version is
// the same number everywhere.
package cluster

import (
	"encoding/json"
	"time"

	"github.com/dateo/testudo/internal/confstore"
)

// Command is one entry of the replicated log. Every entry says what it is
// and in which version of its format, so that members running different
// builds during an upgrade never guess.
type Command struct {
	Type    string          `json:"type"`
	Version int             `json:"v"`
	Actor   string          `json:"actor,omitempty"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// Command types.
const (
	CmdRecord  = "record"       // a configuration record and what travels with it (RecordEntry)
	CmdSeed    = "seed"         // the whole model, for a cluster started from an existing node
	CmdResult  = "apply_result" // a member reports how applying a record went
	CmdPending = "pending"      // a change waits for confirmation, or no longer does
	CmdRollout = "rollout"      // a rollout moves from the canary to everyone
	CmdMember  = "member"       // a member announces its build and addresses
	CmdSecret  = "secret"       // a sealed secret is stored or removed
	CmdRevoke  = "revoke"       // a member's certificate is no longer accepted
	CmdToken   = "token"        // a join token is issued or used up
	CmdTrust   = "trust"        // the trust bundle changes (TrustOp)
)

// CapSignIns is a capability, never a command: the member's build keeps
// sign-ins as ADR 0055 has it. Members keep the former way until every
// member announces it (Manager.SignInsAtLeader).
const CapSignIns = "sign_ins"

// Supported lists the command types this build can apply and the highest
// format version of each. A member announces this map; the leader proposes
// a command only when every voter can apply it.
var Supported = map[string]int{
	CmdRecord: 1, CmdSeed: 1, CmdResult: 1, CmdPending: 1, CmdRollout: 1, CmdMember: 1, CmdSecret: 1, CmdRevoke: 1, CmdToken: 1, CmdTrust: 1,
	CapSignIns: 1,
}

// Member is what a node announces about itself.
type Member struct {
	ID     string `json:"id"`
	Name   string `json:"name,omitempty"`
	Build  string `json:"build,omitempty"`
	Schema int    `json:"schema"`
	Raft   string `json:"raft"` // address of the consensus transport
	API    string `json:"api"`  // address of the member API
	Serial string `json:"serial,omitempty"`
	Voter  bool   `json:"voter"`
	// Commands is the member's Supported map.
	Commands map[string]int `json:"commands"`
	// MeshKey is the public key of the member's fabric tunnels. The
	// private key stays on the member; the leader copies this one into the
	// member's cluster_node object.
	MeshKey string `json:"mesh_key,omitempty"`
	// KeyHash is the SHA-256 of the public key of the member's certificate
	// (its SubjectPublicKeyInfo), PrevKeyHash the one before the last
	// renewal, Issuer the authority that signed it and PrevSerial the
	// serial before. The leader records them when it signs; a member's own
	// announcement does not change them (ADR 0050).
	KeyHash     string `json:"key_hash,omitempty"`
	PrevKeyHash string `json:"prev_key_hash,omitempty"`
	Issuer      string `json:"issuer,omitempty"`
	PrevSerial  string `json:"prev_serial,omitempty"`
	// Trusts lists the active authorities the member has in its bundle, as
	// it announces them: a voter signs with its own authority only once
	// every member trusts it.
	Trusts []string `json:"trusts,omitempty"`
}

// Authority is a signing authority of the trust bundle: a voter's own, or
// the cluster's first one (legacy) until every member has moved off it.
type Authority struct {
	ID     string `json:"id"` // SHA-256 of the certificate (DER), hex
	Member string `json:"member,omitempty"`
	Cert   []byte `json:"cert"`  // PEM
	State  string `json:"state"` // AuthorityActive, AuthorityLegacy or AuthorityRetiring
}

// States of an authority.
const (
	AuthorityActive = "active"
	AuthorityLegacy = "legacy"
	// AuthorityRetiring is trusted and signs nothing: its member no
	// longer votes; it leaves the bundle once no member's certificate is
	// from it.
	AuthorityRetiring = "retiring"
)

// TrustOp changes the trust bundle: adds an authority, removes one, or
// turns on the checks of member keys; or moves the cluster's sign-ins
// (ADR 0055).
type TrustOp struct {
	Add    *Authority `json:"add,omitempty"`
	Remove string     `json:"remove,omitempty"`
	Pin    bool       `json:"pin,omitempty"`
	// SignIns moves the sign-ins to the leader for good (State.SignIns).
	SignIns bool `json:"sign_ins,omitempty"`
}

// Result is a member's report on applying the model up to Index.
type Result struct {
	Node  string    `json:"node"`
	Index int64     `json:"index"`
	OK    bool      `json:"ok"`
	Error string    `json:"error,omitempty"`
	At    time.Time `json:"at"`
	// Drift says what the running system differs in from the model, as
	// last seen; empty when it matches.
	Drift string `json:"drift,omitempty"`
}

// Pending is a change that is live and waits to be confirmed.
type Pending struct {
	Index    int64     `json:"index"`
	Actor    string    `json:"actor"`
	Note     string    `json:"note,omitempty"`
	Deadline time.Time `json:"deadline"`
}

// Rollout phases.
const (
	PhaseCanary = "canary" // only the canary applies
	PhaseAll    = "all"    // every member applies
)

// Rollout says how far a change may spread. While the phase is canary,
// only the canary member applies records up to Index; the others keep what
// they run.
type Rollout struct {
	Index  int64  `json:"index"`
	Canary string `json:"canary"`
	Phase  string `json:"phase"`
	// MaxFailed is how many members may fail before the change is taken
	// back everywhere.
	MaxFailed int `json:"max_failed,omitempty"`
}

// RecordEntry is a configuration record together with the state of its
// rollout. They are one log entry on purpose: a record must never become
// effective without the deadline by which someone has to confirm it. That
// includes a record whose proposal failed on a leader that was cut off and
// which is agreed on later after all; it arrives with a deadline that has
// passed, and is rolled back.
type RecordEntry struct {
	Record confstore.Record `json:"record"`
	// Pending and Rollout replace the current ones when SetPending or
	// SetRollout is set; a nil value then clears.
	Pending    *Pending `json:"pending,omitempty"`
	SetPending bool     `json:"set_pending,omitempty"`
	Rollout    *Rollout `json:"rollout,omitempty"`
	SetRollout bool     `json:"set_rollout,omitempty"`
}

// Token is a join token as the cluster remembers it: by hash, until it is
// used or expires.
type Token struct {
	Hash    string    `json:"hash"`
	Expires time.Time `json:"expires"`
	// Voter says whether the member that joins with it becomes a voter.
	Voter  bool `json:"voter"`
	Remove bool `json:"remove,omitempty"`
}

// SecretOp stores or removes one sealed secret.
type SecretOp struct {
	Name   string `json:"name"`
	Sealed []byte `json:"sealed,omitempty"`
	Remove bool   `json:"remove,omitempty"`
}

// State is the replicated state next to the model.
type State struct {
	Members map[string]Member `json:"members"`
	Results map[string]Result `json:"results"`
	Pending *Pending          `json:"pending,omitempty"`
	Rollout *Rollout          `json:"rollout,omitempty"`
	// Revoked maps certificate serials to when they were revoked.
	Revoked map[string]time.Time `json:"revoked,omitempty"`
	// Secrets holds sealed secrets by name.
	Secrets map[string][]byte `json:"secrets,omitempty"`
	// Tokens holds unused join tokens by hash.
	Tokens map[string]Token `json:"tokens,omitempty"`
	// Authorities is the trust bundle by authority ID; empty in a cluster
	// that has not moved to it yet (ADR 0050).
	Authorities map[string]Authority `json:"authorities,omitempty"`
	// Pinned: a member's certificate counts only for a current member and
	// only with the key recorded for it.
	Pinned bool `json:"pinned,omitempty"`
	// SignIns: the cluster's sign-ins moved to the leader (ADR 0055), when
	// every member could or an administrator moved them. It stays so: no
	// member may announce, and no node join with, a build that cannot.
	SignIns bool `json:"sign_ins,omitempty"`
	// Dropped are the authorities that left the bundle; none of them is
	// added again, as its key may be a copy.
	Dropped map[string]bool `json:"dropped,omitempty"`
}

func newState() *State {
	return &State{Members: map[string]Member{}, Results: map[string]Result{}, Revoked: map[string]time.Time{},
		Secrets: map[string][]byte{}, Tokens: map[string]Token{}, Authorities: map[string]Authority{},
		Dropped: map[string]bool{}}
}

func (s *State) clone() *State {
	c := newState()
	for k, v := range s.Members {
		c.Members[k] = v
	}
	for k, v := range s.Results {
		c.Results[k] = v
	}
	for k, v := range s.Revoked {
		c.Revoked[k] = v
	}
	for k, v := range s.Secrets {
		c.Secrets[k] = v
	}
	for k, v := range s.Tokens {
		c.Tokens[k] = v
	}
	for k, v := range s.Authorities {
		c.Authorities[k] = v
	}
	for k, v := range s.Dropped {
		c.Dropped[k] = v
	}
	c.Pinned, c.SignIns = s.Pinned, s.SignIns
	if s.Pending != nil {
		p := *s.Pending
		c.Pending = &p
	}
	if s.Rollout != nil {
		r := *s.Rollout
		c.Rollout = &r
	}
	return c
}

// MayApply reports whether a member may apply the model at index now.
func (s *State) MayApply(node string, index int64) bool {
	r := s.Rollout
	return r == nil || r.Phase == PhaseAll || r.Canary == node || index < r.Index
}

// snapshot is what a Raft snapshot holds: the model and the state next to
// it.
type snapshot struct {
	Model   confstore.Snapshot `json:"model"`
	Cluster *State             `json:"cluster"`
}

func command(typ string, actor string, payload any) (Command, error) {
	raw, err := json.Marshal(payload)
	return Command{Type: typ, Version: Supported[typ], Actor: actor, Payload: raw}, err
}
