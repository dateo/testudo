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

package confapi

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"testing"

	"github.com/dateo/testudo/internal/model"
)

// TestDeletingAPhoneTakesItsPeer: an administrator deleting a phone also
// deletes the phone's own WireGuard peer, in the same change; other peers
// of its user stay (ADR 0042, M3).
func TestDeletingAPhoneTakesItsPeer(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	mk := func(e model.Entity) model.Entity {
		t.Helper()
		out, err := r.store.Create(ctx, "test", e)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	ec, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	spki, _ := x509.MarshalPKIXPublicKey(&ec.PublicKey)
	key := "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	u := mk(&model.User{Meta: model.Meta{Name: "alice"}, Username: "alice", Source: "local"})
	dev := mk(&model.MobileDevice{Meta: model.Meta{Name: "alice-phone"}, User: model.Ref[model.User]{ID: u.GetMeta().ID}, Platform: "ios", PublicKey: base64.StdEncoding.EncodeToString(spki)})
	site := mk(&model.Site{Meta: model.Meta{Name: "hq"}})
	zone := mk(&model.Zone{Meta: model.Meta{Name: "vpn"}, DefaultAction: "drop"})
	tun := mk(&model.WGTunnel{Meta: model.Meta{Name: "wg0", Scope: model.SiteScope(site.GetMeta().ID)}, Enabled: true, Device: "wg0",
		Mode: "road_warrior", ListenPort: 51820, Addresses: []string{"10.8.0.1/24"}, PublicKey: key, Zone: model.Ref[model.Zone]{ID: zone.GetMeta().ID}})
	peer := func(name, addr string, device string) model.Entity {
		return mk(&model.WGPeer{Meta: model.Meta{Name: name}, Enabled: true, Tunnel: model.Ref[model.WGTunnel]{ID: tun.GetMeta().ID},
			PublicKey: "BAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=", AllowedIPs: []string{addr},
			User: model.Ref[model.User]{ID: u.GetMeta().ID}, Device: model.Ref[model.MobileDevice]{ID: device}})
	}
	own := peer("phone-1", "10.8.0.2/32", dev.GetMeta().ID)
	laptop := peer("alice-laptop", "10.8.0.3/32", "")

	res := r.do("admin", "DELETE", "/api/v1/mobile-devices/"+dev.GetMeta().ID, nil, "If-Match: "+itoa(dev.GetMeta().Version))
	if res.status != 204 {
		t.Fatalf("delete the phone: %d %s", res.status, res.body)
	}
	st := r.store.Current()
	if _, ok := st.Get(model.KindMobileDevice, dev.GetMeta().ID); ok {
		t.Fatal("the phone is still there")
	}
	if _, ok := st.Get(model.KindWGPeer, own.GetMeta().ID); ok {
		t.Fatal("the phone's peer is still there")
	}
	if _, ok := st.Get(model.KindWGPeer, laptop.GetMeta().ID); !ok {
		t.Fatal("the user's other peer went too")
	}
}
