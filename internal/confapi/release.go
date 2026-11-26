package confapi

import (
	"net"
	"net/http"
	"slices"
	"strings"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/model"
)

// Deleting a host that others derive from (I3 of docs/integration/
// adr-journeys.md): GET /api/v1/hosts/{id}/release lists the objects
// derived from the host, each with what can be done: detach (it keeps the
// host's values as its own) or delete it with the host. References that
// are not derived (rules, groups, services) still block: they change
// first, by a person, as before.

// Dependent is an object derived from the host.
type Dependent struct {
	Kind    model.Kind `json:"kind"`
	ID      string     `json:"id"`
	Name    string     `json:"name"`
	What    string     `json:"what"`
	Options []Option   `json:"options"`
}

// Option is one way to release a dependent: the writes it makes.
type Option struct {
	Key    string  `json:"key"` // detach, delete
	Label  string  `json:"label"`
	Writes []Write `json:"writes"`
}

func (s *Server) hostRelease(w http.ResponseWriter, r *http.Request) {
	info, _ := model.Lookup(string(model.KindHost))
	if !who(r).mayKindAnywhere(info, "read") {
		fail(w, http.StatusForbidden, "forbidden", "needs "+info.Desc.Perm+":view")
		return
	}
	st := s.Store.Current()
	if _, ok := st.Get(model.KindHost, r.PathValue("id")); !ok {
		fail(w, http.StatusNotFound, "not_found", "no such host")
		return
	}
	deps, blocking := releaseHost(st, r.PathValue("id"))
	writeJSON(w, http.StatusOK, map[string]any{"dependents": deps, "blocking": blocking})
}

// releaseHost lists what is derived from the host and what blocks its
// delete otherwise.
func releaseHost(st *confstore.State, hostID string) ([]Dependent, []confstore.Use) {
	deps := []Dependent{}
	blocking := []confstore.Use{}
	seen := map[string]bool{}
	for _, u := range st.UsedBy(model.KindHost, hostID) {
		if seen[string(u.Kind)+u.ID] {
			continue
		}
		e, ok := st.Get(u.Kind, u.ID)
		if !ok {
			continue
		}
		var d *Dependent
		switch o := e.(type) {
		case *model.DNSRecord:
			if o.Target.ID == hostID {
				d = releaseRecord(st, o)
			}
		case *model.DHCPScope:
			d = releaseReservations(st, o, hostID)
		case *model.NATRule:
			if o.TranslateHost.ID == hostID {
				d = releaseNAT(st, o)
			}
		case *model.NACEndpoint:
			if o.Host.ID == hostID {
				c := *o
				c.Host = model.Ref[model.Host]{}
				d = &Dependent{Kind: o.Kind(), ID: o.ID, Name: o.Name, What: "the NAC endpoint of " + strings.ToUpper(o.MAC),
					Options: []Option{{Key: "detach", Label: "Keep the endpoint, linked to no host", Writes: []Write{put("nac-endpoints", o.ID, o.Version, c)}}}}
			}
		}
		if d == nil {
			blocking = append(blocking, u)
			continue
		}
		seen[string(u.Kind)+u.ID] = true
		deps = append(deps, *d)
	}
	return deps, blocking
}

func put(plural, id string, version int64, obj any) Write {
	return Write{Plural: plural, Method: "PUT", ID: id, Version: version, Object: mustJSON(obj)}
}

func del(plural, id string, version int64) Write {
	return Write{Plural: plural, Method: "DELETE", ID: id, Version: version}
}

func releaseRecord(st *confstore.State, o *model.DNSRecord) *Dependent {
	d := &Dependent{Kind: o.Kind(), ID: o.ID, Name: o.Name, What: o.Type + " record " + o.Host}
	d.Options = append(d.Options, Option{Key: "delete", Label: "Delete the record", Writes: []Write{del("dns-records", o.ID, o.Version)}})
	// Detach: the record keeps the host's first address of its type.
	if vals := st.RecordValues(o); len(vals) > 0 {
		c := *o
		c.Target, c.Value = model.Ref[model.Host]{}, vals[0]
		d.Options = append(d.Options, Option{Key: "detach", Label: "Keep the record, answering " + vals[0], Writes: []Write{put("dns-records", o.ID, o.Version, c)}})
	}
	return d
}

func releaseReservations(st *confstore.State, o *model.DHCPScope, hostID string) *Dependent {
	if !slices.ContainsFunc(o.Reservations, func(x model.DHCPReservation) bool { return x.HostRef.ID == hostID }) {
		return nil
	}
	_, subnet, _ := net.ParseCIDR(o.Subnet)
	dropped, kept := *o, *o
	dropped.Reservations, kept.Reservations = nil, nil
	what := ""
	for _, x := range o.Reservations {
		if x.HostRef.ID != hostID {
			dropped.Reservations = append(dropped.Reservations, x)
			kept.Reservations = append(kept.Reservations, x)
			continue
		}
		f, _ := st.FollowReservation(x, subnet)
		f.HostRef = model.Ref[model.Host]{}
		kept.Reservations = append(kept.Reservations, f)
		what = "the reservation of " + f.Address + " for " + strings.ToUpper(f.MAC)
	}
	return &Dependent{Kind: o.Kind(), ID: o.ID, Name: o.Name, What: what + " in " + o.Name, Options: []Option{
		{Key: "delete", Label: "Remove the reservation", Writes: []Write{put("dhcp-scopes", o.ID, o.Version, dropped)}},
		{Key: "detach", Label: "Keep the reservation as it is now", Writes: []Write{put("dhcp-scopes", o.ID, o.Version, kept)}},
	}}
}

func releaseNAT(st *confstore.State, o *model.NATRule) *Dependent {
	d := &Dependent{Kind: o.Kind(), ID: o.ID, Name: o.Name, What: "the " + o.Type + " " + o.Name}
	d.Options = append(d.Options, Option{Key: "delete", Label: "Delete the translation", Writes: []Write{del("nat-rules", o.ID, o.Version)}})
	if to := st.NATTarget(o); to != "" {
		c := *o
		c.TranslateHost, c.TranslateTo = model.Ref[model.Host]{}, to
		d.Options = append(d.Options, Option{Key: "detach", Label: "Keep it, translating to " + to, Writes: []Write{put("nat-rules", o.ID, o.Version, c)}})
	}
	return d
}

// consistency answers GET /api/v1/consistency: where the model disagrees
// with itself or with the network, as findings with fixes (ADR I5).
func (s *Server) consistency(w http.ResponseWriter, r *http.Request) {
	info, _ := model.Lookup(string(model.KindHost))
	if !who(r).mayKindAnywhere(info, "read") {
		fail(w, http.StatusForbidden, "forbidden", "needs "+info.Desc.Perm+":view")
		return
	}
	if s.Consistency == nil {
		writeJSON(w, http.StatusOK, map[string]any{"findings": []any{}})
		return
	}
	fs, err := s.Consistency(r.Context())
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"findings": fs})
}
