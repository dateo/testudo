package ddns

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
)

// CloudflareBase is Cloudflare's own API.
const CloudflareBase = "https://api.cloudflare.com/client/v4"

type cfEnvelope struct {
	Success bool `json:"success"`
	Errors  []struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"errors"`
	Result json.RawMessage `json:"result"`
}

type cfRecord struct {
	ID      string `json:"id,omitempty"`
	Type    string `json:"type"`
	Name    string `json:"name"`
	Content string `json:"content"`
	TTL     int    `json:"ttl"`
	Proxied bool   `json:"proxied"`
}

// cfAuthCodes are Cloudflare's error codes for a token that is wrong or
// may not edit the zone.
var cfAuthCodes = map[int]bool{9103: true, 9106: true, 9109: true, 10000: true, 10001: true}

// cloudflare finds the zone, then for each name and family sets the
// record to the address: PATCH when it exists and differs, POST when it
// does not, nothing when it is right. The token is a bearer token that
// may edit the zone's DNS.
func (c *Client) cloudflare(ctx context.Context, r Request) Answer {
	base := apiBase(r.Entry, CloudflareBase)
	call := func(method, path string, body any) (*cfEnvelope, Answer, bool) {
		var rd *bytes.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			rd = bytes.NewReader(b)
		}
		var req *http.Request
		var err error
		if rd != nil {
			req, err = http.NewRequestWithContext(ctx, method, base+path, rd)
		} else {
			req, err = http.NewRequestWithContext(ctx, method, base+path, nil)
		}
		if err != nil {
			return nil, Answer{Class: Stop, Text: "the API base is not valid"}, false
		}
		req.Header.Set("Authorization", "Bearer "+r.Secret)
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		code, text, err := c.do(req)
		if err != nil {
			return nil, httpError(err), false
		}
		var env cfEnvelope
		_ = json.Unmarshal([]byte(text), &env)
		if code/100 != 2 || !env.Success {
			cls := httpStatusClass(code)
			var msgs []string
			for _, e := range env.Errors {
				if cfAuthCodes[e.Code] {
					cls = Stop
				}
				msgs = append(msgs, fmt.Sprintf("%d %s", e.Code, e.Message))
			}
			if len(msgs) == 0 {
				msgs = append(msgs, strings.TrimSpace(text))
			}
			return nil, Answer{Class: cls, Text: fmt.Sprintf("HTTP %d %s", code, strings.Join(msgs, "; "))}, false
		}
		return &env, Answer{}, true
	}

	env, a, ok := call(http.MethodGet, "/zones?name="+url.QueryEscape(fqdn(r.Entry.Zone)), nil)
	if !ok {
		return a
	}
	var zones []struct {
		ID string `json:"id"`
	}
	if json.Unmarshal(env.Result, &zones) != nil || len(zones) == 0 {
		return Answer{Class: Stop, Text: "the zone " + fqdn(r.Entry.Zone) + " is not on the account (or the token may not see it)"}
	}
	zone := zones[0].ID
	changed := []string{}
	for _, h := range r.Entry.Hostnames {
		for _, rec := range records(r.Addrs) {
			name := fqdn(h)
			env, a, ok := call(http.MethodGet, "/zones/"+zone+"/dns_records?type="+rec.typ+"&name="+url.QueryEscape(name), nil)
			if !ok {
				return a
			}
			var have []cfRecord
			_ = json.Unmarshal(env.Result, &have)
			want := cfRecord{Type: rec.typ, Name: name, Content: rec.addr.String(), TTL: ttl(r.Entry, 60)}
			switch {
			case len(have) == 0:
				if _, a, ok := call(http.MethodPost, "/zones/"+zone+"/dns_records", want); !ok {
					return a
				}
				changed = append(changed, name+" "+rec.typ)
			case have[0].Content != want.Content || have[0].TTL != want.TTL:
				// Proxied stays what it was: the operator may have turned
				// Cloudflare's proxy on for the name.
				want.Proxied = have[0].Proxied
				if _, a, ok := call(http.MethodPatch, "/zones/"+zone+"/dns_records/"+url.PathEscape(have[0].ID), want); !ok {
					return a
				}
				changed = append(changed, name+" "+rec.typ)
			}
		}
	}
	if len(changed) == 0 {
		return Answer{Class: NoChange, Text: "nochg: every record already points at " + r.Addrs.String()}
	}
	return Answer{Class: Good, Text: "good: set " + strings.Join(changed, ", ") + " to " + r.Addrs.String()}
}

type record struct {
	typ  string
	addr netip.Addr
}

// records are the record types an address set makes.
func records(a Addrs) []record {
	var out []record
	if a.V4.IsValid() {
		out = append(out, record{"A", a.V4})
	}
	if a.V6.IsValid() {
		out = append(out, record{"AAAA", a.V6})
	}
	return out
}
