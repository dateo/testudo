/*
 * Copyright (c) 2026 Noah Zeumer
 *
 * Project: Testudo
 * Created: 2026-12-06
 * Updated: 2026-12-06
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 *
 * Branding terms apply - see TRADEMARKS.md at the repository root.
 *
 * SPDX-License-Identifier: Apache-2.0
 */

package web

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"strings"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/wgrender"
)

// The Testudo app's own WireGuard peer (ADR 0042, M3). The phone makes its
// key pair and keeps the private key; the node only ever sees the public
// key. The peer belongs to the phone's user and to the phone: unpairing
// the phone removes it, disabling the phone stops it.

// mobileVPNKeepalive keeps a phone's NAT mapping open.
const mobileVPNKeepalive = 25

var errMobileVPNOff = errors.New("VPN for phones is off on this node")

// mobileVPNAvailable: the node lets phones register their own peer.
func (s *Server) mobileVPNAvailable() bool {
	return s.Engine != nil && s.Engine.ConfigApply() != nil && s.Engine.Settings().Snapshot().MobileVPNEnabled
}

// mobileVPNTunnel is the tunnel phones get their peer on: the node
// setting "Tunnel for phones", or else the only road-warrior tunnel.
func (s *Server) mobileVPNTunnel(st *confstore.State) (*model.WGTunnel, error) {
	if !s.mobileVPNAvailable() {
		return nil, errMobileVPNOff
	}
	if ns := s.Engine.NodeSettings(); ns != nil && ns.MobileVPNTunnel.ID != "" {
		e, ok := st.Get(model.KindWGTunnel, ns.MobileVPNTunnel.ID)
		if !ok {
			return nil, fmt.Errorf("the tunnel for phones in the node settings does not exist")
		}
		t := e.(*model.WGTunnel)
		if !t.Enabled || t.Mode != "road_warrior" {
			return nil, fmt.Errorf("the tunnel for phones, %q, must be an enabled road-warrior tunnel", t.Name)
		}
		return t, nil
	}
	// The road-warrior tunnels of this node; all of them while the node
	// is not one of the model's nodes yet.
	site, node := s.Engine.Here(st)
	var found []*model.WGTunnel
	for _, e := range st.List(model.KindWGTunnel) {
		if t := e.(*model.WGTunnel); t.Enabled && t.Mode == "road_warrior" && (site == "" && node == "" || model.AppliesTo(t, site, node)) {
			found = append(found, t)
		}
	}
	switch len(found) {
	case 0:
		return nil, fmt.Errorf("no road-warrior tunnel for phones; set up one, or pick one as the tunnel for phones in the node settings")
	case 1:
		return found[0], nil
	}
	return nil, fmt.Errorf("more than one road-warrior tunnel; pick the tunnel for phones in the node settings")
}

// devicePeer is the phone's own peer, if it has one.
func devicePeer(st *confstore.State, device string) *model.WGPeer {
	for _, e := range st.List(model.KindWGPeer) {
		if p := e.(*model.WGPeer); p.Device.ID == device {
			return p
		}
	}
	return nil
}

// devicePeerOps delete the phone's own peers, to go in the same change as
// the phone (a referenced object cannot go alone).
func devicePeerOps(st *confstore.State, device string) []confstore.Op {
	var ops []confstore.Op
	for _, e := range st.List(model.KindWGPeer) {
		if p := e.(*model.WGPeer); p.Device.ID == device {
			ops = append(ops, confstore.Op{Type: confstore.OpDelete, Kind: model.KindWGPeer, ID: p.ID, IfMatch: p.Version})
		}
	}
	return ops
}

// freeAddresses are a free host address per network of the tunnel: what
// neither the tunnel nor any of its peers holds.
func freeAddresses(st *confstore.State, t *model.WGTunnel) ([]string, error) {
	used := map[string]bool{}
	for _, a := range t.Addresses {
		if ip, _, err := net.ParseCIDR(a); err == nil {
			used[ip.String()] = true
		}
	}
	for _, e := range st.List(model.KindWGPeer) {
		p := e.(*model.WGPeer)
		if p.Tunnel.ID != t.ID {
			continue
		}
		for _, a := range p.AllowedIPs {
			if ip, n, err := net.ParseCIDR(a); err == nil {
				if ones, bits := n.Mask.Size(); ones == bits {
					used[ip.String()] = true
				} else {
					used[n.String()] = true // a routed network: leave alone
				}
			}
		}
	}
	var out []string
	for _, a := range t.Addresses {
		_, n, err := net.ParseCIDR(a)
		if err != nil {
			continue
		}
		ip, err := freeHost(n, used)
		if err != nil {
			return nil, fmt.Errorf("tunnel %q: %w", t.Name, err)
		}
		bits := 32
		if ip.To4() == nil {
			bits = 128
		}
		out = append(out, fmt.Sprintf("%s/%d", ip, bits))
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("tunnel %q has no address to take a phone's address from", t.Name)
	}
	return out, nil
}

