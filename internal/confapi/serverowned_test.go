package confapi

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
)

// systemCreate puts an object into the model the way the server's own
// flows do (the access request flow, the token and pairing routes).
func (r *rig) systemCreate(e model.Entity) model.Entity {
	r.t.Helper()
	if e.GetMeta().ID == "" {
		e.GetMeta().ID = confstore.NewID()
	}
	js, _ := json.Marshal(e)
	if _, err := r.eng.Apply(context.Background(), "system", "", []confstore.Op{{Type: confstore.OpCreate, Kind: e.Kind(), ID: e.GetMeta().ID, Object: js}}); err != nil {
		r.t.Fatalf("system create %s: %v", e.Kind(), err)
	}
	if err := r.eng.Confirm("system"); err != nil {
		r.t.Fatal(err)
	}
	cur, _ := r.store.Current().Get(e.Kind(), e.GetMeta().ID)
	return cur
}

func asMap(e model.Entity) map[string]any {
	js, _ := json.Marshal(e)
	var m map[string]any
	json.Unmarshal(js, &m)
	return m
}

func grantFixture(r *rig) *model.AccessGrant {
	r.t.Helper()
	res := r.mustCreate("admin", "access-resources", map[string]any{"name": "db", "type": "network", "target": "10.0.0.5", "protocol": "tcp"})
	user := r.mustCreate("admin", "users", map[string]any{"name": "carol", "username": "carol", "source": "local"})
	ends := time.Now().Add(time.Hour).UTC()
	g := &model.AccessGrant{Meta: model.Meta{Name: "carol-db"}, Ends: &ends, ApprovedBy: "dave", Request: "req-1"}
	g.Resource.ID = res["id"].(string)
	g.User.ID = user["id"].(string)
	return r.systemCreate(g).(*model.AccessGrant)
}

func TestAnAccessWriterCannotGrantAccessThroughTheConfigurationAPI(t *testing.T) {
	r := newRig(t)
	users["granter"] = Identity{Name: "granter", Permissions: []string{"*:read", "access:write"}}
	t.Cleanup(func() { delete(users, "granter") })
	g := grantFixture(r)

	body := asMap(g)
	delete(body, "id")
	body["name"] = "self-service"
	if res := r.do("granter", "POST", "/api/v1/access-grants", body); res.status != 403 {
		t.Errorf("create a grant directly: %d %s", res.status, res.body)
	}

	cs := r.do("granter", "POST", "/api/v1/changesets", map[string]any{"name": "sneak"})
	if cs.status != 201 {
		t.Fatalf("change set: %d %s", cs.status, cs.body)
	}
	if res := r.do("granter", "POST", "/api/v1/access-grants?changeset="+cs.json(t)["id"].(string), body); res.status != 403 {
		t.Errorf("create a grant in a change set: %d %s", res.status, res.body)
	}

	ext := asMap(g)
	ext["ends"] = time.Now().Add(30 * 24 * time.Hour).UTC()
	ext["approved_by"] = "granter"
	if res := r.do("granter", "PUT", "/api/v1/access-grants/"+g.ID, ext, "If-Match: "+etag(g.Version)); res.status != 403 {
		t.Errorf("extend a grant: %d %s", res.status, res.body)
	}

	// Revoking is deleting, and stays open to the access writer.
	if res := r.do("granter", "DELETE", "/api/v1/access-grants/"+g.ID, nil, "If-Match: "+etag(g.Version)); res.status != 204 {
		t.Fatalf("revoke: %d %s", res.status, res.body)
	}
	r.settle()
	// Reverting the revocation would bring the grant back without approval.
	last := r.store.Current().Index()
	if res := r.do("admin", "POST", "/api/v1/history/"+itoa(last)+"/revert", nil); res.status != 403 {
		t.Errorf("revert a revocation: %d %s", res.status, res.body)
	}
	if _, ok := r.store.Current().Get(model.KindAccessGrant, g.ID); ok {
		t.Error("the revoked grant came back")
	}
}

func TestAnImportDoesNotBringBackGrantsTokensOrScreens(t *testing.T) {
	r := newRig(t)
	g := grantFixture(r)
	backup := r.do("admin", "GET", "/api/v1/export", nil)
	if backup.status != 200 {
		t.Fatalf("export: %d", backup.status)
	}
	if res := r.do("admin", "DELETE", "/api/v1/access-grants/"+g.ID, nil, "If-Match: "+etag(g.Version)); res.status != 204 {
		t.Fatalf("revoke: %d %s", res.status, res.body)
	}
	r.settle()
	imp := r.do("admin", "POST", "/api/v1/import", string(backup.body))
	if imp.status != 200 {
		t.Fatalf("import: %d %s", imp.status, imp.body)
	}
	if imp.header.Get("Testudo-Import-Skipped") != "1" {
		t.Errorf("skipped header %q", imp.header.Get("Testudo-Import-Skipped"))
	}
	if _, ok := r.store.Current().Get(model.KindAccessGrant, g.ID); ok {
		t.Error("the import brought the grant back")
	}
}

