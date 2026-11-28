package ddns

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// DeSECBase is deSEC's own API.
const DeSECBase = "https://desec.io/api/v1"

// desecMinTTL is the lowest TTL deSEC takes.
const desecMinTTL = 3600

type desecRRset struct {
	Subname string   `json:"subname"`
	Type    string   `json:"type"`
	TTL     int      `json:"ttl"`
	Records []string `json:"records"`
}

// desecSubname is a name relative to the zone ("" for the zone itself).
func desecSubname(name, zone string) string {
	name, zone = fqdn(name), fqdn(zone)
	if name == zone {
		return ""
	}
	return strings.TrimSuffix(name, "."+zone)
}

// desec sets every name's records in one bulk PATCH of the zone's rrsets
// (deSEC creates or replaces each one). The token goes in
// "Authorization: Token <token>".
func (c *Client) desec(ctx context.Context, r Request) Answer {
	var sets []desecRRset
	t := max(ttl(r.Entry, desecMinTTL), desecMinTTL)
	for _, h := range r.Entry.Hostnames {
		for _, rec := range records(r.Addrs) {
			sets = append(sets, desecRRset{Subname: desecSubname(h, r.Entry.Zone), Type: rec.typ, TTL: t, Records: []string{rec.addr.String()}})
		}
	}
	return c.desecPatch(ctx, r.Entry.Server, r.Entry.Zone, r.Secret, sets, r.Addrs.String())
}

func (c *Client) desecPatch(ctx context.Context, server, zone, token string, sets []desecRRset, what string) Answer {
	base := DeSECBase
	if server != "" {
		base = strings.TrimSuffix(server, "/")
	}
	b, _ := json.Marshal(sets)
	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, base+"/domains/"+url.PathEscape(fqdn(zone))+"/rrsets/", bytes.NewReader(b))
	if err != nil {
		return Answer{Class: Stop, Text: "the API base is not valid"}
	}
	req.Header.Set("Authorization", "Token "+token)
	req.Header.Set("Content-Type", "application/json")
	code, body, err := c.do(req)
	if err != nil {
		return httpError(err)
	}
	switch code {
	case http.StatusOK:
		return Answer{Class: Good, Text: "good: " + what}
	case http.StatusNotFound:
		return Answer{Class: Stop, Text: "the zone " + fqdn(zone) + " is not on the account"}
	}
	return Answer{Class: httpStatusClass(code), Text: fmt.Sprintf("HTTP %d %s", code, strings.TrimSpace(body))}
}
