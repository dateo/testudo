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
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"io/fs"
	"log"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/curve25519"

	"github.com/dateo/testudo/internal/config"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/wgrender"
)

// wgKeys is a key pair as the phone makes it.
func wgKeys(t *testing.T) (priv, pub string) {
	t.Helper()
	k := make([]byte, 32)
	if _, err := rand.Read(k); err != nil {
		t.Fatal(err)
	}
	p, err := curve25519.X25519(k, curve25519.Basepoint)
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(k), base64.StdEncoding.EncodeToString(p)
}

func vpnTunnel(t *testing.T, s *Server, name string, addrs ...string) *model.WGTunnel {
	t.Helper()
	ctx := context.Background()
	st := s.Engine.ConfigStore()
	var zone model.Entity
	for _, z := range s.modelState().List(model.KindZone) {
		zone = z
	}
	if zone == nil {
		var err error
		if zone, err = st.Create(ctx, "test", &model.Zone{Meta: model.Meta{Name: "vpn"}, DefaultAction: "drop"}); err != nil {
			t.Fatal(err)
		}
	}
	var site model.Entity
	for _, x := range s.modelState().List(model.KindSite) {
		site = x
	}
	if site == nil {
		var err error
		if site, err = st.Create(ctx, "test", &model.Site{Meta: model.Meta{Name: "hq"}}); err != nil {
			t.Fatal(err)
		}
	}
	_, server := wgKeys(t)
	e, err := st.Create(ctx, "test", &model.WGTunnel{Meta: model.Meta{Name: name, Scope: model.SiteScope(site.GetMeta().ID)}, Enabled: true, Device: name, Mode: "road_warrior",
		ListenPort: 51820, Addresses: addrs, PublicKey: server, Zone: model.Ref[model.Zone]{ID: zone.GetMeta().ID},
		Endpoint: "vpn.example.net:51820", DNS: []string{"10.8.0.1"}, ClientRoutes: []string{"192.168.10.0/24"}})
	if err != nil {
		t.Fatal(err)
	}
	return e.(*model.WGTunnel)
}

