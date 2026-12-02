package web

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
)

// Wall mode (ADR O6, docs/decisions/0021-overview-dashboards.md). A screen
// opens /console/wall and, without a wall cookie or a session, shows a
// pairing code. An administrator enters the code in Users &
// authentication (POST /api/v1/wall-displays/pair): that makes a
// wall_display object holding the hash of a fresh secret. The screen,
// which polls /console/wall/pair?code=… with the nonce cookie it was
// given with the code, then receives the secret as an HttpOnly cookie
// once. The secret never sits in an address or on the screen.
//
// A wall cookie is good for GET /api/v1/overviews/{area} of the
// display's overviews and nothing else (protectWall); every other route
// keeps asking for a session. A session may show the wall when it holds
// read permissions only; a session that may change things is asked to
// pair a display instead.

const (
	wallCookie     = "testudo_wall"
	wallPairCookie = "testudo_wall_pair"
	wallPrefix     = "twd_"
	wallCodeTTL    = 10 * time.Minute
	wallMaxPending = 64
	// wallCodeChars leaves out letters a room mistakes for others.
	wallCodeChars = "ACDEFGHJKLMNPQRTUVWXY34679"
)

type wallCtxKey struct{}

// wallPairing is a code a screen shows until it is paired or expires.
type wallPairing struct {
	code, nonce string
	expires     time.Time
	secret      string // set once an administrator pairs the code
}

type wallPairs struct {
	mu sync.Mutex
	m  map[string]*wallPairing // code -> pairing
}

func (p *wallPairs) sweep(now time.Time) {
	for c, x := range p.m {
		if now.After(x.expires) {
			delete(p.m, c)
		}
	}
}

// issue makes a new code for a screen.
func (p *wallPairs) issue(now time.Time) (*wallPairing, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.m == nil {
		p.m = map[string]*wallPairing{}
	}
	p.sweep(now)
	if len(p.m) >= wallMaxPending {
		return nil, false
	}
	for {
		x := &wallPairing{code: wallCode(), nonce: newSessionID(), expires: now.Add(wallCodeTTL)}
		if _, taken := p.m[x.code]; !taken {
			p.m[x.code] = x
			return x, true
		}
	}
}

// claim attaches a secret to a waiting code.
func (p *wallPairs) claim(code, secret string, now time.Time) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.sweep(now)
	x, ok := p.m[code]
	if !ok || x.secret != "" {
		return false
	}
	x.secret = secret
	return true
}

// poll answers the screen holding nonce: the secret once paired (the
// code is then gone), "" while it waits, false when the code is unknown.
func (p *wallPairs) poll(code, nonce string, now time.Time) (secret string, ok bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.sweep(now)
	x, found := p.m[code]
	if !found || nonce == "" || x.nonce != nonce {
		return "", false
	}
	if x.secret != "" {
		delete(p.m, code)
	}
	return x.secret, true
}

// wallCode is eight characters in two groups of four ("KD4M-7XQA").
func wallCode() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	out := make([]byte, 0, 9)
	for i, c := range b {
		if i == 4 {
			out = append(out, '-')
		}
		out = append(out, wallCodeChars[int(c)%len(wallCodeChars)])
	}
	return string(out)
}

// normCode reads a code as people type it: any case, with or without
// the dash or spaces.
func normCode(s string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(s) {
		if strings.ContainsRune(wallCodeChars, r) {
			b.WriteRune(r)
		}
	}
	c := b.String()
	if len(c) != 8 {
		return ""
	}
	return c[:4] + "-" + c[4:]
}

func hashWallSecret(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

// wallDisplay is the display a wall cookie belongs to, while it exists
// and is not disabled.
func (s *Server) wallDisplay(r *http.Request) *model.WallDisplay {
	c, err := r.Cookie(wallCookie)
	if err != nil || !strings.HasPrefix(c.Value, wallPrefix) {
		return nil
	}
	st := s.modelState()
	if st == nil {
		return nil
	}
	h := hashWallSecret(c.Value)
	for _, e := range st.List(model.KindWallDisplay) {
		if d := e.(*model.WallDisplay); d.Hash == h && !d.Disabled {
			return d
		}
	}
	return nil
}

// readOnly reports whether a session holds read permissions only.
func readOnly(rec *sessionRecord) bool {
	for _, p := range rec.principal.Permissions {
		if strings.HasSuffix(strings.SplitN(p, "@", 2)[0], ":write") {
			return false
		}
	}
	return true
}

// protectWall lets a session through as protect does, and a wall cookie
// for reading only.
func (s *Server) protectWall(next http.HandlerFunc) http.HandlerFunc {
	session := s.protect(next)
	return func(w http.ResponseWriter, r *http.Request) {
		if s.fullSession(r) != nil {
			session(w, r)
			return
		}
		d := s.wallDisplay(r)
		if d == nil || r.Method != http.MethodGet {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), wallCtxKey{}, d)))
	}
}

// wallScope narrows an overview request of a wall display: only its own
// overviews, only its scope. ok is false when the area is not its own.
func wallScope(r *http.Request, area string, scope *string) bool {
	d, _ := r.Context().Value(wallCtxKey{}).(*model.WallDisplay)
	if d == nil {
		return true
	}
	*scope = d.Site.ID
	return slices.Contains(d.Overviews, area)
}

// handleWall serves the wall page; the page asks /console/wall/state
// what to show.
func (s *Server) handleWall(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-cache")
	w.Header().Set("X-Robots-Tag", "noindex")
	s.wallPage.write(w, r)
}