func TestTokensAndScreensKeepWhatOnlyTheServerSets(t *testing.T) {
	r := newRig(t)
	hash := strings.Repeat("a", 64)
	if res := r.do("admin", "POST", "/api/v1/api-tokens", map[string]any{"name": "mine", "owner": "admin", "permissions": []string{"*:write"}, "hash": hash}); res.status != 403 {
		t.Errorf("create a token with a chosen hash: %d %s", res.status, res.body)
	}
	if res := r.do("admin", "POST", "/api/v1/wall-displays", map[string]any{"name": "tv", "overviews": []string{"home"}, "hash": hash}); res.status != 403 {
		t.Errorf("create a wall display with a chosen hash: %d %s", res.status, res.body)
	}

	tok := r.systemCreate(&model.APIToken{Meta: model.Meta{Name: "ci"}, Owner: "alice", Permissions: []string{"firewall:write"}, Hash: strings.Repeat("b", 64)}).(*model.APIToken)
	// alice holds firewall, routing and vpn writes but not system:write;
	// she may not widen her token (nobody may: tokens are within their
	// editor's permissions).
	users["sysadmin"] = Identity{Name: "sysadmin", Permissions: []string{"*:read", "system:write"}}
	t.Cleanup(func() { delete(users, "sysadmin") })
	m := asMap(tok)
	m["permissions"] = []string{"firewall:write", "access:write"}
	if res := r.do("sysadmin", "PUT", "/api/v1/api-tokens/"+tok.ID, m, "If-Match: "+etag(tok.Version)); res.status != 403 {
		t.Errorf("widen a token beyond the editor: %d %s", res.status, res.body)
	}
	m = asMap(tok)
	m["hash"] = hash
	m["owner"] = "admin"
	m["disabled"] = true
	if res := r.do("admin", "PUT", "/api/v1/api-tokens/"+tok.ID, m, "If-Match: "+etag(tok.Version)); res.status != 200 {
		t.Fatalf("disable: %d %s", res.status, res.body)
	}
	r.settle()
	cur, _ := r.store.Current().Get(model.KindAPIToken, tok.ID)
	if c := cur.(*model.APIToken); c.Hash != tok.Hash || c.Owner != "alice" || !c.Disabled {
		t.Errorf("token after update: owner %q, hash kept %v, disabled %v", c.Owner, c.Hash == tok.Hash, c.Disabled)
	}

	wall := r.systemCreate(&model.WallDisplay{Meta: model.Meta{Name: "tv"}, Overviews: []string{"home"}, Hash: strings.Repeat("c", 64), PairedBy: "alice"}).(*model.WallDisplay)
	m = asMap(wall)
	m["hash"] = hash
	m["paired_by"] = "admin"
	m["rotate_seconds"] = 30
	if res := r.do("admin", "PUT", "/api/v1/wall-displays/"+wall.ID, m, "If-Match: "+etag(wall.Version)); res.status != 200 {
		t.Fatalf("wall update: %d %s", res.status, res.body)
	}
	r.settle()
	cur, _ = r.store.Current().Get(model.KindWallDisplay, wall.ID)
	if c := cur.(*model.WallDisplay); c.Hash != wall.Hash || c.PairedBy != "alice" || c.Rotate != 30 {
		t.Errorf("wall after update: %+v", c)
	}
}

