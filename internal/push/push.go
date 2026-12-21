// Package push sends content-free notices to the Testudo app through Apple's
// push service (APNs), with the operator's own token-based provider key (a
// .p8 file: ES256 JWT), as marathon's session-broker does (ADR 0042, M2).
//
// A push says only "Something new in Testudo". It sets mutable-content, so
// the app's notification service extension can fetch the details from the
// node itself (GET /api/v1/me/notices) with the phone's own token. Neither
// Apple nor anyone on the way learns what happened, or for whom.
package push

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	SandboxURL    = "https://api.sandbox.push.apple.com"
	ProductionURL = "https://api.push.apple.com"
	// DefaultTopic is the app's bundle ID.
	DefaultTopic = "com.dateo.testudo"

	jwtLifetime = 50 * time.Minute // Apple refuses tokens older than an hour
	expiration  = time.Hour        // APNs keeps an undelivered notice this long
	sendTimeout = 15 * time.Second
)

// Config is what the node settings say.
type Config struct {
	KeyID, TeamID, Topic string
	Key                  []byte // the .p8 file
	// SandboxURL and ProductionURL replace Apple's in tests.
	SandboxURL, ProductionURL string
}

// Device is one registered phone.
type Device struct {
	Token       string // hex
	Environment string // sandbox | production
}

// Result is the outcome of one send. Gone means APNs will never take the
// token again: the registration should go.
type Result struct {
	OK     bool
	Status int
	Reason string
	Gone   bool
}

// Sender signs provider tokens and sends notices.
type Sender struct {
	cfg    Config
	key    *ecdsa.PrivateKey
	client *http.Client

	mu    sync.Mutex
	jwt   string
	jwtAt time.Time
}

// New checks the configuration and the key.
func New(cfg Config) (*Sender, error) {
	if strings.TrimSpace(cfg.KeyID) == "" || strings.TrimSpace(cfg.TeamID) == "" || len(cfg.Key) == 0 {
		return nil, errors.New("push: set the APNs key ID, team ID and key together")
	}
	key, err := ParseKey(cfg.Key)
	if err != nil {
		return nil, err
	}
	if cfg.Topic == "" {
		cfg.Topic = DefaultTopic
	}
	if cfg.SandboxURL == "" {
		cfg.SandboxURL = SandboxURL
	}
	if cfg.ProductionURL == "" {
		cfg.ProductionURL = ProductionURL
	}
	return &Sender{cfg: cfg, key: key,
		client: &http.Client{Timeout: sendTimeout, Transport: &http.Transport{ForceAttemptHTTP2: true}}}, nil
}

// ParseKey reads Apple's .p8 file: a PEM "PRIVATE KEY" (PKCS#8) holding a
// P-256 EC key.
func ParseKey(raw []byte) (*ecdsa.PrivateKey, error) {
	block, _ := pem.Decode(raw)
	if block == nil {
		return nil, errors.New("push: the APNs key is not a PEM .p8 file")
	}
	k, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("push: the APNs key holds no PKCS#8 key: %v", err)
	}
	ec, ok := k.(*ecdsa.PrivateKey)
	if !ok || ec.Curve != elliptic.P256() {
		return nil, errors.New("push: the APNs key is not a P-256 EC key")
	}
	return ec, nil
}

// SignJWT makes a provider token: ES256 over {alg, kid} and {iss, iat}.
func SignJWT(key *ecdsa.PrivateKey, keyID, teamID string, now time.Time) (string, error) {
	enc := base64.RawURLEncoding
	h, _ := json.Marshal(map[string]string{"alg": "ES256", "kid": keyID})
	c, _ := json.Marshal(map[string]any{"iss": teamID, "iat": now.Unix()})
	signing := enc.EncodeToString(h) + "." + enc.EncodeToString(c)
	sum := sha256.Sum256([]byte(signing))
	r, s, err := ecdsa.Sign(rand.Reader, key, sum[:])
	if err != nil {
		return "", err
	}
	sig := make([]byte, 64) // JWS: R and S, 32 bytes each, big-endian
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:])
	return signing + "." + enc.EncodeToString(sig), nil
}

func (s *Sender) token() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.jwt != "" && time.Since(s.jwtAt) < jwtLifetime {
		return s.jwt, nil
	}
	now := time.Now()
	t, err := SignJWT(s.key, s.cfg.KeyID, s.cfg.TeamID, now)
	if err != nil {
		return "", err
	}
	s.jwt, s.jwtAt = t, now
	return t, nil
}