// handleWallState says what the wall page shows: a display's overviews,
// a read-only user's, the request to pair a display (a session that may
// change things), or a pairing code.
func (s *Server) handleWallState(w http.ResponseWriter, r *http.Request) {
	if d := s.wallDisplay(r); d != nil {
		writeJSONResp(w, map[string]any{"mode": "wall", "name": d.Name, "overviews": d.Overviews,
			"rotate_seconds": wallRotate(d.Rotate), "scope": d.Site.ID})
		return
	}
	if rec := s.fullSession(r); rec != nil {
		if !readOnly(rec) {
			writeJSONResp(w, map[string]any{"mode": "pair-elsewhere", "user": rec.user})
			return
		}
		writeJSONResp(w, map[string]any{"mode": "viewer", "name": rec.user, "overviews": []string{"home"}, "rotate_seconds": 60})
		return
	}
	writeJSONResp(w, map[string]any{"mode": "pair"})
}

func wallRotate(n int) int {
	if n == 0 {
		return 60
	}
	return n
}

// handleWallPair is the screen's side of pairing. Without a code it
// issues one (and the nonce cookie that goes with it); with one it
// answers whether an administrator has paired it, and once paired sets
// the wall cookie.
func (s *Server) handleWallPair(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	code := normCode(r.URL.Query().Get("code"))
	if code == "" {
		x, ok := s.wallPairs.issue(now)
		if !ok {
			http.Error(w, "too many screens are waiting to be paired; try again in a few minutes", http.StatusTooManyRequests)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: wallPairCookie, Value: x.nonce, Path: "/console/wall", HttpOnly: true,
			Secure: s.TLS.Enabled(), SameSite: http.SameSiteStrictMode, MaxAge: int(wallCodeTTL / time.Second)})
		writeJSONResp(w, map[string]any{"state": "waiting", "code": x.code, "expires": x.expires})
		return
	}
	nonce := ""
	if c, err := r.Cookie(wallPairCookie); err == nil {
		nonce = c.Value
	}
	secret, ok := s.wallPairs.poll(code, nonce, now)
	switch {
	case !ok:
		writeJSONStatus(w, http.StatusNotFound, map[string]any{"state": "expired"})
	case secret == "":
		writeJSONResp(w, map[string]any{"state": "waiting", "code": code})
	default:
		http.SetCookie(w, &http.Cookie{Name: wallPairCookie, Value: "", Path: "/console/wall", MaxAge: -1})
		// 400 days is the longest a browser keeps a cookie; the display
		// stays signed in until it is deleted or disabled.
		http.SetCookie(w, &http.Cookie{Name: wallCookie, Value: secret, Path: "/", HttpOnly: true,
			Secure: s.TLS.Enabled(), SameSite: http.SameSiteStrictMode, MaxAge: 400 * 24 * 3600})
		writeJSONResp(w, map[string]any{"state": "paired"})
	}
}

// handleWallPairAPI is the administrator's side: the code a screen
// shows, a name, the site and the overviews. It needs system:write.
func (s *Server) handleWallPairAPI(w http.ResponseWriter, r *http.Request) {
	rec, _ := r.Context().Value(sessionCtxKey).(*sessionRecord)
	if rec == nil || !rec.principal.Can("system", "write") {
		http.Error(w, "pairing a wall display needs system:write", http.StatusForbidden)
		return
	}
	var in struct {
		Code      string   `json:"code"`
		Name      string   `json:"name"`
		Site      string   `json:"site"`
		Overviews []string `json:"overviews"`
		Rotate    int      `json:"rotate_seconds"`
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<14))
	if err != nil || json.Unmarshal(body, &in) != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	code := normCode(in.Code)
	if code == "" {
		http.Error(w, "the code has eight letters and digits, as the screen shows it", http.StatusBadRequest)
		return
	}
	apply := s.Engine.ConfigApply()
	if apply == nil {
		http.Error(w, "the configuration model is not running", http.StatusServiceUnavailable)
		return
	}
	var ovs []string
	for _, o := range in.Overviews {
		if !slices.Contains(ovs, o) {
			ovs = append(ovs, o)
		}
	}
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		http.Error(w, "could not make the secret", http.StatusInternalServerError)
		return
	}
	secret := wallPrefix + base64.RawURLEncoding.EncodeToString(raw[:])
	obj := &model.WallDisplay{Meta: model.Meta{ID: confstore.NewID(), Name: in.Name}, Site: model.Ref[model.Site]{ID: in.Site},
		Overviews: ovs, Rotate: in.Rotate, Hash: hashWallSecret(secret), PairedBy: rec.user}
	// The code is checked before the object is made, and claimed after:
	// a code that expires in between leaves a display nobody holds,
	// which its administrator deletes.
	if !s.wallPairs.waiting(code, time.Now()) {
		http.Error(w, "no screen shows this code; a code lasts ten minutes, then the screen shows a new one", http.StatusNotFound)
		return
	}
	js, _ := json.Marshal(obj)
	// A display changes nothing that runs: confirmed right away, as an
	// API token is.
	if _, err := apply.Apply(r.Context(), rec.user, "Wall display "+in.Name, []confstore.Op{{Type: confstore.OpCreate, Kind: model.KindWallDisplay, ID: obj.ID, Object: js}}); err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	if err := apply.Confirm(rec.user); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if !s.wallPairs.claim(code, secret, time.Now()) {
		http.Error(w, "the code expired while the display was made; delete "+in.Name+" and pair again", http.StatusConflict)
		return
	}
	writeJSONStatus(w, http.StatusCreated, map[string]any{"id": obj.ID, "name": obj.Name})
}

// waiting reports whether a code is shown and not paired yet.
func (p *wallPairs) waiting(code string, now time.Time) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.sweep(now)
	x, ok := p.m[code]
	return ok && x.secret == ""
}
