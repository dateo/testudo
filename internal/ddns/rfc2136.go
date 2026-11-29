package ddns

import (
	"context"
	"encoding/base64"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/miekg/dns"
)

// tsigAlgorithms are the TSIG algorithms an entry may name.
var tsigAlgorithms = map[string]string{
	"": dns.HmacSHA256, "hmac-sha256": dns.HmacSHA256, "hmac-sha384": dns.HmacSHA384,
	"hmac-sha512": dns.HmacSHA512, "hmac-sha1": dns.HmacSHA1,
}

// rfc2136Server is the entry's server with port 53 when it names none.
func rfc2136Server(s string) string {
	if _, _, err := net.SplitHostPort(s); err == nil {
		return s
	}
	return net.JoinHostPort(strings.Trim(s, "[]"), "53")
}

// rfc2136 sends one DNS UPDATE (RFC 2136) for the zone, signed with TSIG
// (RFC 8945): for each name and family the RRset is removed and the
// address inserted. The credential's user name is the key's name, its
// value the key's base64 secret.
func (c *Client) rfc2136(ctx context.Context, r Request) Answer {
	if r.Username == "" {
		return Answer{Class: Stop, Text: "the credential has no user name: it must be the TSIG key's name"}
	}
	if _, err := base64.StdEncoding.DecodeString(r.Secret); err != nil {
		return Answer{Class: Stop, Text: "the credential's value is not a base64 TSIG secret"}
	}
	zone := dns.Fqdn(fqdn(r.Entry.Zone))
	m := new(dns.Msg)
	m.SetUpdate(zone)
	t := uint32(ttl(r.Entry, 60))
	for _, h := range r.Entry.Hostnames {
		name := dns.Fqdn(fqdn(h))
		for _, rec := range records(r.Addrs) {
			var old, add dns.RR
			if rec.typ == "A" {
				old = &dns.A{Hdr: dns.RR_Header{Name: name, Rrtype: dns.TypeA, Class: dns.ClassINET}}
				add = &dns.A{Hdr: dns.RR_Header{Name: name, Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: t}, A: rec.addr.AsSlice()}
			} else {
				old = &dns.AAAA{Hdr: dns.RR_Header{Name: name, Rrtype: dns.TypeAAAA, Class: dns.ClassINET}}
				add = &dns.AAAA{Hdr: dns.RR_Header{Name: name, Rrtype: dns.TypeAAAA, Class: dns.ClassINET, Ttl: t}, AAAA: rec.addr.AsSlice()}
			}
			m.RemoveRRset([]dns.RR{old})
			m.Insert([]dns.RR{add})
		}
	}
	rc, a := c.dnsUpdate(ctx, r.Entry.Server, r.Entry.TSIGAlgorithm, r.Username, r.Secret, m)
	if rc < 0 {
		return a
	}
	a.Text = fmt.Sprintf("%s: %s", dns.RcodeToString[rc], r.Addrs.String())
	return a
}

// dnsUpdate signs and sends an update message and classes the answer's
// rcode; rc is -1 when no answer came.
func (c *Client) dnsUpdate(ctx context.Context, server, algo, keyName, secret string, m *dns.Msg) (int, Answer) {
	alg, ok := tsigAlgorithms[algo]
	if !ok {
		return -1, Answer{Class: Stop, Text: "unknown TSIG algorithm " + algo}
	}
	key := dns.Fqdn(strings.ToLower(keyName))
	m.SetTsig(key, alg, 300, time.Now().Unix())
	netw := c.DNSNet
	if netw == "" {
		netw = "tcp"
	}
	cl := &dns.Client{Net: netw, Timeout: 15 * time.Second, TsigSecret: map[string]string{key: secret}}
	in, _, err := cl.ExchangeContext(ctx, m, rfc2136Server(server))
	if err != nil {
		// A bad signature on the answer is the key's fault.
		if err == dns.ErrSig || err == dns.ErrSecret || err == dns.ErrKeyAlg {
			return -1, Answer{Class: Stop, Text: "TSIG: " + err.Error()}
		}
		return -1, Answer{Class: Retry, Text: err.Error()}
	}
	switch in.Rcode {
	case dns.RcodeSuccess:
		return in.Rcode, Answer{Class: Good}
	case dns.RcodeNotAuth, dns.RcodeRefused, dns.RcodeNotZone, dns.RcodeBadSig, dns.RcodeBadKey:
		// Not allowed, or the key or the zone is wrong: retrying is the
		// same request again.
		return in.Rcode, Answer{Class: Stop}
	}
	return in.Rcode, Answer{Class: Retry}
}
