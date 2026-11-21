package lanid

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/netip"
	"sync"
	"time"

	"layeh.com/radius"
	"layeh.com/radius/rfc2865"
	"layeh.com/radius/rfc2866"
	"layeh.com/radius/rfc2869"
)

// SourceRADIUS marks entries that RADIUS accounting reported.
const SourceRADIUS = "radius"

const attrFramedIPv6Address = 168 // RFC 6911

// Accounting takes RADIUS accounting from switches, access points and VPN
// concentrators: a session's start or interim update maps its framed
// address to its user, its stop removes that again.
type Accounting struct {
	Addr string // :1813 by default
	// Secret is shared with every client; Clients are the networks
	// reports are taken from (nothing else gets an answer).
	Secret  []byte
	Clients []netip.Prefix
	// GroupAttribute names the attribute with the user's groups: Class or
	// Filter-Id; empty takes none from the report.
	GroupAttribute string
	// Groups, when set, finds the user's groups (in a directory) for
	// reports that carry none; answers are kept for a while.
	Groups func(ctx context.Context, user string) ([]string, error)
	// TTL is how long a session lives without an update; a report's
	// Acct-Interim-Interval stretches it to three intervals. Zero is 12h.
	TTL time.Duration
	Map *Map

	mu    sync.Mutex
	cache map[string]cached
	conn  net.PacketConn
}

type cached struct {
	groups []string
	at     time.Time
}

const groupCacheTTL = 10 * time.Minute

// Listen opens the socket; Serve then answers on it.
func (a *Accounting) Listen() error {
	if len(a.Secret) == 0 {
		return errors.New("lanid: the accounting secret is empty")
	}
	addr := a.Addr
	if addr == "" {
		addr = ":1813"
	}
	c, err := net.ListenPacket("udp", addr)
	if err != nil {
		return fmt.Errorf("lanid: %w", err)
	}
	a.conn = c
	return nil
}

// LocalAddr is where the socket listens.
func (a *Accounting) LocalAddr() net.Addr { return a.conn.LocalAddr() }

func (a *Accounting) allowed(addr net.Addr) bool {
	ua, ok := addr.(*net.UDPAddr)
	if !ok {
		return false
	}
	ip, ok := netip.AddrFromSlice(ua.IP)
	if !ok {
		return false
	}
	for _, p := range a.Clients {
		if p.Contains(ip.Unmap()) {
			return true
		}
	}
	return false
}

// RADIUSSecret implements radius.SecretSource: only the clients get one,
// so reports from anywhere else are dropped unread.
func (a *Accounting) RADIUSSecret(_ context.Context, remote net.Addr) ([]byte, error) {
	if !a.allowed(remote) {
		return nil, fmt.Errorf("lanid: %v is not an accounting client", remote)
	}
	return a.Secret, nil
}

// Serve answers until ctx ends.
func (a *Accounting) Serve(ctx context.Context) error {
	if a.conn == nil {
		if err := a.Listen(); err != nil {
			return err
		}
	}
	srv := &radius.PacketServer{SecretSource: a, Handler: radius.HandlerFunc(a.handle)}
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = srv.Shutdown(sctx)
	}()
	err := srv.Serve(a.conn)
	if errors.Is(err, radius.ErrServerShutdown) {
		return nil
	}
	return err
}

func (a *Accounting) groups(ctx context.Context, user string, p *radius.Packet) []string {
	var out []string
	switch a.GroupAttribute {
	case "Class":
		vals, _ := rfc2865.Class_Gets(p)
		for _, v := range vals {
			out = append(out, string(v))
		}
	case "Filter-Id":
		out, _ = rfc2865.FilterID_GetStrings(p)
	}
	if len(out) > 0 || a.Groups == nil {
		return out
	}
	key := Normalize(user)
	a.mu.Lock()
	c, ok := a.cache[key]
	a.mu.Unlock()
	if ok && time.Since(c.at) < groupCacheTTL {
		return c.groups
	}
	lctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	g, err := a.Groups(lctx, key)
	if err != nil {
		log.Printf("lanid: groups of %s: %v", key, err)
		return c.groups // the last answer, if any
	}
	a.mu.Lock()
	if a.cache == nil {
		a.cache = map[string]cached{}
	}
	a.cache[key] = cached{groups: g, at: time.Now()}
	a.mu.Unlock()
	return g
}

func (a *Accounting) handle(w radius.ResponseWriter, r *radius.Request) {
	if r.Code != radius.CodeAccountingRequest {
		return
	}
	nas := rfc2865.NASIdentifier_GetString(r.Packet)
	if ip := rfc2865.NASIPAddress_Get(r.Packet); ip != nil && nas == "" {
		nas = ip.String()
	}
	if nas == "" {
		if ua, ok := r.RemoteAddr.(*net.UDPAddr); ok {
			nas = ua.IP.String()
		}
	}
	user := rfc2865.UserName_GetString(r.Packet)
	var addrs []string
	if ip := rfc2865.FramedIPAddress_Get(r.Packet); ip != nil && !ip.IsUnspecified() {
		addrs = append(addrs, ip.String())
	}
	for _, raw := range r.Packet.Attributes {
		if raw.Type == attrFramedIPv6Address && len(raw.Attribute) == 16 {
			addrs = append(addrs, net.IP(raw.Attribute).String())
		}
	}
	switch rfc2866.AcctStatusType_Get(r.Packet) {
	case rfc2866.AcctStatusType_Value_Start, rfc2866.AcctStatusType_Value_InterimUpdate:
		if user == "" {
			break
		}
		ttl := a.TTL
		if ttl == 0 {
			ttl = 12 * time.Hour
		}
		if iv := time.Duration(rfc2869.AcctInterimInterval_Get(r.Packet)) * time.Second; iv > 0 && 3*iv < ttl {
			ttl = 3 * iv
		}
		var groups []string
		if len(addrs) > 0 {
			groups = a.groups(r.Context(), user, r.Packet)
		}
		now := time.Now()
		for _, ad := range addrs {
			a.Map.Put(Entry{Address: ad, User: user, Groups: groups, Source: SourceRADIUS, NAS: nas,
				Session: rfc2866.AcctSessionID_GetString(r.Packet), Updated: now, Expires: now.Add(ttl)})
		}
	case rfc2866.AcctStatusType_Value_Stop:
		for _, ad := range addrs {
			a.Map.Remove(ad, user)
		}
	case rfc2866.AcctStatusType_Value_AccountingOn, rfc2866.AcctStatusType_Value_AccountingOff:
		// The reporter restarted: its sessions are gone.
		a.Map.RemoveNAS(SourceRADIUS, nas)
	}
	_ = w.Write(r.Response(radius.CodeAccountingResponse))
}
