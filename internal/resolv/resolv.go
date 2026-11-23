// Package resolv is how the node itself resolves names and keeps time
// (ADR 0015): the upstreams of a setting, a resolver that asks them (over
// TLS where one names a TLS name), the operating system's own servers
// and time sources, and a one-shot SNTP query to read a clock's offset.
package resolv

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"time"
)

// Upstream is a DNS server: address, port and, for DNS over TLS, the name
// its certificate carries. Written "9.9.9.9", "9.9.9.9@5353" or
// "9.9.9.9#dns.quad9.net" (the model's dnsupstream format).
type Upstream struct {
	Addr    netip.Addr
	Port    int
	TLSName string
}

// ParseUpstream reads the dnsupstream format.
func ParseUpstream(s string) (Upstream, error) {
	addr, name, _ := strings.Cut(strings.TrimSpace(s), "#")
	host, port, hasPort := strings.Cut(addr, "@")
	a, err := netip.ParseAddr(host)
	if err != nil {
		return Upstream{}, fmt.Errorf("%q: not an address", s)
	}
	u := Upstream{Addr: a, Port: 53, TLSName: name}
	if name != "" {
		u.Port = 853
	}
	if hasPort {
		p, err := strconv.Atoi(port)
		if err != nil || p < 1 || p > 65535 {
			return Upstream{}, fmt.Errorf("%q: bad port", s)
		}
		u.Port = p
	}
	return u, nil
}

func (u Upstream) String() string {
	s := u.Addr.String()
	if (u.TLSName == "" && u.Port != 53) || (u.TLSName != "" && u.Port != 853) {
		s += "@" + strconv.Itoa(u.Port)
	}
	if u.TLSName != "" {
		s += "#" + u.TLSName
	}
	return s
}

// New returns a resolver that asks ups in order, each with its own
// timeout; DNS over TLS where an upstream names a TLS name. Without
// upstreams it is the system's resolver.
func New(ups []Upstream) *net.Resolver {
	if len(ups) == 0 {
		return net.DefaultResolver
	}
	return &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
		var errs []error
		for _, u := range ups {
			d := net.Dialer{Timeout: 3 * time.Second}
			addr := netip.AddrPortFrom(u.Addr, uint16(u.Port)).String()
			if u.TLSName != "" {
				// A stream connection: the resolver speaks DNS over TCP on it.
				c, err := (&tls.Dialer{NetDialer: &d, Config: &tls.Config{ServerName: u.TLSName, MinVersion: tls.VersionTLS12}}).DialContext(ctx, "tcp", addr)
				if err == nil {
					return c, nil
				}
				errs = append(errs, err)
				continue
			}
			c, err := d.DialContext(ctx, network, addr)
			if err == nil {
				return c, nil
			}
			errs = append(errs, err)
		}
		return nil, errors.Join(errs...)
	}}
}

// ResolvConf reads the name servers and search domains of a resolv.conf.
func ResolvConf(path string) (servers, search []string) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fs := strings.Fields(sc.Text())
		if len(fs) < 2 || strings.HasPrefix(fs[0], "#") || strings.HasPrefix(fs[0], ";") {
			continue
		}
		switch fs[0] {
		case "nameserver":
			servers = append(servers, fs[1])
		case "search", "domain":
			for _, d := range fs[1:] {
				// systemd-resolved writes "search ." for no domain.
				if d != "." {
					search = append(search, d)
				}
			}
		}
	}
	return servers, search
}

// TimeSourceFiles are where the operating system's time service names its
// servers, in the order they are looked at.
var TimeSourceFiles = []string{"/etc/chrony/chrony.conf", "/etc/chrony.conf", "/etc/systemd/timesyncd.conf", "/etc/ntp.conf"}