// freeHost is the first host of n not in used (and not inside a routed
// network of used), skipping the network and, in IPv4, the broadcast
// address. It looks at the first 65536 hosts at most.
func freeHost(n *net.IPNet, used map[string]bool) (net.IP, error) {
	ones, bits := n.Mask.Size()
	size := new(big.Int).Lsh(big.NewInt(1), uint(bits-ones))
	base := new(big.Int).SetBytes(n.IP.To16())
	if bits == 32 {
		base = new(big.Int).SetBytes(n.IP.To4())
	}
	var routed []*net.IPNet
	for k := range used {
		if _, rn, err := net.ParseCIDR(k); err == nil {
			routed = append(routed, rn)
		}
	}
	limit := int64(65536)
	if size.IsInt64() && size.Int64()-1 < limit {
		limit = size.Int64() - 1
		if bits == 32 {
			limit-- // the broadcast address
		}
	}
	for i := int64(1); i <= limit; i++ {
		b := new(big.Int).Add(base, big.NewInt(i)).Bytes()
		ip := make(net.IP, bits/8)
		copy(ip[len(ip)-len(b):], b)
		if used[ip.String()] {
			continue
		}
		inside := false
		for _, rn := range routed {
			inside = inside || rn.Contains(ip)
		}
		if !inside {
			return ip, nil
		}
	}
	return nil, fmt.Errorf("no free address left in %s", n)
}

// mobileVPNView is what the app needs for its tunnel: the client side of
// its peer, never a private key.
type mobileVPNView struct {
	PeerID    string `json:"peer_id"`
	Enabled   bool   `json:"enabled"`
	PublicKey string `json:"public_key"`
	wgrender.Client
}

func (s *Server) writeMobileVPN(w http.ResponseWriter, status int, st *confstore.State, p *model.WGPeer) {
	c, err := wgrender.ClientFor(st, p.ID)
	if err != nil {
		writeProblem(w, http.StatusConflict, err.Error())
		return
	}
	writeJSONStatus(w, status, mobileVPNView{PeerID: p.ID, Enabled: p.Enabled, PublicKey: p.PublicKey, Client: c})
}

// handleMyVPNGet is the calling phone's tunnel configuration.
func (s *Server) handleMyVPNGet(w http.ResponseWriter, r *http.Request) {
	rec, _ := r.Context().Value(sessionCtxKey).(*sessionRecord)
	st := s.modelState()
	var p *model.WGPeer
	if st != nil {
		p = devicePeer(st, rec.device)
	}
	if p == nil {
		writeProblem(w, http.StatusNotFound, "this phone has no VPN peer yet")
		return
	}
	s.writeMobileVPN(w, http.StatusOK, st, p)
}