// TestMobileVPN: a paired phone registers its public key and gets its
// own peer on the tunnel for phones, with a free address and the client
// side to build its tunnel from; the private key is never sent nor kept;
// a new key changes the same peer; unpairing the phone removes the peer,
// disabling it takes the peer out of the tunnel (ADR 0042, M3).
func TestMobileVPN(t *testing.T) {
	s, alice := mobileServer(t)
	ph, tok := pairedPhone(t, s, "alice-phone")
	path := "/api/v1/me/devices/current/vpn"
	priv, pub := wgKeys(t)
	body := map[string]any{"public_key": pub}

	var me struct {
		VPNAvailable  bool  `json:"vpn_available"`
		VPNRegistered *bool `json:"vpn_registered"`
	}
	if c := do(t, s, bearer("GET", "/api/v1/me", tok), &me); c != 200 || me.VPNAvailable || me.VPNRegistered == nil || *me.VPNRegistered {
		t.Fatalf("me with VPN off: %d %+v", c, me)
	}
	// Off on this node: 409.
	if c := do(t, s, bearerJSON("PUT", path, tok, body), nil); c != 409 {
		t.Fatalf("registering with VPN off: %d", c)
	}
	if err := s.Engine.Settings().Update(func(th *config.Thresholds) { th.MobileVPNEnabled = true }); err != nil {
		t.Fatal(err)
	}
	// No road-warrior tunnel yet.
	if c := do(t, s, bearerJSON("PUT", path, tok, body), nil); c != 409 {
		t.Fatalf("registering without a tunnel: %d", c)
	}
	tun := vpnTunnel(t, s, "wg0", "10.8.0.1/24", "fd00:8::1/64")

	for name, b := range map[string]map[string]any{
		"short":       {"public_key": "AAAA"},
		"not base64":  {"public_key": strings.Repeat("!", 43) + "="},
		"private key": {"public_key": pub, "private_key": priv},
	} {
		if c := do(t, s, bearerJSON("PUT", path, tok, b), nil); c != 400 {
			t.Errorf("%s: %d, want 400", name, c)
		}
	}
	// A console session has no phone.
	if c := do(t, s, aliceSession(t, s, "PUT", path, body), nil); c != 403 {
		t.Fatalf("a console session registering: %d", c)
	}
	if c := do(t, s, bearer("GET", path, tok), nil); c != 404 {
		t.Fatalf("config before registering: %d", c)
	}

	var got mobileVPNView
	if c := do(t, s, bearerJSON("PUT", path, tok, body), &got); c != 201 {
		t.Fatalf("register: %d", c)
	}
	if got.PublicKey != pub || got.ServerPublicKey != tun.PublicKey || got.Endpoint != "vpn.example.net:51820" || got.Keepalive != 25 ||
		strings.Join(got.Addresses, ",") != "10.8.0.2/32,fd00:8::2/128" ||
		strings.Join(got.AllowedIPs, ",") != "10.8.0.0/24,fd00:8::/64,192.168.10.0/24" || strings.Join(got.DNS, ",") != "10.8.0.1" {
		t.Fatalf("the config: %+v", got)
	}
	peer := devicePeer(s.modelState(), ph.id)
	if peer == nil || peer.User.ID != alice.ID || peer.Tunnel.ID != tun.ID || !peer.Enabled {
		t.Fatalf("the peer: %+v", peer)
	}
	// The private key is nowhere on the node.
	for _, k := range model.Kinds() {
		for _, o := range s.modelState().List(k.Kind) {
			if b, _ := json.Marshal(o); strings.Contains(string(b), priv) {
				t.Fatalf("the private key is in the model: %s", b)
			}
		}
	}
	if c := do(t, s, bearer("GET", "/api/v1/me", tok), &me); c != 200 || !me.VPNAvailable || !*me.VPNRegistered {
		t.Fatalf("me after registering: %d %+v", c, me)
	}
	if c := do(t, s, bearer("GET", path, tok), &got); c != 200 || got.PeerID != peer.ID {
		t.Fatalf("config: %d %+v", c, got)
	}
	// The same key again changes nothing.
	if c := do(t, s, bearerJSON("PUT", path, tok, body), &got); c != 200 || devicePeer(s.modelState(), ph.id).Version != peer.Version {
		t.Fatalf("the same key: %d", c)
	}

	// A second phone gets the next address; it cannot take the first's key.
	ph2, tok2 := pairedPhone(t, s, "alice-ipad")
	if c := do(t, s, bearerJSON("PUT", path, tok2, body), nil); c != 409 {
		t.Fatalf("another phone with the same key: %d", c)
	}
	_, pub2 := wgKeys(t)
	if c := do(t, s, bearerJSON("PUT", path, tok2, map[string]any{"public_key": pub2}), &got); c != 201 || got.Addresses[0] != "10.8.0.3/32" {
		t.Fatalf("second phone: %d %+v", c, got)
	}

	// A new key changes the same peer, its address stays.
	_, pub3 := wgKeys(t)
	if c := do(t, s, bearerJSON("PUT", path, tok, map[string]any{"public_key": pub3}), &got); c != 200 || got.PeerID != peer.ID || got.PublicKey != pub3 || got.Addresses[0] != "10.8.0.2/32" {
		t.Fatalf("new key: %d %+v", c, got)
	}

	// Disabled, the phone's peer is out of the tunnel.
	if !strings.Contains(renderedPeers(t, s, tun), pub3) {
		t.Fatal("the phone's peer is not in the tunnel")
	}
	dev, _ := s.modelState().Get(model.KindMobileDevice, ph.id)
	off := *dev.(*model.MobileDevice)
	off.Disabled = true
	if _, err := s.Engine.ConfigStore().Update(context.Background(), "test", &off, dev.GetMeta().Version); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(renderedPeers(t, s, tun), pub3) {
		t.Fatal("a disabled phone's peer is still in the tunnel")
	}

	// Unpairing the second phone removes its peer in the same change.
	if c := do(t, s, bearer("DELETE", "/api/v1/me/devices/"+ph2.id, tok2), nil); c != 204 {
		t.Fatalf("unpair: %d", c)
	}
	if devicePeer(s.modelState(), ph2.id) != nil {
		t.Fatal("the unpaired phone's peer is still there")
	}

	// The phone removes its own peer; again is fine.
	ph3, tok3 := pairedPhone(t, s, "alice-spare")
	_, pub4 := wgKeys(t)
	if c := do(t, s, bearerJSON("PUT", path, tok3, map[string]any{"public_key": pub4}), nil); c != 201 {
		t.Fatalf("third phone: %d", c)
	}
	for range 2 {
		if c := do(t, s, bearer("DELETE", path, tok3), nil); c != 204 {
			t.Fatalf("delete: %d", c)
		}
	}
	if devicePeer(s.modelState(), ph3.id) != nil {
		t.Fatal("the peer is still there")
	}
}

