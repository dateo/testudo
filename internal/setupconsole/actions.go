package setupconsole

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"net/netip"
	"strings"
)

// AdminUser is the administrator the console gives a new password: the
// one a new installation makes (`testudo user passwd` has the same
// default).
const AdminUser = "testudo"

// pwAlphabet leaves out characters a screen or a keyboard layout confuses
// (0/O, 1/l/I, y/z).
const pwAlphabet = "abcdefghijkmnopqrstuvwx23456789ABCDEFGHJKLMNPQRSTUVWX"

// NewPassword makes a random password of n characters.
func NewPassword(n int) (string, error) {
	var b strings.Builder
	max := big.NewInt(int64(len(pwAlphabet)))
	for range n {
		i, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		b.WriteByte(pwAlphabet[i.Int64()])
	}
	return b.String(), nil
}

// confirm keeps the change just applied: the person at the console made
// it and sees it at once, so nothing waits for the 60 seconds.
func confirm(call Call) error { return call("POST", "/api/v1/apply/confirm", nil, 0, nil) }

// SetAdminPassword gives AdminUser a new random password and returns it;
// a model without that user gets it as an administrator, as `testudo user
// passwd` does.
func SetAdminPassword(call Call) (string, error) {
	var users []struct {
		ID       string `json:"id"`
		Username string `json:"username"`
		Source   string `json:"source"`
	}
	if err := call("GET", "/api/v1/users", nil, 0, &users); err != nil {
		return "", err
	}
	id := ""
	for _, u := range users {
		if u.Username == AdminUser {
			if u.Source != "" && u.Source != "local" {
				return "", fmt.Errorf("%s signs in through %s; its password is not kept here", AdminUser, u.Source)
			}
			id = u.ID
		}
	}
	if id == "" {
		var roles []struct{ ID, Name string }
		if err := call("GET", "/api/v1/roles", nil, 0, &roles); err != nil {
			return "", err
		}
		rid := ""
		for _, r := range roles {
			if r.Name == "admin" {
				rid = r.ID
			}
		}
		if rid == "" {
			return "", fmt.Errorf("the model has no admin role")
		}
		var created struct {
			ID string `json:"id"`
		}
		if err := call("POST", "/api/v1/users", map[string]any{"name": AdminUser, "username": AdminUser, "source": "local", "roles": []string{rid}}, 0, &created); err != nil {
			return "", err
		}
		if err := confirm(call); err != nil {
			return "", err
		}
		id = created.ID
	}
	pw, err := NewPassword(16)
	if err != nil {
		return "", err
	}
	if err := call("POST", "/api/v1/users/"+id+"/password", map[string]string{"password": pw}, 0, nil); err != nil {
		return "", err
	}
	return pw, nil
}

// SetAddress gives a port's interface a new address and moves the DHCP
// scopes that serve it along (Readdress), as one change, confirmed.
func SetAddress(call Call, f *Iface, next netip.Prefix) error {
	if f == nil || f.DHCP || len(f.Addresses) != 1 {
		return fmt.Errorf("only an interface with one fixed address can be readdressed here; use the Web UI")
	}
	old, err := netip.ParsePrefix(f.Addresses[0])
	if err != nil || !old.Addr().Is4() {
		return fmt.Errorf("the interface's address %s is not IPv4 with a prefix; use the Web UI", f.Addresses[0])
	}
	if old == next {
		return nil
	}
	var scopes []map[string]any
	if err := call("GET", "/api/v1/dhcp-scopes", nil, 0, &scopes); err != nil {
		return err
	}
	type write struct {
		path    string
		version int64
		body    map[string]any
	}
	ifBody := clone(f.Raw)
	ifBody["addresses"] = []string{next.String()}
	writes := []write{{"/api/v1/interfaces/" + f.ID, f.Version, ifBody}}
	for _, raw := range scopes {
		if s, _ := raw["interface"].(string); s != f.ID {
			continue
		}
		sc := scopeOf(raw)
		moved, err := Readdress(sc, old, next)
		if err != nil {
			return err
		}
		body := clone(raw)
		body["subnet"], body["pools"], body["dns_servers"], body["ntp_servers"] = moved.Subnet, moved.Pools, moved.DNSServers, moved.NTPServers
		if moved.Router != "" {
			body["router"] = moved.Router
		}
		if res, ok := body["reservations"].([]any); ok {
			for i, r := range res {
				if m, ok := r.(map[string]any); ok && i < len(moved.Reservations) && moved.Reservations[i] != "" {
					m["address"] = moved.Reservations[i]
				}
			}
		}
		id, _ := raw["id"].(string)
		v, _ := raw["version"].(float64)
		writes = append(writes, write{"/api/v1/dhcp-scopes/" + id, int64(v), body})
	}
	var cs struct {
		ID string `json:"id"`
	}
	if err := call("POST", "/api/v1/changesets", map[string]any{"name": "console: " + f.Device + " " + next.String()}, 0, &cs); err != nil {
		return err
	}
	for _, w := range writes {
		if err := call("PUT", w.path+"?changeset="+cs.ID, w.body, w.version, nil); err != nil {
			_ = call("DELETE", "/api/v1/changesets/"+cs.ID, nil, 0, nil)
			return err
		}
	}
	if err := call("POST", "/api/v1/apply", map[string]any{"changesets": []string{cs.ID},
		"note": fmt.Sprintf("console: %s from %s to %s", f.Device, old, next)}, 0, nil); err != nil {
		_ = call("DELETE", "/api/v1/changesets/"+cs.ID, nil, 0, nil)
		return err
	}
	return confirm(call)
}

func scopeOf(raw map[string]any) Scope {
	strs := func(k string) []string {
		var out []string
		if l, ok := raw[k].([]any); ok {
			for _, v := range l {
				s, _ := v.(string)
				out = append(out, s)
			}
		}
		return out
	}
	s := Scope{Pools: strs("pools"), DNSServers: strs("dns_servers"), NTPServers: strs("ntp_servers")}
	s.Name, _ = raw["name"].(string)
	s.Subnet, _ = raw["subnet"].(string)
	s.Router, _ = raw["router"].(string)
	if res, ok := raw["reservations"].([]any); ok {
		for _, r := range res {
			m, _ := r.(map[string]any)
			a, _ := m["address"].(string)
			s.Reservations = append(s.Reservations, a)
		}
	}
	return s
}

func clone(m map[string]any) map[string]any {
	b, _ := json.Marshal(m)
	var out map[string]any
	_ = json.Unmarshal(b, &out)
	if out == nil {
		out = map[string]any{}
	}
	return out
}