// TestDeviceCertificatesComeOnlyFromOnboarding: deleting a device
// certificate revokes its serial, so a record made or edited by hand could
// revoke any certificate of the authority, or hide whose it is.
func TestDeviceCertificatesComeOnlyFromOnboarding(t *testing.T) {
	r := newRig(t)
	user := r.mustCreate("admin", "users", map[string]any{"name": "ana", "username": "ana", "source": "local"})
	na := time.Now().Add(90 * 24 * time.Hour).UTC().Truncate(time.Second)
	dc := &model.DeviceCertificate{Meta: model.Meta{Name: "ana-0a1b2c3d"}, Device: "iPhone", Serial: "0a1b2c3d", NotAfter: &na}
	dc.User.ID = user["id"].(string)
	site := r.systemCreate(&model.Site{Meta: model.Meta{Name: "office"}})
	node := r.systemCreate(&model.ClusterNode{Meta: model.Meta{Name: "fw"}, Site: model.Ref[model.Site]{ID: site.GetMeta().ID}, Hostname: "fw", Address: "10.0.0.1"})
	radio := r.systemCreate(&model.WiFiRadio{Meta: model.Meta{Name: "radio", Scope: model.NodeScope(node.GetMeta().ID)}, Device: "wlan0", Band: "2.4ghz", Channel: 6, Country: "DE"})
	network := r.systemCreate(&model.WiFiNetwork{Meta: model.Meta{Name: "corp", Scope: model.NodeScope(node.GetMeta().ID)}, SSID: "Corp", Security: "open",
		Radio: model.Ref[model.WiFiRadio]{ID: radio.GetMeta().ID}})
	dc.Network.ID = network.GetMeta().ID
	body := asMap(dc)
	delete(body, "id")
	if res := r.do("admin", "POST", "/api/v1/device-certificates", body); res.status != 403 {
		t.Errorf("create a device certificate by hand: %d %s", res.status, res.body)
	}

	// A member's engine, forwarded to the leader as the system, makes it.
	users["system"] = Identity{Name: "system", Permissions: []string{"nac:write"}, System: true}
	users["nacadmin"] = Identity{Name: "nacadmin", Permissions: []string{"*:read", "nac:write"}}
	t.Cleanup(func() { delete(users, "system"); delete(users, "nacadmin") })
	if res := r.do("nacadmin", "POST", "/api/v1/device-certificates", body); res.status != 403 {
		t.Errorf("a network access writer created a device certificate: %d %s", res.status, res.body)
	}
	made := r.do("system", "POST", "/api/v1/device-certificates", body)
	if made.status != 201 {
		t.Fatalf("the forwarded system could not record a device certificate: %d %s", made.status, made.body)
	}
	r.settle()
	got0, _ := r.store.Current().Get(model.KindDeviceCertificate, made.json(t)["id"].(string))
	cur := got0.(*model.DeviceCertificate)
	other := asMap(cur)
	other["serial"] = "ffff"
	if res := r.do("admin", "PUT", "/api/v1/device-certificates/"+cur.ID, other, "If-Match: "+etag(cur.Version)); res.status/100 == 2 {
		if g, _ := r.store.Current().Get(model.KindDeviceCertificate, cur.ID); g.(*model.DeviceCertificate).Serial != "0a1b2c3d" {
			t.Error("an edit changed the serial")
		}
		r.settle()
	}
	got, _ := r.store.Current().Get(model.KindDeviceCertificate, cur.ID)
	cur = got.(*model.DeviceCertificate)
	desc := asMap(cur)
	desc["description"] = "Ana's work phone"
	if res := r.do("admin", "PUT", "/api/v1/device-certificates/"+cur.ID, desc, "If-Match: "+etag(cur.Version)); res.status != 200 {
		t.Errorf("describe a device certificate: %d %s", res.status, res.body)
	}
	r.settle()
	cur2, _ := r.store.Current().Get(model.KindDeviceCertificate, cur.ID)
	if res := r.do("admin", "DELETE", "/api/v1/device-certificates/"+cur.ID, nil, "If-Match: "+etag(cur2.GetMeta().Version)); res.status != 204 {
		t.Errorf("delete (revoke) a device certificate: %d %s", res.status, res.body)
	}
}

// TestMobileDeviceKeepsItsKey: a phone is paired by its user (ADR 0042),
// never created by hand, and an edit keeps its user and key: another key
// would hand the user's phone sign-in to whoever holds it.
func TestMobileDeviceKeepsItsKey(t *testing.T) {
	r := newRig(t)
	ana := r.mustCreate("admin", "users", map[string]any{"name": "ana", "username": "ana", "source": "local"})
	bob := r.mustCreate("admin", "users", map[string]any{"name": "bob", "username": "bob", "source": "local"})
	const key = "MFkwEwYHKoZIzj0CAQYIKoZIzj0DAQcDQgAEcwr8Ws2fOrOvFpO/erCR+uPmvGwvr1IaPVUIHgwg05n4P1REgBr/hI1ISz2EEL5955amCII8xFXOZKzqvuO1Vw=="
	if _, err := model.ParseDeviceKey(key); err != nil {
		t.Fatal(err)
	}
	body := map[string]any{"name": "ana-phone", "user": ana["id"], "platform": "ios", "public_key": key}
	if res := r.do("admin", "POST", "/api/v1/mobile-devices", body); res.status != 403 {
		t.Errorf("create a phone by hand: %d %s", res.status, res.body)
	}
	dev := &model.MobileDevice{Meta: model.Meta{Name: "ana-phone"}, Platform: "ios", PublicKey: key}
	dev.User.ID = ana["id"].(string)
	made := r.systemCreate(dev).(*model.MobileDevice)
	m := asMap(made)
	m["user"] = bob["id"]
	m["public_key"] = "MFkwEwYHKoZIzj0CAQYIKoZIzj0DAQcDQgAEaaaa"
	m["disabled"] = true
	if res := r.do("admin", "PUT", "/api/v1/mobile-devices/"+made.ID, m, "If-Match: "+etag(made.Version)); res.status != 200 {
		t.Fatalf("disable: %d %s", res.status, res.body)
	}
	r.settle()
	cur, _ := r.store.Current().Get(model.KindMobileDevice, made.ID)
	if c := cur.(*model.MobileDevice); c.User.ID != ana["id"] || c.PublicKey != key || !c.Disabled {
		t.Errorf("phone after update: %+v", c)
	}
}
