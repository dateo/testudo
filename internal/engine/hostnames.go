package engine

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"net"
	"net/netip"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/dns/dnsmessage"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/resolv"
)

// The DNS names of hosts (ADR 0009) are resolved here and their addresses
// put into the hosts' sets without a reload. Each name is asked again when
// its answer's TTL runs out, between 30 seconds and an hour.
const (
	hostNameMinTTL = 30 * time.Second
	hostNameMaxTTL = time.Hour
)

// HostNameStatus is what the names of one host resolve to now.
type HostNameStatus struct {
	Addresses []string  `json:"addresses"`
	Resolved  time.Time `json:"resolved,omitempty"`
	Next      time.Time `json:"next,omitempty"`
	Error     string    `json:"error,omitempty"`
}

type hostNames struct {
	mu     sync.Mutex
	status map[string]HostNameStatus // by host ID
	next   map[string]time.Time      // by name
	answer map[string][]string       // by name
}

// hostNamesLoop resolves the names of the node's hosts and loads their
// addresses when they change.
func (e *Engine) hostNamesLoop(ctx context.Context) {
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	for {
		if e.resolveHostNames(ctx) {
			e.refreshRuntime(e.conf.store.Current(), "host names")
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// resolveHostNames asks the names that are due; it reports whether a
// host's addresses changed.
func (e *Engine) resolveHostNames(ctx context.Context) bool {
	h := &e.conf.hostNames
	st := e.conf.store.Current()
	site, node := e.locate(st)
	h.mu.Lock()
	if h.status == nil {
		h.status, h.next, h.answer = map[string]HostNameStatus{}, map[string]time.Time{}, map[string][]string{}
	}
	h.mu.Unlock()
	server, r := e.hostNameServer(st, site, node), e.Resolver()
	changed := false
	seen := map[string]bool{}
	for _, o := range st.List(model.KindHost) {
		host := o.(*model.Host)
		if len(host.FQDNs) == 0 || !model.AppliesTo(host, site, node) {
			continue
		}
		seen[host.ID] = true
		var addrs []string
		var errs []string
		next := time.Time{}
		for _, name := range host.FQDNs {
			h.mu.Lock()
			due, known := h.next[name]
			h.mu.Unlock()
			if !known || time.Now().After(due) {
				a, ttl, err := lookupWithTTL(ctx, server, name, r)
				h.mu.Lock()
				if err != nil {
					errs = append(errs, name+": "+err.Error())
					h.next[name] = time.Now().Add(hostNameMinTTL)
				} else {
					h.answer[name], h.next[name] = a, time.Now().Add(ttl)
				}
				h.mu.Unlock()
			}
			h.mu.Lock()
			addrs = append(addrs, h.answer[name]...)
			if n := h.next[name]; next.IsZero() || n.Before(next) {
				next = n
			}
			h.mu.Unlock()
		}
		sort.Strings(addrs)
		addrs = slices.Compact(addrs)
		h.mu.Lock()
		old := h.status[host.ID]
		st := HostNameStatus{Addresses: addrs, Resolved: old.Resolved, Next: next, Error: strings.Join(errs, "; ")}
		if len(errs) < len(host.FQDNs) {
			st.Resolved = time.Now()
		}
		if !slices.Equal(old.Addresses, addrs) {
			changed = true
		}
		h.status[host.ID] = st
		h.mu.Unlock()
	}
	h.mu.Lock()
	for id := range h.status {
		if !seen[id] {
			delete(h.status, id)
			changed = true
		}
	}
	h.mu.Unlock()
	return changed
}

// hostNameElements adds the resolved addresses of hosts to the run-time
// elements, by host ID.
func (e *Engine) hostNameElements(out map[string][]string) {
	h := &e.conf.hostNames
	h.mu.Lock()
	defer h.mu.Unlock()
	for id, s := range h.status {
		out[id] = append(out[id], s.Addresses...)
	}
}

// HostNames reports what the names of the node's hosts resolve to.
func (e *Engine) HostNames() map[string]HostNameStatus {
	h := &e.conf.hostNames
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make(map[string]HostNameStatus, len(h.status))
	for id, s := range h.status {
		out[id] = s
	}
	return out
}

// hostNameServer is the resolver names are asked of: the node's own when
// it runs one, else the first of the system's.
func (e *Engine) hostNameServer(st *confstore.State, site, node string) string {
	// Custom servers of the node settings: the first one asked in the
	// clear (DNS over TLS goes through the node's resolver, without TTLs).
	if ups := e.customUpstreams(); len(ups) > 0 {
		for _, u := range ups {
			if u.TLSName == "" {
				return netip.AddrPortFrom(u.Addr, uint16(u.Port)).String()
			}
		}
		return ""
	}
	for _, o := range st.List(model.KindDNSResolver) {
		if r := o.(*model.DNSResolver); r.Enabled && model.AppliesTo(r, site, node) {
			return "127.0.0.1:53"
		}
	}
	servers, _ := resolv.ResolvConf(resolvConf)
	for _, s := range servers {
		if a, err := netip.ParseAddr(s); err == nil {
			return netip.AddrPortFrom(a, 53).String()
		}
	}
	return ""
}

// lookupWithTTL asks a server for the A and AAAA records of a name and
// returns the addresses and the shortest TTL, clamped. Without a server it
// asks r (the node's resolver), which gives no TTL (the shortest is used).
func lookupWithTTL(ctx context.Context, server, name string, r *net.Resolver) ([]string, time.Duration, error) {
	if server == "" {
		if r == nil {
			r = net.DefaultResolver
		}
		ips, err := r.LookupIP(ctx, "ip", name)
		if err != nil {
			return nil, hostNameMinTTL, err
		}
		var out []string
		for _, ip := range ips {
			out = append(out, ip.String())
		}
		return out, hostNameMinTTL, nil
	}
	var out []string
	ttl := hostNameMaxTTL
	for _, t := range []dnsmessage.Type{dnsmessage.TypeA, dnsmessage.TypeAAAA} {
		addrs, d, err := queryDNS(ctx, server, name, t)
		if err != nil {
			return nil, hostNameMinTTL, err
		}
		out = append(out, addrs...)
		if len(addrs) > 0 && d < ttl {
			ttl = d
		}
	}
	if len(out) == 0 {
		return nil, hostNameMinTTL, errors.New("no address")
	}
	return out, max(ttl, hostNameMinTTL), nil
}

func queryDNS(ctx context.Context, server, name string, t dnsmessage.Type) ([]string, time.Duration, error) {
	n, err := dnsmessage.NewName(strings.TrimSuffix(name, ".") + ".")
	if err != nil {
		return nil, 0, err
	}
	var idb [2]byte
	_, _ = rand.Read(idb[:])
	id := binary.BigEndian.Uint16(idb[:])
	msg := dnsmessage.Message{Header: dnsmessage.Header{ID: id, RecursionDesired: true},
		Questions: []dnsmessage.Question{{Name: n, Type: t, Class: dnsmessage.ClassINET}}}
	q, err := msg.Pack()
	if err != nil {
		return nil, 0, err
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	var d net.Dialer
	conn, err := d.DialContext(ctx, "udp", server)
	if err != nil {
		return nil, 0, err
	}
	defer conn.Close()
	if dl, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(dl)
	}
	if _, err := conn.Write(q); err != nil {
		return nil, 0, err
	}
	buf := make([]byte, 4096)
	k, err := conn.Read(buf)
	if err != nil {
		return nil, 0, err
	}
	var resp dnsmessage.Message
	if err := resp.Unpack(buf[:k]); err != nil {
		return nil, 0, err
	}
	if resp.ID != id {
		return nil, 0, errors.New("answer to another question")
	}
	if resp.RCode != dnsmessage.RCodeSuccess {
		return nil, 0, errors.New(strings.ToLower(resp.RCode.String()))
	}
	var out []string
	ttl := hostNameMaxTTL
	for _, a := range resp.Answers {
		switch b := a.Body.(type) {
		case *dnsmessage.AResource:
			out = append(out, netip.AddrFrom4(b.A).String())
		case *dnsmessage.AAAAResource:
			out = append(out, netip.AddrFrom16(b.AAAA).String())
		default:
			continue
		}
		if d := time.Duration(a.Header.TTL) * time.Second; d < ttl {
			ttl = d
		}
	}
	return out, ttl, nil
}
