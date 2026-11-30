// Package ddns keeps host names at a DNS provider pointed at the address a
// site has now (docs/decisions/0035-dynamic-dns.md). It holds the provider
// clients (dyndns2, DuckDNS, Cloudflare, deSEC, RFC 2136 and the custom
// templates), where the address comes from, and the runner that decides
// when to update. Everything is pure Go: no shell-out.
//
// The provider's secret reaches this package in a Request and leaves it
// only in the request to the provider: every answer, error and state this
// package returns has it removed (Redact).
package ddns

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/noahzmr/testudo/internal/model"
)

// Class says what an answer means for the runner.
type Class string

const (
	// Good: the names point at the address now.
	Good Class = "good"
	// NoChange: they did already.
	NoChange Class = "nochg"
	// Retry: it failed and is tried again after the back-off.
	Retry Class = "error"
	// Stop: the provider said not to try again (bad credentials, an
	// unknown name, abuse); nothing is sent until the entry or its
	// credential changes.
	Stop Class = "stopped"
)

// OK reports whether the update worked.
func (c Class) OK() bool { return c == Good || c == NoChange }

// Addrs are the addresses to publish; a zero one is not published.
type Addrs struct {
	V4, V6 netip.Addr
}

// String is "v4,v6" with the absent ones empty, for state and audit.
func (a Addrs) String() string {
	s := func(x netip.Addr) string {
		if x.IsValid() {
			return x.String()
		}
		return ""
	}
	if !a.V6.IsValid() {
		return s(a.V4)
	}
	return s(a.V4) + "," + s(a.V6)
}

// Empty reports whether there is nothing to publish.
func (a Addrs) Empty() bool { return !a.V4.IsValid() && !a.V6.IsValid() }

// ParseAddrs reads what String wrote.
func ParseAddrs(s string) Addrs {
	var a Addrs
	v4, v6, _ := strings.Cut(s, ",")
	a.V4, _ = netip.ParseAddr(v4)
	a.V6, _ = netip.ParseAddr(v6)
	return a
}

// Request is one update.
type Request struct {
	Entry *model.DynamicDNS
	Addrs Addrs
	// Username and Secret are the credential's; they go into the request
	// to the provider and nowhere else.
	Username, Secret string
}

// Answer is what came of an update: its class, and the provider's answer
// in a line with the secret removed.
type Answer struct {
	Class Class  `json:"class"`
	Text  string `json:"text"`
}

// Client sends updates. HTTP is its HTTP client (a test's fake server);
// DNS sends RFC 2136 messages (nil is the network).
type Client struct {
	HTTP      *http.Client
	UserAgent string
	// DNSNet is "udp" or "tcp" for RFC 2136; empty is tcp.
	DNSNet string
}

// DefaultClient is a client with a 30 s timeout.
func DefaultClient(version string) *Client {
	ua := "Testudo"
	if version != "" {
		ua += "/" + version
	}
	return &Client{HTTP: &http.Client{Timeout: 30 * time.Second}, UserAgent: ua}
}

// Update sends one update and says what came of it. The answer never
// holds the secret.
func (c *Client) Update(ctx context.Context, r Request) Answer {
	var a Answer
	switch r.Entry.Provider {
	case "dyndns2":
		a = c.dyndns2(ctx, r)
	case "duckdns":
		a = c.duckdns(ctx, r)
	case "cloudflare":
		a = c.cloudflare(ctx, r)
	case "desec":
		a = c.desec(ctx, r)
	case "rfc2136":
		a = c.rfc2136(ctx, r)
	case "custom":
		a = c.custom(ctx, r)
	default:
		a = Answer{Class: Stop, Text: fmt.Sprintf("unknown provider %q", r.Entry.Provider)}
	}
	a.Text = Redact(a.Text, r.Username, r.Secret, BasicAuth(r.Username, r.Secret))
	return a
}

// Redact removes the secrets from a text, also where they were escaped for
// a URL, and cuts it to one short line.
func Redact(text string, secrets ...string) string {
	for _, s := range secrets {
		if len(s) < 3 {
			// A one- or two-letter user name would blank half the text;
			// it is not what keeps an account safe.
			continue
		}
		for _, form := range []string{s, url.QueryEscape(s), url.PathEscape(s)} {
			text = strings.ReplaceAll(text, form, "•••")
		}
	}
	text = strings.Join(strings.Fields(text), " ")
	if len(text) > 300 {
		cut := 300
		for cut > 0 && !utf8.RuneStart(text[cut]) {
			cut--
		}
		text = text[:cut] + "…"
	}
	return text
}

// httpError is a failed request as an answer: the URL is dropped (it may
// carry a token) and a timeout or a refused connection is retried.
func httpError(err error) Answer {
	var ue *url.Error
	if errors.As(err, &ue) {
		err = ue.Err
	}
	return Answer{Class: Retry, Text: err.Error()}
}

// do sends a request and reads at most 64 KiB of the answer.
func (c *Client) do(req *http.Request) (int, string, error) {
	if c.UserAgent != "" {
		req.Header.Set("User-Agent", c.UserAgent)
	}
	hc := c.HTTP
	if hc == nil {
		hc = http.DefaultClient
	}
	resp, err := hc.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	return resp.StatusCode, string(b), err
}

// httpStatusClass is the class of an HTTP status that is not success:
// 401 and 403 stop, everything else is retried.
func httpStatusClass(code int) Class {
	if code == http.StatusUnauthorized || code == http.StatusForbidden {
		return Stop
	}
	return Retry
}

// fqdn is a name with its trailing dot dropped, in lower case.
func fqdn(s string) string { return strings.ToLower(strings.TrimSuffix(strings.TrimSpace(s), ".")) }

// apiBase is the entry's server or the provider's own API.
func apiBase(e *model.DynamicDNS, def string) string {
	if e.Server != "" {
		return strings.TrimSuffix(e.Server, "/")
	}
	return def
}

// ttl is the entry's TTL or def.
func ttl(e *model.DynamicDNS, def int) int {
	if e.TTL > 0 {
		return e.TTL
	}
	return def
}
