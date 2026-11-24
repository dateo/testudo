package web

import (
	"context"
	"net/netip"
	"strings"
	"time"

	"github.com/noahzmr/testudo/internal/confapi"
)

// connections are the connections the node tracks now, each with its
// direction (to the node, from it, or through it), for the impact of a
// change: which of them the change would stop.
func (s *Server) connections() []confapi.Conn {
	nc := s.Engine.Neigh()
	if nc == nil {
		return nil
	}
	norm, local := s.localAddrs()
	var out []confapi.Conn
	for _, f := range nc.Conntrack() {
		src, dst := norm(f.OrigSrc), norm(f.OrigDst)
		out = append(out, confapi.Conn{Proto: f.Proto, Src: src, Dst: dst, SrcPort: int(f.OrigSport), DstPort: int(f.OrigDport), Direction: direction(local, src, dst)})
	}
	return out
}

// recentConnections are the flows of the last 24 hours as connections,
// for a rule's impact line (ADR P6): the side with the lower port is taken
// for the server, the other for the client. Nil without a flow store.
func (s *Server) recentConnections(limit int) []confapi.Conn {
	st := s.Engine.Store()
	if st == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	rows, err := st.FlowsSince(ctx, time.Now().Add(-24*time.Hour), limit)
	if err != nil {
		return nil
	}
	norm, local := s.localAddrs()
	out := make([]confapi.Conn, 0, len(rows))
	for _, f := range rows {
		cli, srv, cport, sport := f.AIP, f.BIP, f.APort, f.BPort
		if f.APort != 0 && (f.BPort == 0 || f.APort < f.BPort) {
			cli, srv, cport, sport = f.BIP, f.AIP, f.BPort, f.APort
		}
		src, dst := norm(cli), norm(srv)
		out = append(out, confapi.Conn{Proto: strings.ToLower(f.Proto), Src: src, Dst: dst, SrcPort: int(cport), DstPort: int(sport), Direction: direction(local, src, dst)})
	}
	return out
}

func direction(local map[string]bool, src, dst string) string {
	switch {
	case local[dst]:
		return "in"
	case local[src]:
		return "out"
	}
	return "forward"
}

// localAddrs normalises an address and lists the node's own.
func (s *Server) localAddrs() (func(string) string, map[string]bool) {
	norm := func(a string) string {
		if p, err := netip.ParsePrefix(a); err == nil {
			return p.Addr().Unmap().String()
		}
		if x, err := netip.ParseAddr(a); err == nil {
			return x.Unmap().String()
		}
		return a
	}
	local := map[string]bool{}
	if nw := s.Engine.Netops(); nw != nil {
		if ifs, err := nw.ListIfaces(); err == nil {
			for _, i := range ifs {
				for _, a := range i.Addrs {
					local[norm(a)] = true
				}
			}
		}
	}
	return norm, local
}
