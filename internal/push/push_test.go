package push

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func p8(t *testing.T) (*ecdsa.PrivateKey, []byte) {
	t.Helper()
	k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	der, err := x509.MarshalPKCS8PrivateKey(k)
	if err != nil {
		t.Fatal(err)
	}
	return k, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
}

func TestJWTVerifies(t *testing.T) {
	k, _ := p8(t)
	tok, err := SignJWT(k, "KEY1234567", "TEAM123456", time.Unix(1796551200, 0))
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		t.Fatalf("token %q", tok)
	}
	h, _ := base64.RawURLEncoding.DecodeString(parts[0])
	c, _ := base64.RawURLEncoding.DecodeString(parts[1])
	if string(h) != `{"alg":"ES256","kid":"KEY1234567"}` || string(c) != `{"iat":1796551200,"iss":"TEAM123456"}` {
		t.Fatalf("header %s, claims %s", h, c)
	}
	sig, _ := base64.RawURLEncoding.DecodeString(parts[2])
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if !ecdsa.Verify(&k.PublicKey, sum[:], new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:])) {
		t.Fatal("the signature does not verify")
	}
}

func TestBadKeys(t *testing.T) {
	if _, err := New(Config{KeyID: "K", TeamID: "T"}); err == nil {
		t.Fatal("no key accepted")
	}
	if _, err := New(Config{KeyID: "K", TeamID: "T", Key: []byte("not pem")}); err == nil {
		t.Fatal("a non-PEM key accepted")
	}
	rsaish := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: []byte{1, 2, 3}})
	if _, err := New(Config{KeyID: "K", TeamID: "T", Key: rsaish}); err == nil {
		t.Fatal("garbage accepted")
	}
}

// TestSend: the request is what APNs wants, the payload says nothing but
// "something new", and a refused token is reported gone.
func TestSend(t *testing.T) {
	_, key := p8(t)
	var mu sync.Mutex
	var got []*http.Request
	var bodies []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		got, bodies = append(got, r), append(bodies, string(b))
		mu.Unlock()
		switch {
		case strings.HasSuffix(r.URL.Path, "/gone"):
			w.WriteHeader(410)
			_, _ = w.Write([]byte(`{"reason":"Unregistered"}`))
		case strings.HasSuffix(r.URL.Path, "/bad"):
			w.WriteHeader(400)
			_, _ = w.Write([]byte(`{"reason":"BadDeviceToken"}`))
		case strings.HasSuffix(r.URL.Path, "/busy"):
			w.WriteHeader(429)
			_, _ = w.Write([]byte(`{"reason":"TooManyRequests"}`))
		default:
			w.WriteHeader(200)
		}
	}))
	defer srv.Close()
	s, err := New(Config{KeyID: "KEY1234567", TeamID: "TEAM123456", Key: key, SandboxURL: srv.URL + "/sandbox", ProductionURL: srv.URL + "/prod"})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if r := s.Send(ctx, Device{Token: "abcd", Environment: "sandbox"}, "1796551140000-e9-denied"); !r.OK {
		t.Fatalf("send: %+v", r)
	}
	r0 := got[0]
	if r0.URL.Path != "/sandbox/3/device/abcd" || r0.Header.Get("apns-topic") != DefaultTopic || r0.Header.Get("apns-push-type") != "alert" ||
		!strings.HasPrefix(r0.Header.Get("authorization"), "bearer ") || r0.Header.Get("apns-collapse-id") != "1796551140000-e9-denied" {
		t.Fatalf("request: %s %v", r0.URL.Path, r0.Header)
	}
	var p map[string]map[string]any
	if err := json.Unmarshal([]byte(bodies[0]), &p); err != nil || len(p) != 1 || p["aps"]["mutable-content"] != float64(1) {
		t.Fatalf("payload: %s", bodies[0])
	}
	if !strings.Contains(bodies[0], "Something new in Testudo") || strings.Contains(bodies[0], "denied") {
		t.Fatalf("the payload says more than something new: %s", bodies[0])
	}
	if r := s.Send(ctx, Device{Token: "gone", Environment: "production"}, ""); r.OK || !r.Gone || r.Reason != "Unregistered" || got[1].URL.Path != "/prod/3/device/gone" {
		t.Fatalf("gone: %+v", r)
	}
	if r := s.Send(ctx, Device{Token: "bad"}, ""); !r.Gone {
		t.Fatalf("bad token: %+v", r)
	}
	if r := s.Send(ctx, Device{Token: "busy"}, ""); r.OK || r.Gone || r.Status != 429 {
		t.Fatalf("busy: %+v", r)
	}
	// The provider token is reused.
	if got[0].Header.Get("authorization") != got[3].Header.Get("authorization") {
		t.Fatal("a new provider token for every send")
	}
}
