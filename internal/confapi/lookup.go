package confapi

import (
	"net/http"
	"net/netip"
	"strconv"

	"github.com/noahzmr/testudo/internal/policylookup"
	"github.com/noahzmr/testudo/internal/services"
)

// policyLookup answers which filter rule a new connection meets, from the
// model: ?src=&dst=&port=&proto=&direction=&src_zone=&dst_zone=&site=&node=
func (s *Server) policyLookup(w http.ResponseWriter, r *http.Request) {
	if !who(r).Can("firewall", "read") {
		fail(w, http.StatusForbidden, "forbidden", "needs firewall:read")
		return
	}
	v := r.URL.Query()
	src, err1 := netip.ParseAddr(v.Get("src"))
	dst, err2 := netip.ParseAddr(v.Get("dst"))
	if err1 != nil || err2 != nil {
		fail(w, http.StatusBadRequest, "invalid", "src and dst are addresses")
		return
	}
	port := 0
	if p := v.Get("port"); p != "" {
		n, err := strconv.Atoi(p)
		if err != nil || n < 1 || n > 65535 {
			fail(w, http.StatusBadRequest, "invalid", "port is 1 to 65535")
			return
		}
		port = n
	}
	// Without a site and node: this node's own, so what is scoped to it
	// (a site's WireGuard tunnel, a node's interfaces) counts.
	site, node := v.Get("site"), v.Get("node")
	if site == "" && node == "" {
		site, node = s.here()
	}
	res, err := policylookup.Lookup(s.Store.Current(), policylookup.Query{Locate: s.Locate, Identify: s.identify(), As: v.Get("as"), Src: src, Dst: dst, Port: port, Proto: v.Get("proto"),
		Direction: v.Get("direction"), SrcZone: v.Get("src_zone"), DstZone: v.Get("dst_zone"), SiteID: site, NodeID: node,
		ProtectedTCPPorts: s.protected(), ClusterTCPPorts: s.cluster()})
	if err != nil {
		fail(w, http.StatusBadRequest, "invalid", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// zoneMatrix answers, for every pair of zones and from every zone to the
// firewall, how much new traffic passes and which rules decide it: the
// policy lookup's own answer, asked about any connection between them.
func (s *Server) zoneMatrix(w http.ResponseWriter, r *http.Request) {
	if !who(r).Can("firewall", "read") {
		fail(w, http.StatusForbidden, "forbidden", "needs firewall:read")
		return
	}
	v := r.URL.Query()
	cells, err := policylookup.Matrix(s.Store.Current(), v.Get("site"), v.Get("node"), s.protected(), s.cluster())
	if err != nil {
		fail(w, http.StatusBadRequest, "invalid", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"cells": cells})
}

// serviceCatalog lists the built-in service names: the catalogue rules
// may name; with ?registry=1 also the IANA registry that names the rest,
// and where it comes from (Testudo-Source).
func (s *Server) serviceCatalog(w http.ResponseWriter, r *http.Request) {
	out := services.Catalog()
	if r.URL.Query().Get("registry") == "1" {
		reg, about := services.Registry()
		out = append(out, reg...)
		w.Header().Set("Testudo-Source", about)
	}
	writeJSON(w, http.StatusOK, out)
}

// protected are the ports the firewall keeps open to itself.
func (s *Server) protected() []int {
	if s.ProtectedTCPPorts == nil {
		return nil
	}
	return s.ProtectedTCPPorts()
}

// here is this node's site and node in the model, from the runtime facts.
func (s *Server) here() (site, node string) {
	if s.Runtime == nil {
		return "", ""
	}
	rt := s.Runtime()
	site, _ = rt["site_id"].(string)
	node, _ = rt["node_id"].(string)
	return site, node
}

// cluster are the cluster's own ports among protected.
func (s *Server) cluster() []int {
	if s.ClusterTCPPorts == nil {
		return nil
	}
	return s.ClusterTCPPorts()
}
