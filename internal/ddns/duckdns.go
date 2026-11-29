package ddns

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// DuckDNSBase is DuckDNS's own API.
const DuckDNSBase = "https://www.duckdns.org"

// duckdnsDomains are the entry's names without .duckdns.org, as DuckDNS
// takes them.
func duckdnsDomains(names []string) string {
	out := make([]string, len(names))
	for i, h := range names {
		out[i] = strings.TrimSuffix(fqdn(h), ".duckdns.org")
	}
	return strings.Join(out, ",")
}

// duckdns updates by GET /update?domains=a,b&token=T&ip=4&ipv6=6. The
// answer is OK or KO; KO means a wrong token or a name not on the account,
// which retrying does not mend.
func (c *Client) duckdns(ctx context.Context, r Request) Answer {
	q := url.Values{}
	q.Set("domains", duckdnsDomains(r.Entry.Hostnames))
	q.Set("token", r.Secret)
	if r.Addrs.V4.IsValid() {
		q.Set("ip", r.Addrs.V4.String())
	}
	if r.Addrs.V6.IsValid() {
		q.Set("ipv6", r.Addrs.V6.String())
	}
	q.Set("verbose", "true")
	return c.duckdnsGet(ctx, r.Entry.Server, q)
}

// DuckDNSTXT sets (or with clear, empties) the TXT record of the names,
// which DuckDNS keeps one of per account: the DNS-01 challenge.
func (c *Client) DuckDNSTXT(ctx context.Context, server string, names []string, token, txt string, clear bool) Answer {
	q := url.Values{}
	q.Set("domains", duckdnsDomains(names))
	q.Set("token", token)
	q.Set("txt", txt)
	if clear {
		q.Set("clear", "true")
	}
	a := c.duckdnsGet(ctx, server, q)
	a.Text = Redact(a.Text, token)
	return a
}

func (c *Client) duckdnsGet(ctx context.Context, server string, q url.Values) Answer {
	base := DuckDNSBase
	if server != "" {
		base = strings.TrimSuffix(server, "/")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/update?"+q.Encode(), nil)
	if err != nil {
		return Answer{Class: Stop, Text: "the API base is not valid"}
	}
	code, body, err := c.do(req)
	if err != nil {
		return httpError(err)
	}
	if code != http.StatusOK {
		return Answer{Class: httpStatusClass(code), Text: fmt.Sprintf("HTTP %d %s", code, strings.TrimSpace(body))}
	}
	// verbose answers OK\n<ip>\n<ipv6>\nUPDATED|NOCHANGE.
	lines := strings.Fields(body)
	switch {
	case len(lines) > 0 && lines[0] == "OK":
		if strings.Contains(body, "NOCHANGE") {
			return Answer{Class: NoChange, Text: strings.Join(lines, " ")}
		}
		return Answer{Class: Good, Text: strings.Join(lines, " ")}
	case len(lines) > 0 && lines[0] == "KO":
		return Answer{Class: Stop, Text: "KO: DuckDNS refused the token or a name (it is not on the account)"}
	}
	return Answer{Class: Retry, Text: "unexpected answer: " + body}
}