// handleMyVPNPut registers the calling phone's public key: it creates the
// phone's peer on the tunnel for phones, or changes the key of the one it
// has. Anyone who may use the app may, while the node has VPN for phones
// on; what the peer reaches is up to grants and the filter rules.
func (s *Server) handleMyVPNPut(w http.ResponseWriter, r *http.Request) {
	rec, _ := r.Context().Value(sessionCtxKey).(*sessionRecord)
	var in struct {
		PublicKey  string `json:"public_key"`
		PrivateKey string `json:"private_key"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&in); err != nil {
		writeProblem(w, http.StatusBadRequest, err.Error())
		return
	}
	if in.PrivateKey != "" {
		writeProblem(w, http.StatusBadRequest, "never send the private key: it stays on the phone")
		return
	}
	in.PublicKey = strings.TrimSpace(in.PublicKey)
	if !validWGPublicKey(in.PublicKey) {
		writeProblem(w, http.StatusBadRequest, "public_key must be a WireGuard public key (32 bytes, base64)")
		return
	}
	st := s.modelState()
	u := s.myUser(rec)
	dev, ok := s.mobileDevice(rec.device)
	if st == nil || u == nil || !ok {
		writeProblem(w, http.StatusForbidden, "this phone is not paired")
		return
	}
	// One registration at a time: the address is taken from the state.
	s.vpnMu.Lock()
	defer s.vpnMu.Unlock()
	st = s.modelState()
	t, err := s.mobileVPNTunnel(st)
	if err != nil {
		writeProblem(w, http.StatusConflict, err.Error())
		return
	}
	// Without an endpoint the phone could not use the peer: make none.
	if t.Endpoint == "" {
		writeProblem(w, http.StatusConflict, fmt.Sprintf("tunnel %q has no public endpoint; set one so phones know where to connect", t.Name))
		return
	}
	for _, e := range st.List(model.KindWGPeer) {
		if p := e.(*model.WGPeer); p.PublicKey == in.PublicKey && p.Device.ID != rec.device {
			writeProblem(w, http.StatusConflict, "this public key belongs to another peer")
			return
		}
	}
	apply := s.Engine.ConfigApply()
	var op confstore.Op
	var title string
	status := http.StatusOK
	if p := devicePeer(st, rec.device); p != nil {
		if p.PublicKey == in.PublicKey && p.Tunnel.ID == t.ID {
			s.writeMobileVPN(w, http.StatusOK, st, p)
			return
		}
		next := *p
		next.PublicKey = in.PublicKey
		if p.Tunnel.ID != t.ID {
			if next.AllowedIPs, err = freeAddresses(st, t); err != nil {
				writeProblem(w, http.StatusConflict, err.Error())
				return
			}
			next.Tunnel = model.Ref[model.WGTunnel]{ID: t.ID}
		}
		js, _ := json.Marshal(&next)
		op = confstore.Op{Type: confstore.OpUpdate, Kind: model.KindWGPeer, ID: p.ID, Object: js, IfMatch: p.Version}
		title = "New VPN key of " + dev.Name
	} else {
		addrs, err := freeAddresses(st, t)
		if err != nil {
			writeProblem(w, http.StatusConflict, err.Error())
			return
		}
		id := confstore.NewID()
		p := &model.WGPeer{
			Meta: model.Meta{ID: id, Name: "phone-" + rec.device[:min(8, len(rec.device))],
				Description: fmt.Sprintf("The Testudo app on %s of %s", dev.Name, u.Username)},
			Enabled: true, Tunnel: model.Ref[model.WGTunnel]{ID: t.ID}, PublicKey: in.PublicKey, AllowedIPs: addrs,
			Keepalive: mobileVPNKeepalive, User: model.Ref[model.User]{ID: u.ID}, Device: model.Ref[model.MobileDevice]{ID: rec.device},
		}
		js, _ := json.Marshal(p)
		op = confstore.Op{Type: confstore.OpCreate, Kind: model.KindWGPeer, ID: id, Object: js}
		title = "VPN for " + dev.Name
		status = http.StatusCreated
	}
	pend, err := apply.Apply(r.Context(), rec.user, title, []confstore.Op{op})
	if err != nil {
		writeProblem(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if err := confirmOwn(apply, rec.user, pend); err != nil {
		writeProblem(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	st = s.modelState()
	e, ok := st.Get(model.KindWGPeer, op.ID)
	if !ok {
		writeProblem(w, http.StatusConflict, "the peer is gone again")
		return
	}
	s.writeMobileVPN(w, status, st, e.(*model.WGPeer))
}

// handleMyVPNDelete removes the calling phone's peer; it works with VPN
// for phones off too, so a phone can always clean up.
func (s *Server) handleMyVPNDelete(w http.ResponseWriter, r *http.Request) {
	rec, _ := r.Context().Value(sessionCtxKey).(*sessionRecord)
	st := s.modelState()
	apply := s.Engine.ConfigApply()
	if st == nil || apply == nil {
		writeProblem(w, http.StatusServiceUnavailable, "the configuration model is not running")
		return
	}
	ops := devicePeerOps(st, rec.device)
	if len(ops) > 0 {
		pend, err := apply.Apply(r.Context(), rec.user, "No more VPN for this phone", ops)
		if err != nil {
			writeProblem(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		if err := confirmOwn(apply, rec.user, pend); err != nil {
			writeProblem(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

func validWGPublicKey(s string) bool {
	b, err := base64.StdEncoding.DecodeString(s)
	return err == nil && len(b) == 32 && len(s) == 44
}
