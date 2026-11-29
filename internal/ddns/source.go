package ddns

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"
)

// cgnat is the shared address space of carrier-grade NAT (RFC 6598).
var cgnat = netip.MustParsePrefix("100.64.0.0/10")

// IsCGNAT reports whether an address is in 100.64.0.0/10: a line behind
// carrier-grade NAT, which a public name cannot reach.
func IsCGNAT(a netip.Addr) bool { return a.Is4() && cgnat.Contains(a) }

// publishable reports whether an address can be published at all.
func publishable(a netip.Addr) bool {
	return a.IsValid() && !a.IsLoopback() && !a.IsLinkLocalUnicast() && !a.IsMulticast() && !a.IsUnspecified()
}

// FromInterface picks the addresses to publish from an interface's
// (CIDR strings as netops lists them): the first IPv4 address, and the
// first global IPv6 address that is not a unique-local one. warn says
// when the IPv4 address cannot be reached from the internet (private or
// CGNAT): a router or the carrier is in front, and lookup is the source
// to use.
func FromInterface(cidrs []string, family string) (a Addrs, warn string) {
	for _, c := range cidrs {
		p, err := netip.ParsePrefix(c)
		if err != nil {
			continue
		}
		ip := p.Addr().Unmap()
		if !publishable(ip) {
			continue
		}
		switch {
		case ip.Is4() && !a.V4.IsValid():
			a.V4 = ip
		case ip.Is6() && !a.V6.IsValid() && !ip.IsPrivate():
			a.V6 = ip
		}
	}
	a = a.Family(family)
	switch {
	case IsCGNAT(a.V4):
		warn = fmt.Sprintf("%s is a carrier-grade NAT address (100.64.0.0/10): the line is behind the carrier's NAT and a public name cannot reach it", a.V4)
	case a.V4.IsPrivate():
		warn = fmt.Sprintf("%s is a private address: a router is in front of this firewall; take the address from a lookup", a.V4)
	}
	return a, warn
}

// Family keeps the addresses the entry's family publishes.
func (a Addrs) Family(family string) Addrs {
	switch family {
	case "", "ipv4":
		a.V6 = netip.Addr{}
	case "ipv6":
		a.V4 = netip.Addr{}
	}
	return a
}

// Lookup asks a URL for the caller's address as the outside sees it, over
// IPv4 (network "tcp4") or IPv6 ("tcp6"). The answer is the address as
// plain text; the first word that parses is taken.
func Lookup(ctx context.Context, rawURL, network string, timeout time.Duration) (netip.Addr, error) {
	d := &net.Dialer{Timeout: timeout}
	tr := &http.Transport{
		DialContext: func(ctx context.Context, _, addr string) (net.Conn, error) {
			return d.DialContext(ctx, network, addr)
		},
		TLSHandshakeTimeout: timeout,
		Proxy:               nil,
	}
	defer tr.CloseIdleConnections()
	cl := &http.Client{Transport: tr, Timeout: timeout}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return netip.Addr{}, err
	}
	req.Header.Set("Accept", "text/plain")
	resp, err := cl.Do(req)
	if err != nil {
		return netip.Addr{}, httpErrorText(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return netip.Addr{}, fmt.Errorf("the lookup answered HTTP %d", resp.StatusCode)
	}
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
	for _, w := range strings.FieldsFunc(string(b), func(r rune) bool {
		return r == ' ' || r == '\n' || r == '\r' || r == '\t' || r == '"' || r == ','
	}) {
		if a, err := netip.ParseAddr(strings.Trim(w, "{}[]")); err == nil {
			return a.Unmap(), nil
		}
	}
	return netip.Addr{}, fmt.Errorf("the lookup's answer holds no address")
}

func httpErrorText(err error) error {
	return fmt.Errorf("%s", httpError(err).Text)
}