// TestMobileVPNTunnelChoice: with two road-warrior tunnels the node
// setting decides; without it registering is refused.
func TestMobileVPNTunnelChoice(t *testing.T) {
	s, _ := mobileServer(t)
	_ = s.Engine.Settings().Update(func(th *config.Thresholds) { th.MobileVPNEnabled = true })
	vpnTunnel(t, s, "wg0", "10.8.0.1/24")
	second := vpnTunnel(t, s, "wg1", "10.9.0.1/24")
	_, tok := pairedPhone(t, s, "alice-phone")
	_, pub := wgKeys(t)
	if c := do(t, s, bearerJSON("PUT", "/api/v1/me/devices/current/vpn", tok, map[string]any{"public_key": pub}), nil); c != 409 {
		t.Fatalf("two tunnels, no choice: %d", c)
	}
	if got, err := s.mobileVPNTunnel(s.modelState()); err == nil {
		t.Fatalf("picked %s", got.Name)
	}
	if _, err := s.Engine.ConfigStore().Create(context.Background(), "test", &model.NodeSettings{Meta: model.Meta{Name: "settings"},
		MobileVPNEnabled: true, MobileVPNTunnel: model.Ref[model.WGTunnel]{ID: second.ID}}); err != nil {
		t.Fatal(err)
	}
	var got mobileVPNView
	if c := do(t, s, bearerJSON("PUT", "/api/v1/me/devices/current/vpn", tok, map[string]any{"public_key": pub}), &got); c != 201 || got.ServerName != "wg1" || got.Addresses[0] != "10.9.0.2/32" {
		t.Fatalf("the chosen tunnel: %d %+v", c, got)
	}
}

func TestFreeHost(t *testing.T) {
	_, n, _ := net.ParseCIDR("10.0.0.0/30")
	used := map[string]bool{"10.0.0.1": true}
	if ip, err := freeHost(n, used); err != nil || ip.String() != "10.0.0.2" {
		t.Fatalf("%v %v", ip, err)
	}
	used["10.0.0.2"] = true
	if ip, err := freeHost(n, used); err == nil {
		t.Fatalf("the broadcast address was handed out: %v", ip)
	}
	_, n, _ = net.ParseCIDR("10.1.0.0/24")
	if ip, err := freeHost(n, map[string]bool{"10.1.0.0/29": true}); err != nil || ip.String() != "10.1.0.8" {
		t.Fatalf("a routed network was handed out: %v %v", ip, err)
	}
}

// renderedPeers is the node's rendered WireGuard state.
func renderedPeers(t *testing.T, s *Server, tun *model.WGTunnel) string {
	t.Helper()
	res, _ := wgrender.Render(s.modelState(), wgrender.Options{SiteID: tun.Scope.Target(), Now: time.Now()})
	b, _ := json.Marshal(res)
	return string(b)
}