// OSTimeSources reads the servers and pools the operating system's time
// service is set to, and the file that says so.
func OSTimeSources(files []string) (servers []string, from string) {
	for _, path := range files {
		var fallback []string
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			fs := strings.Fields(line)
			if strings.HasPrefix(line, "FallbackNTP=") || strings.HasPrefix(line, "#FallbackNTP=") {
				// timesyncd's own fallback; the commented line shows the
				// value built in.
				fallback = append(fallback, strings.Fields(line[strings.Index(line, "=")+1:])...)
				continue
			}
			if len(fs) == 0 || strings.HasPrefix(fs[0], "#") {
				continue
			}
			switch {
			case fs[0] == "server" || fs[0] == "pool" || fs[0] == "peer":
				if len(fs) > 1 {
					servers = append(servers, fs[1])
				}
			case strings.HasPrefix(line, "NTP="):
				servers = append(servers, strings.Fields(strings.TrimPrefix(line, "NTP="))...)
			}
		}
		f.Close()
		if len(servers) > 0 {
			return servers, path
		}
		if len(fallback) > 0 {
			return fallback, path + ", its fallback"
		}
	}
	return nil, ""
}

// LocalZone is the operating system's time zone by its IANA name: the
// link /etc/localtime points at, else /etc/timezone, else the TZ
// variable; "" when none says.
func LocalZone() string {
	if l, err := os.Readlink("/etc/localtime"); err == nil {
		if _, z, ok := strings.Cut(l, "zoneinfo/"); ok {
			return z
		}
	}
	if b, err := os.ReadFile("/etc/timezone"); err == nil {
		if z := strings.TrimSpace(string(b)); z != "" {
			return z
		}
	}
	return os.Getenv("TZ")
}

// Clock is what one SNTP exchange tells of a server.
type Clock struct {
	Server  string        `json:"server"`
	Offset  time.Duration `json:"offset_ns"`
	RTT     time.Duration `json:"rtt_ns"`
	Stratum int           `json:"stratum"`
}

// ntpEpoch is 1900-01-01 in Unix seconds' terms.
const ntpEpoch = 2208988800

// SNTP asks server (host or host:port) for its time once and returns the
// offset of this node's clock against it (positive: this node is behind).
func SNTP(ctx context.Context, server string) (Clock, error) {
	server = strings.TrimPrefix(server, "nts:")
	addr := server
	if _, _, err := net.SplitHostPort(server); err != nil {
		addr = net.JoinHostPort(server, "123")
	}
	var d net.Dialer
	c, err := d.DialContext(ctx, "udp", addr)
	if err != nil {
		return Clock{}, err
	}
	defer c.Close()
	if dl, ok := ctx.Deadline(); ok {
		_ = c.SetDeadline(dl)
	} else {
		_ = c.SetDeadline(time.Now().Add(3 * time.Second))
	}
	req := make([]byte, 48)
	req[0] = 0x23 // version 4, client
	t1 := time.Now()
	binary.BigEndian.PutUint64(req[40:], toNTP(t1))
	if _, err := c.Write(req); err != nil {
		return Clock{}, err
	}
	resp := make([]byte, 48)
	n, err := c.Read(resp)
	t4 := time.Now()
	if err != nil {
		return Clock{}, err
	}
	if n < 48 {
		return Clock{}, errors.New("a short answer")
	}
	stratum := int(resp[1])
	if stratum == 0 {
		return Clock{}, errors.New("the server is not synchronised (stratum 0)")
	}
	t2 := fromNTP(binary.BigEndian.Uint64(resp[32:]))
	t3 := fromNTP(binary.BigEndian.Uint64(resp[40:]))
	offset := (t2.Sub(t1) + t3.Sub(t4)) / 2
	rtt := t4.Sub(t1) - t3.Sub(t2)
	return Clock{Server: server, Offset: offset, RTT: rtt, Stratum: stratum}, nil
}

func toNTP(t time.Time) uint64 {
	secs := uint64(t.Unix() + ntpEpoch)
	frac := uint64(t.Nanosecond()) << 32 / 1e9
	return secs<<32 | frac
}

func fromNTP(v uint64) time.Time {
	secs := int64(v>>32) - ntpEpoch
	nanos := int64((v & 0xffffffff) * 1e9 >> 32)
	return time.Unix(secs, nanos)
}