// Payload is the whole notice: no event, no user, no resource.
func Payload() map[string]any {
	return map[string]any{"aps": map[string]any{
		"alert":           map[string]string{"title": "Testudo", "body": "Something new in Testudo"},
		"sound":           "default",
		"mutable-content": 1,
		"thread-id":       "testudo",
	}}
}

// Activity is one update of a Live Activity: the state of the grant it
// shows and when its time ends. Like a notice it names nothing: the
// resource's name is the phone's own, set when the activity started.
type Activity struct {
	State  string    // active | waiting | ended
	EndsAt time.Time // zero while the grant's time has not started
	End    bool      // the activity ends (and leaves the lock screen soon)
}

// ActivityPayload is a Live Activity push. content-state is what the
// app's ActivityAttributes.ContentState decodes: state and ends_at, the
// end in seconds since 1970 (0: not started).
func ActivityPayload(a Activity, now time.Time) map[string]any {
	ends := 0.0
	if !a.EndsAt.IsZero() {
		ends = float64(a.EndsAt.Unix())
	}
	aps := map[string]any{
		"timestamp":     now.Unix(),
		"event":         "update",
		"content-state": map[string]any{"state": a.State, "ends_at": ends},
	}
	if !a.EndsAt.IsZero() && a.State == "active" {
		aps["stale-date"] = a.EndsAt.Unix()
	}
	if a.End {
		aps["event"] = "end"
		aps["dismissal-date"] = now.Add(activityLinger).Unix()
	}
	return map[string]any{"aps": aps}
}

// activityLinger is how long an ended activity stays on the lock screen.
const activityLinger = 15 * time.Minute

// SendActivity updates or ends a Live Activity on one device; d.Token is
// the activity's own push token, not the device's.
func (s *Sender) SendActivity(ctx context.Context, d Device, a Activity) Result {
	raw, _ := json.Marshal(ActivityPayload(a, time.Now()))
	return s.post(ctx, d, raw, "liveactivity", s.cfg.Topic+".push-type.liveactivity", "")
}

// Send delivers the notice to one device. collapse (up to 64 bytes, opaque)
// lets a newer notice replace an older one on the phone.
func (s *Sender) Send(ctx context.Context, d Device, collapse string) Result {
	raw, _ := json.Marshal(Payload())
	return s.post(ctx, d, raw, "alert", s.cfg.Topic, collapse)
}

func (s *Sender) post(ctx context.Context, d Device, raw []byte, pushType, topic, collapse string) Result {
	var res Result
	jwt, err := s.token()
	if err != nil {
		res.Reason = "cannot sign the provider token: " + err.Error()
		return res
	}
	base := s.cfg.ProductionURL
	if d.Environment == "sandbox" {
		base = s.cfg.SandboxURL
	}
	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimSuffix(base, "/")+"/3/device/"+d.Token, bytes.NewReader(raw))
	if err != nil {
		res.Reason = err.Error()
		return res
	}
	req.Header.Set("authorization", "bearer "+jwt)
	req.Header.Set("apns-push-type", pushType)
	req.Header.Set("apns-priority", "10")
	req.Header.Set("apns-topic", topic)
	req.Header.Set("apns-expiration", strconv.FormatInt(time.Now().Add(expiration).Unix(), 10))
	if collapse != "" {
		if len(collapse) > 64 {
			collapse = collapse[:64]
		}
		req.Header.Set("apns-collapse-id", collapse)
	}
	req.Header.Set("content-type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		res.Reason = err.Error()
		return res
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	res.Status = resp.StatusCode
	if resp.StatusCode == http.StatusOK {
		res.OK = true
		return res
	}
	var e struct {
		Reason string `json:"reason"`
	}
	_ = json.Unmarshal(body, &e)
	res.Reason = e.Reason
	if res.Reason == "" {
		res.Reason = http.StatusText(resp.StatusCode)
	}
	if res.Reason == "ExpiredProviderToken" || res.Reason == "InvalidProviderToken" {
		s.mu.Lock()
		s.jwt = "" // the next send signs a new one
		s.mu.Unlock()
	}
	res.Gone = res.Status == http.StatusGone ||
		(res.Status == http.StatusBadRequest && (res.Reason == "BadDeviceToken" || res.Reason == "DeviceTokenNotForTopic"))
	return res
}
