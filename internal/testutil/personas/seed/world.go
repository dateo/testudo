package main

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"net/http/cookiejar"
	"net/url"

	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"

	"github.com/dateo/testudo/internal/testutil/personas"
)

// The objects the personas' tasks need (persona-qa.md): a tunnel with the
// remote workers' peers (P01 checks no private key shows, P14/P15 own
// them), a laptop the service desk looks up by user or MAC (P09), and the
// database a contractor may reach for two hours after approval, with one
// request waiting for the approver (P07), and the lobby's captive portal
// the front desk makes vouchers for (P12). Addresses are documentation and
// fixture ranges; names are the fixture's.
const (
	tunnelName   = "wg-staff"
	vpnZone      = "vpn"
	resourceName = "db01"
	policyName   = "db01-contractors"
	guestZone    = "guest"
	portalName   = "lobby"
	// requester asks for db01 so that one request waits. Dana, whose
	// task it is, is a vpn-user and gets no console session.
	requester = "olivia"
)

var peers = []struct{ name, user, addr string }{
	{"victor-laptop", "victor", "10.66.0.10/32"},
	{"victor-phone", "victor", "10.66.0.11/32"},
	{"dana-laptop", "dana", "10.66.0.20/32"},
}

var endpoints = []struct{ name, owner, mac string }{
	{"olivia-laptop", "olivia", "02:00:5e:10:00:21"},
	{"lena-laptop", "lena", "02:00:5e:10:00:22"},
	{"hannah-desk", "hannah", "02:00:5e:10:00:23"},
}

// seedWorld makes what is missing of the world; a second run changes
// nothing. users maps usernames to IDs; pw holds the logins just set.
func seedWorld(c *client, sites, users, pw map[string]string) {
	hq := "site:" + sites[personas.SiteBerlin]
	zones := c.existing("/api/v1/zones")
	if zones[vpnZone] == "" {
		zones[vpnZone] = c.create("/api/v1/zones", map[string]any{"name": vpnZone, "scope": "global", "default_action": "drop"})
	}
	tunnels := c.existing("/api/v1/wg-tunnels")
	if tunnels[tunnelName] == "" {
		// The node makes the key and keeps the private half in its
		// secret store; the seed sees the public key only.
		status, key, err := c.call("POST", "/api/v1/wg/tunnel-key", map[string]any{})
		if err != nil || status != 201 {
			log.Fatalf("tunnel key: %d %v %v", status, key, err)
		}
		tunnels[tunnelName] = c.create("/api/v1/wg-tunnels", map[string]any{"name": tunnelName, "scope": hq, "enabled": true,
			"device": "wg0", "mode": "road_warrior", "listen_port": 51820, "addresses": []string{"10.66.0.1/24"},
			"public_key": key["public_key"], "key_ref": key["key_ref"], "zone": zones[vpnZone], "endpoint": "vpn.example.com:51820"})
	}
	have := c.existing("/api/v1/wg-peers")
	for _, p := range peers {
		if have[p.name] != "" {
			continue
		}
		// A peer's private key is the client's (the browser makes it
		// in the console); here it is thrown away at once.
		k, err := wgtypes.GeneratePrivateKey()
		if err != nil {
			log.Fatal(err)
		}
		c.create("/api/v1/wg-peers", map[string]any{"name": p.name, "scope": hq, "enabled": true, "tunnel": tunnels[tunnelName],
			"public_key": k.PublicKey().String(), "allowed_ips": []string{p.addr}, "keepalive": 25, "user": users[p.user]})
	}
	// The lobby's guest network and its portal at headquarters, where
	// the front desk makes vouchers (P12).
	if zones[guestZone] == "" {
		zones[guestZone] = c.create("/api/v1/zones", map[string]any{"name": guestZone, "scope": hq, "default_action": "drop"})
	}
	if c.existing("/api/v1/captive-portals")[portalName] == "" {
		c.create("/api/v1/captive-portals", map[string]any{"name": portalName, "scope": hq, "enabled": true,
			"zones": []string{zones[guestZone]}, "methods": []string{"vouchers"}, "title": "Guest Wi-Fi", "duration": "8h"})
	}
	have = c.existing("/api/v1/nac-endpoints")
	for _, e := range endpoints {
		if have[e.name] == "" {
			c.create("/api/v1/nac-endpoints", map[string]any{"name": e.name, "scope": "global", "mac": e.mac,
				"owner": users[e.owner], "note": "QA fixture"})
		}
	}
	resources := c.existing("/api/v1/access-resources")
	if resources[resourceName] == "" {
		resources[resourceName] = c.create("/api/v1/access-resources", map[string]any{"name": resourceName, "scope": "global",
			"type": "network", "target": "10.20.0.15", "protocol": "tcp", "ports": "5432",
			"description": "QA fixture: the customer database"})
	}
	if c.existing("/api/v1/access-policies")[policyName] == "" {
		c.create("/api/v1/access-policies", map[string]any{"name": policyName, "scope": "global", "resource": resources[resourceName],
			"steps": []map[string]any{
				{"type": "who", "users": []string{users["dana"], users[requester]}},
				{"type": "approval"},
				{"type": "grant", "max_duration": "2h"},
			}})
	}
	r := signIn(c.base, requester, pw[requester])
	var grants []struct {
		ResourceID string `json:"resource_id"`
		State      string `json:"state"`
	}
	r.get("/api/v1/me/access/grants", &grants)
	for _, g := range grants {
		if g.ResourceID == resources[resourceName] && g.State == "pending" {
			return
		}
	}
	if status, out, err := r.call("POST", "/api/v1/me/access/requests", map[string]any{"resource_id": resources[resourceName],
		"ttl_sec": 7200, "justification": "Migrate the reporting schema", "ticket": "CHG-1042"}); err != nil || status >= 300 {
		log.Fatalf("request %s as %s: %d %v %v", resourceName, requester, status, out, err)
	}
}

// get decodes the JSON at path into v.
func (c *client) get(path string, v any) {
	res, err := c.hc.Get(c.base + path)
	if err != nil {
		log.Fatalf("GET %s: %v", path, err)
	}
	defer res.Body.Close()
	if err := json.NewDecoder(res.Body).Decode(v); err != nil || res.StatusCode != 200 {
		log.Fatalf("GET %s: %d %v", path, res.StatusCode, err)
	}
}

// signIn returns a client with a session of user.
func signIn(base, user, password string) *client {
	jar, _ := cookiejar.New(nil)
	c := &client{base: base, hc: &http.Client{Jar: jar}}
	form := url.Values{"username": {user}, "password": {password}}
	req, _ := http.NewRequest("POST", base+"/login", bytes.NewBufferString(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", base)
	res, err := c.hc.Do(req)
	if err != nil {
		log.Fatalf("login as %s: %v", user, err)
	}
	res.Body.Close()
	if status, _, _ := c.call("GET", "/api/v1/whoami", nil); status != 200 {
		log.Fatalf("login as %s failed: whoami %d", user, status)
	}
	return c
}
