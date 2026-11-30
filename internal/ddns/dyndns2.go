package ddns

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// dyndns2 is the common update protocol (No-IP, Dynu, Strato, OVH
// DynHost, FreeDNS and many more): GET <update URL>?hostname=a,b&myip=ip
// with basic authentication; the answer is one line per name.
func (c *Client) dyndns2(ctx context.Context, r Request) Answer {
	u, err := url.Parse(r.Entry.Server)
	if err != nil {
		return Answer{Class: Stop, Text: "the update URL is not valid"}
	}
	q := u.Query()
	// Each name as the entry has it: some services want the absolute name
	// with its trailing dot and refuse it without (403 "Unauthorized to
	// update this DNS entry"), others the other way round.
	names := make([]string, len(r.Entry.Hostnames))
	for i, h := range r.Entry.Hostnames {
		names[i] = strings.TrimSpace(h)
	}
	q.Set("hostname", strings.Join(names, ","))
	// Both families in one myip, comma-separated, as the providers that
	// take IPv6 by dyndns2 read it.
	var ips []string
	if r.Addrs.V4.IsValid() {
		ips = append(ips, r.Addrs.V4.String())
	}
	if r.Addrs.V6.IsValid() {
		ips = append(ips, r.Addrs.V6.String())
	}
	q.Set("myip", strings.Join(ips, ","))
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return Answer{Class: Stop, Text: "the update URL is not valid"}
	}
	req.SetBasicAuth(r.Username, r.Secret)
	code, body, err := c.do(req)
	if err != nil {
		return httpError(err)
	}
	if code != http.StatusOK {
		// Some providers answer badauth with 401, some with 200.
		if a, ok := dyndns2Answer(body); ok && a.Class == Stop {
			return a
		}
		return Answer{Class: httpStatusClass(code), Text: fmt.Sprintf("HTTP %d %s", code, strings.TrimSpace(body))}
	}
	if a, ok := dyndns2Answer(body); ok {
		return a
	}
	return Answer{Class: Retry, Text: "unexpected answer: " + body}
}

// dyndns2Stop are the answers that say not to try again: the account or
// the name is wrong, or the provider blocked the client.
var dyndns2Stop = map[string]bool{
	"badauth": true, "nohost": true, "notfqdn": true, "abuse": true, "!donator": true,
	"badagent": true, "numhost": true, "!yours": true, "badsys": true, "nofqdn": true,
}

// dyndns2Answer reads the answer lines: the worst one decides. good and
// nochg worked; 911 and dnserr are the provider's own trouble (retry).
func dyndns2Answer(body string) (Answer, bool) {
	lines := strings.FieldsFunc(body, func(r rune) bool { return r == '\n' || r == '\r' })
	if len(lines) == 0 {
		return Answer{}, false
	}
	worst := Answer{Class: NoChange}
	known := false
	for _, l := range lines {
		word, _, _ := strings.Cut(strings.TrimSpace(l), " ")
		switch {
		case word == "good":
			known = true
			if worst.Class == NoChange {
				worst.Class = Good
			}
		case word == "nochg":
			known = true
		case dyndns2Stop[word]:
			return Answer{Class: Stop, Text: strings.TrimSpace(body)}, true
		case word == "911" || word == "dnserr":
			known = true
			worst.Class = Retry
		}
	}
	if !known {
		return Answer{}, false
	}
	worst.Text = strings.TrimSpace(body)
	return worst, true
}
