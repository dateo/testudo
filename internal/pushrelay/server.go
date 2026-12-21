package pushrelay

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/dateo/testudo/internal/push"
)

// Sender is what the relay needs of push.Sender.
type Sender interface {
	Send(ctx context.Context, d push.Device, collapse string) push.Result
	SendActivity(ctx context.Context, d push.Device, a push.Activity) push.Result
}

// Limits are the relay's rate limits; zero values take the defaults.
type Limits struct {
	RegistrationsPerHour int // new nodes per source address
	PerNodeMinute        int // handles and pushes per node
	PerHandleMinute      int // pushes per handle
	// TrustProxy takes the caller's address from the last entry of
	// X-Forwarded-For, for a relay behind a proxy that sets it.
	TrustProxy bool
}

func (l Limits) withDefaults() Limits {
	if l.RegistrationsPerHour == 0 {
		l.RegistrationsPerHour = 10
	}
	if l.PerNodeMinute == 0 {
		l.PerNodeMinute = 600
	}
	if l.PerHandleMinute == 0 {
		l.PerHandleMinute = 30
	}
	return l
}

// Server is the relay.
type Server struct {
	sealer *Sealer
	nodes  *nodes
	apns   Sender

	regs, perNode, perHandle *limiter
	trustProxy               bool
	now                      func() time.Time
}

// New opens the relay's state in dir: its handle key (made on the first
// start) and the nodes it knows.
func New(dir string, apns Sender, limits Limits) (*Server, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	key, err := handleKey(filepath.Join(dir, "handle.key"))
	if err != nil {
		return nil, err
	}
	sealer, err := NewSealer(key)
	if err != nil {
		return nil, err
	}
	ns, err := loadNodes(filepath.Join(dir, "nodes.json"))
	if err != nil {
		return nil, err
	}
	l := limits.withDefaults()
	return &Server{sealer: sealer, nodes: ns, apns: apns,
		regs:       newLimiter(l.RegistrationsPerHour, time.Hour),
		perNode:    newLimiter(l.PerNodeMinute, time.Minute),
		perHandle:  newLimiter(l.PerHandleMinute, time.Minute),
		trustProxy: l.TrustProxy,
		now:        time.Now}, nil
}

// handleKey reads the key, or makes it.
func handleKey(path string) ([]byte, error) {
	raw, err := os.ReadFile(path)
	if err == nil {
		key, err := hex.DecodeString(string(raw))
		if err != nil || len(key) != 32 {
			return nil, errors.New("pushrelay: " + path + " is not a 32-byte hex key")
		}
		return key, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	return key, os.WriteFile(path, []byte(hex.EncodeToString(key)), 0o600)
}

// Handler serves the relay's API.
func (s *Server) Handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("POST /v1/nodes", s.register)
	m.HandleFunc("POST /v1/handles", s.handle)
	m.HandleFunc("POST /v1/push", s.push)
	m.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	return m
}

func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func problem(w http.ResponseWriter, status int, msg string) {
	reply(w, status, map[string]string{"error": msg})
}

func (s *Server) source(r *http.Request) string {
	if s.trustProxy {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			return strings.TrimSpace(parts[len(parts)-1])
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(v); err != nil {
		problem(w, http.StatusBadRequest, "not JSON")
		return false
	}
	return true
}

// register makes a new node.
func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	if !s.regs.allow(s.source(r), s.now()) {
		problem(w, http.StatusTooManyRequests, "too many new nodes from this address")
		return
	}
	id, secret, err := s.nodes.add()
	if err != nil {
		log.Printf("push-relay: keeping a new node: %v", err)
		problem(w, http.StatusInternalServerError, "cannot keep the node")
		return
	}
	log.Printf("push-relay: node %s registered", id)
	reply(w, http.StatusCreated, map[string]string{"node_id": id, "secret": secret})
}

// node is the calling node, after its rate limit; false when it answered.
func (s *Server) node(w http.ResponseWriter, r *http.Request) (string, bool) {
	id, ok := s.nodes.check(r.Header.Get("Authorization"))
	if !ok {
		problem(w, http.StatusUnauthorized, "not a registered node")
		return "", false
	}
	if !s.perNode.allow(id, s.now()) {
		problem(w, http.StatusTooManyRequests, "too many requests from this node")
		return "", false
	}
	return id, true
}

func validToken(t string) bool {
	if len(t) < 16 || len(t) > 200 || len(t)%2 != 0 {
		return false
	}
	_, err := hex.DecodeString(t)
	return err == nil
}

// handle seals a phone's APNs token into a handle.
func (s *Server) handle(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.node(w, r); !ok {
		return
	}
	var in struct {
		Token       string `json:"apns_token"`
		Environment string `json:"environment"`
		Kind        string `json:"kind"`
	}
	if !decode(w, r, &in) {
		return
	}
	if !validToken(in.Token) || (in.Environment != "sandbox" && in.Environment != "production") ||
		(in.Kind != KindNotice && in.Kind != KindActivity) {
		problem(w, http.StatusBadRequest, "give a hex apns_token, environment sandbox or production, and kind notice or activity")
		return
	}
	reply(w, http.StatusOK, map[string]string{"handle": s.sealer.Seal(Target{Token: in.Token, Environment: in.Environment, Kind: in.Kind})})
}

// push sends one notice, or one Live Activity update.
func (s *Server) push(w http.ResponseWriter, r *http.Request) {
	id, ok := s.node(w, r)
	if !ok {
		return
	}
	var in struct {
		Handle   string `json:"handle"`
		Collapse string `json:"collapse,omitempty"`
		Activity *struct {
			State  string  `json:"state"`
			EndsAt float64 `json:"ends_at"`
			End    bool    `json:"end"`
		} `json:"activity,omitempty"`
	}
	if !decode(w, r, &in) {
		return
	}
	t, err := s.sealer.Open(in.Handle)
	if err != nil {
		problem(w, http.StatusBadRequest, "not a handle of this relay")
		return
	}
	if !s.perHandle.allow(in.Handle, s.now()) {
		problem(w, http.StatusTooManyRequests, "too many pushes to this phone")
		return
	}
	d := push.Device{Token: t.Token, Environment: t.Environment}
	var res push.Result
	switch {
	case in.Activity != nil && t.Kind == KindActivity:
		switch in.Activity.State {
		case "active", "waiting", "ended":
		default:
			problem(w, http.StatusBadRequest, "state is active, waiting or ended")
			return
		}
		a := push.Activity{State: in.Activity.State, End: in.Activity.End}
		if in.Activity.EndsAt > 0 {
			a.EndsAt = time.Unix(int64(in.Activity.EndsAt), 0)
		}
		res = s.apns.SendActivity(r.Context(), d, a)
	case in.Activity == nil && t.Kind == KindNotice:
		res = s.apns.Send(r.Context(), d, in.Collapse)
	default:
		problem(w, http.StatusBadRequest, "an activity update goes to an activity's handle, a notice to a device's")
		return
	}
	// The log names the node and the outcome, never the handle or token.
	switch {
	case res.OK:
		w.WriteHeader(http.StatusNoContent)
	case res.Gone:
		log.Printf("push-relay: node %s: a token is gone (%s)", id, res.Reason)
		problem(w, http.StatusGone, "the phone no longer takes pushes: drop this handle")
	default:
		log.Printf("push-relay: node %s: APNs %d %s", id, res.Status, res.Reason)
		problem(w, http.StatusBadGateway, "APNs: "+res.Reason)
	}
}
