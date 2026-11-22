package web

import (
	"net/netip"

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
	var out []confapi.Conn
	for _, f := range nc.Conntrack() {
		src, dst := norm(f.OrigSrc), norm(f.OrigDst)
		dir := "forward"
		if local[dst] {
			dir = "in"
		} else if local[src] {
			dir = "out"
		}
		out = append(out, confapi.Conn{Proto: f.Proto, Src: src, Dst: dst, SrcPort: int(f.OrigSport), DstPort: int(f.OrigDport), Direction: dir})
	}
	return out
}
