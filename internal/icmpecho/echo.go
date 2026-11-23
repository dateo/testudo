// Package icmpecho sends one ICMP echo request and waits for its reply.
//
// It uses the unprivileged ICMP socket where the system allows that
// (net.ipv4.ping_group_range includes the process's group, the Debian
// default), and a raw ICMP socket otherwise, which needs CAP_NET_RAW.
// Ubuntu 24.04 ships ping_group_range "1 0": no group may use the ping
// socket there, not even root's.
package icmpecho

import (
	"context"
	"errors"
	"math/rand/v2"
	"net"
	"net/netip"
	"time"

	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"
	"golang.org/x/net/ipv6"
)

// listen opens an ICMP socket; tests replace it.
var listen = icmp.ListenPacket

// Echo sends one echo request to addr and returns the round trip time.
// It waits until ctx ends, or a second at most. An error says the probe
// could not be made or got no reply.
func Echo(ctx context.Context, addr string, data []byte) (time.Duration, error) {
	ip, err := netip.ParseAddr(addr)
	if err != nil {
		return 0, &net.ParseError{Type: "IP address", Text: addr}
	}
	ip = ip.Unmap()
	dgram, raw, wildcard := "udp4", "ip4:icmp", "0.0.0.0"
	proto, typ, reply := 1, icmp.Type(ipv4.ICMPTypeEcho), icmp.Type(ipv4.ICMPTypeEchoReply)
	if ip.Is6() {
		dgram, raw, wildcard = "udp6", "ip6:ipv6-icmp", "::"
		proto, typ, reply = 58, ipv6.ICMPTypeEchoRequest, ipv6.ICMPTypeEchoReply
	}
	conn, err := listen(dgram, wildcard)
	var dst net.Addr = &net.UDPAddr{IP: ip.AsSlice()}
	if err != nil {
		// The ping socket is not allowed here: a raw one, with the
		// capability the process has for that.
		var rerr error
		if conn, rerr = listen(raw, wildcard); rerr != nil {
			return 0, errors.Join(err, rerr)
		}
		dst = &net.IPAddr{IP: ip.AsSlice()}
	}
	defer conn.Close()
	// On a ping socket the kernel sets the id and hands back only this
	// socket's replies; a raw socket sees every reply, so id, sequence and
	// payload pick ours.
	id, seq := rand.IntN(0xffff), rand.IntN(0xffff)
	msg, err := (&icmp.Message{Type: typ, Body: &icmp.Echo{ID: id, Seq: seq, Data: data}}).Marshal(nil)
	if err != nil {
		return 0, err
	}
	deadline := time.Now().Add(time.Second)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	_ = conn.SetDeadline(deadline)
	start := time.Now()
	if _, err := conn.WriteTo(msg, dst); err != nil {
		return 0, err
	}
	_, onRaw := dst.(*net.IPAddr)
	buf := make([]byte, 1500)
	for {
		n, from, err := conn.ReadFrom(buf)
		if err != nil {
			return 0, err
		}
		m, err := icmp.ParseMessage(proto, buf[:n])
		if err != nil || m.Type != reply {
			continue
		}
		if onRaw {
			e, ok := m.Body.(*icmp.Echo)
			if !ok || e.ID != id || e.Seq != seq || string(e.Data) != string(data) || !sameIP(from, ip) {
				continue
			}
		}
		return time.Since(start), nil
	}
}

func sameIP(a net.Addr, ip netip.Addr) bool {
	var got net.IP
	switch v := a.(type) {
	case *net.IPAddr:
		got = v.IP
	case *net.UDPAddr:
		got = v.IP
	default:
		return false
	}
	p, ok := netip.AddrFromSlice(got)
	return ok && p.Unmap() == ip
}