// TestMobileVPNRefusesUnusableTunnels: no peer is made on a tunnel without
// an endpoint, and the tunnel for phones must be an enabled road-warrior
// tunnel.
func TestMobileVPNRefusesUnusableTunnels(t *testing.T) {
	s, _ := mobileServer(t)
	_ = s.Engine.Settings().Update(func(th *config.Thresholds) { th.MobileVPNEnabled = true })
	tun := vpnTunnel(t, s, "wg0", "10.8.0.1/24")
	ph, tok := pairedPhone(t, s, "alice-phone")
	_, pub := wgKeys(t)
	put := func() int {
		return do(t, s, bearerJSON("PUT", "/api/v1/me/devices/current/vpn", tok, map[string]any{"public_key": pub}), nil)
	}
	ctx := context.Background()
	st := s.Engine.ConfigStore()

	noEndpoint := *tun
	noEndpoint.Endpoint = ""
	e, err := st.Update(ctx, "test", &noEndpoint, tun.Version)
	if err != nil {
		t.Fatal(err)
	}
	if c := put(); c != 409 || devicePeer(s.modelState(), ph.id) != nil {
		t.Fatalf("a tunnel without an endpoint: %d, peer %v", c, devicePeer(s.modelState(), ph.id))
	}

	off := *e.(*model.WGTunnel)
	off.Endpoint, off.Enabled = "vpn.example.net:51820", false
	if _, err := st.Update(ctx, "test", &off, e.GetMeta().Version); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Create(ctx, "test", &model.NodeSettings{Meta: model.Meta{Name: "settings"},
		MobileVPNEnabled: true, MobileVPNTunnel: model.Ref[model.WGTunnel]{ID: tun.ID}}); err != nil {
		t.Fatal(err)
	}
	if c := put(); c != 409 || devicePeer(s.modelState(), ph.id) != nil {
		t.Fatalf("a disabled tunnel for phones: %d", c)
	}
}

// TestMobileVPNPrivateKeyNowhere is the check of #107's "done when": the
// node never keeps the phone's private key. A phone that sends it by
// mistake is refused; neither that request nor a whole register, change
// and unpair round leaves it in the logs, the model's store or SQLite.
func TestMobileVPNPrivateKeyNowhere(t *testing.T) {
	var logs bytes.Buffer
	log.SetOutput(io.MultiWriter(&logs, os.Stderr))
	prevSlog := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(io.MultiWriter(&logs, os.Stderr), &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { log.SetOutput(os.Stderr); slog.SetDefault(prevSlog) })

	s, _ := mobileServer(t)
	_ = s.Engine.Settings().Update(func(th *config.Thresholds) { th.MobileVPNEnabled = true })
	vpnTunnel(t, s, "wg0", "10.8.0.1/24")
	ph, tok := pairedPhone(t, s, "alice-phone")
	path := "/api/v1/me/devices/current/vpn"
	priv, pub := wgKeys(t)
	priv2, pub2 := wgKeys(t)

	if c := do(t, s, bearerJSON("PUT", path, tok, map[string]any{"public_key": pub, "private_key": priv}), nil); c != 400 {
		t.Fatalf("a body with the private key: %d", c)
	}
	if c := do(t, s, bearerJSON("PUT", path, tok, map[string]any{"public_key": pub}), nil); c != 201 {
		t.Fatalf("register: %d", c)
	}
	if c := do(t, s, bearer("GET", path, tok), nil); c != 200 {
		t.Fatalf("config: %d", c)
	}
	if c := do(t, s, bearerJSON("PUT", path, tok, map[string]any{"public_key": pub2}), nil); c != 200 {
		t.Fatalf("new key: %d", c)
	}
	if c := do(t, s, bearer("DELETE", "/api/v1/me/devices/"+ph.id, tok), nil); c != 204 {
		t.Fatalf("unpair: %d", c)
	}

	needles := map[string][]byte{}
	for name, k := range map[string]string{"first": priv, "second": priv2} {
		raw, _ := base64.StdEncoding.DecodeString(k)
		needles[name+" private key (base64)"] = []byte(k)
		needles[name+" private key (raw)"] = raw
		needles[name+" private key (hex)"] = []byte(hex.EncodeToString(raw))
	}
	check := func(where string, b []byte) {
		for what, n := range needles {
			if bytes.Contains(b, n) {
				t.Errorf("the %s is in %s", what, where)
			}
		}
	}
	check("the logs", logs.Bytes())
	for _, k := range model.Kinds() {
		for _, o := range s.modelState().List(k.Kind) {
			b, _ := json.Marshal(o)
			check("the model", b)
		}
	}
	// SQLite (with its journal), the model's store, the secret store and
	// whatever else the node keeps in its storage directory.
	dir := s.Engine.Config().StorageDir
	files := 0
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		files++
		check(p, b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if files == 0 {
		t.Fatalf("nothing in %s to check", dir)
	}
}
