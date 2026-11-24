package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/netip"
	"path/filepath"
	"strconv"
	"time"

	"github.com/noahzmr/testudo/internal/invsnap"
	"github.com/noahzmr/testudo/internal/model"
)

// New, gone and changed (ADR O4): an hourly snapshot of the inventory and
// GET /api/v1/changes/since?t=<unix ms> to compare it with now. Without t
// the comparison starts at the caller's last visit (kept per user in the
// preferences store) or a day ago; POST /api/v1/changes/seen marks
// everything as seen.

const lastVisitKey = "overview:last_visit"

// openInventory opens <storage>/inventory before the server serves.
func (s *Server) openInventory() {
	dir := s.Engine.Config().StorageDir
	if dir == "" {
		return
	}
	st, err := invsnap.Open(filepath.Join(dir, "inventory"))
	if err != nil {
		log.Printf("inventory: %v", err)
		return
	}
	s.inv = st
}

// inventoryLoop takes a snapshot two minutes after the start (the views
// have data then) and every hour after.
func (s *Server) inventoryLoop(ctx context.Context) {
	st := s.inv
	if st == nil {
		return
	}
	first := time.NewTimer(2 * time.Minute)
	defer first.Stop()
	tick := time.NewTicker(time.Hour)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-first.C:
		case <-tick.C:
		}
		if err := st.Save(s.inventoryNow()); err != nil {
			log.Printf("inventory: %v", err)
		}
	}
}

// inventoryNow is the inventory as it is: devices and the services they
// listen on, tunnels and peers, certificates, intel feeds, and the
// countries and networks traffic goes to (from the GeoIP cache).
func (s *Server) inventoryNow() invsnap.Snapshot {
	snap := s.buildSnapshot()
	out := invsnap.Snapshot{At: time.Now().UTC().Truncate(time.Second)}
	for _, d := range snap.Devices {
		key := d.MAC
		if key == "" {
			key = d.IP
		}
		name := d.Hostname
		if name == "" {
			name = d.IP
		}
		detail := d.IP
		if d.Vendor != "" {
			detail += " · " + d.Vendor
		}
		out.Add("device", key, invsnap.Item{Label: name, Detail: detail, Href: "#/live/devices?q=" + d.IP})
		for _, p := range d.OpenPorts {
			out.Add("service", fmt.Sprintf("%s:%d", d.IP, p), invsnap.Item{Label: fmt.Sprintf("%s listens on %d/TCP", name, p), Href: "#/live/devices?q=" + d.IP})
		}
	}
	for _, w := range snap.WireGuard {
		name := w.Label
		if name == "" {
			name = w.Name
		}
		out.Add("tunnel", "wg:"+w.Name, invsnap.Item{Label: "Tunnel " + name, Href: "#/wg-tunnels"})
	}
	for _, sa := range snap.IPsec {
		out.Add("tunnel", "ipsec:"+sa.Name, invsnap.Item{Label: "Tunnel " + sa.Name, Href: "#/ipsec-tunnels"})
	}
	if cs := s.Engine.ConfigStore(); cs != nil {
		cur := cs.Current()
		for _, c := range cur.List(model.KindCertificate) {
			m := c.GetMeta()
			out.Add("certificate", m.ID, invsnap.Item{Label: "Certificate " + m.Name, Href: "#/certificates?open=" + m.ID})
		}
		for _, c := range cur.List(model.KindIntelSource) {
			m := c.GetMeta()
			out.Add("feed", m.ID, invsnap.Item{Label: "List " + m.Name, Href: "#/intel-sources?open=" + m.ID})
		}
	}
	if st := s.Engine.Store(); st != nil {
		seen := map[string]bool{}
		for _, f := range snap.Flows {
			ip := f.B
			if a, err := netip.ParseAddr(ip); err != nil || !a.IsGlobalUnicast() || a.IsPrivate() || seen[ip] {
				continue
			}
			seen[ip] = true
			if g, ok := st.GetGeoIP(context.Background(), ip); ok {
				if g.CountryISO != "" {
					out.Add("country", g.CountryISO, invsnap.Item{Label: "Traffic to " + countryName(g.CountryName, g.CountryISO), Href: "#/live/flows"})
				}
				if g.ASN != 0 {
					org := g.ASOrg
					if org == "" {
						org = "AS" + strconv.FormatUint(uint64(g.ASN), 10)
					}
					out.Add("network", "AS"+strconv.FormatUint(uint64(g.ASN), 10), invsnap.Item{Label: "Traffic to " + org, Href: "#/live/flows"})
				}
			}
		}
	}
	return out
}

func countryName(name, iso string) string {
	if name != "" {
		return name
	}
	return iso
}

// sinceFor is where a comparison starts for a request: t, else the
// caller's last visit, else a day ago.
func (s *Server) sinceFor(r *http.Request, user string) time.Time {
	if ms, err := strconv.ParseInt(r.URL.Query().Get("t"), 10, 64); err == nil && ms > 0 {
		return time.UnixMilli(ms)
	}
	if t, ok := s.lastVisit(user); ok {
		return t
	}
	return time.Now().Add(-24 * time.Hour)
}

func (s *Server) lastVisit(user string) (time.Time, bool) {
	if user == "" || s.shared == nil {
		return time.Time{}, false
	}
	raw, ok := prefStore{s.shared}.LoadPrefs(user)[lastVisitKey]
	if !ok {
		return time.Time{}, false
	}
	var ms int64
	if json.Unmarshal(raw, &ms) != nil || ms <= 0 {
		return time.Time{}, false
	}
	return time.UnixMilli(ms), true
}

// changesSince compares the inventory at since with now.
func (s *Server) changesSince(since time.Time) (invsnap.Changes, bool, error) {
	if s.inv == nil {
		return invsnap.Changes{}, false, invsnap.ErrNone
	}
	old, back, err := s.inv.At(since)
	if err != nil {
		return invsnap.Changes{}, false, err
	}
	return invsnap.Diff(old, s.inventoryNow()), back, nil
}

func (s *Server) handleChangesSince(w http.ResponseWriter, r *http.Request) {
	user := ""
	if rec, _ := r.Context().Value(sessionCtxKey).(*sessionRecord); rec != nil {
		user = rec.user
	}
	since := s.sinceFor(r, user)
	c, back, err := s.changesSince(since)
	if errors.Is(err, invsnap.ErrNone) {
		writeJSONResp(w, map[string]any{"since": since, "collecting": true, "new": []any{}, "gone": []any{}, "changed": []any{}})
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	out := map[string]any{"since": since, "compared_with": c.Since, "new": c.New, "gone": c.Gone, "changed": c.Changed}
	if back {
		out["reaches_back_to"] = c.Since
	}
	if t, ok := s.lastVisit(user); ok {
		out["last_visit"] = t
	}
	writeJSONResp(w, out)
}

func (s *Server) handleChangesSeen(w http.ResponseWriter, r *http.Request) {
	rec, _ := r.Context().Value(sessionCtxKey).(*sessionRecord)
	if rec == nil || s.shared == nil {
		http.Error(w, "no session", http.StatusUnauthorized)
		return
	}
	ps := prefStore{s.shared}
	all := ps.LoadPrefs(rec.user)
	b, _ := json.Marshal(time.Now().UnixMilli())
	all[lastVisitKey] = b
	if err := ps.SavePrefs(rec.user, all); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSONResp(w, map[string]any{"last_visit": time.Now()})
}
