package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/discovery"
	"github.com/noahzmr/testudo/internal/events"
	"github.com/noahzmr/testudo/internal/jobs"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/storage"
)

// Discovery scans (ADR 0012): each one a job of the activity centre, one
// at a time on a node and at most scansPerHour per user, recorded in the
// audit, its result kept and compared with the scan before it of the same
// target and with the model's hosts.

const scansPerHour = 10

// ErrScanBusy is a scan asked for while another runs on this node.
var ErrScanBusy = errors.New("a scan already runs on this node; stop it or wait for it")

// ErrScanCompare is a comparison that cannot be made.
var ErrScanCompare = errors.New("these scans cannot be compared")

// QuotaError is a user over the hourly number of scans.
type QuotaError struct{ RetryAfter time.Duration }

func (q QuotaError) Error() string {
	return fmt.Sprintf("at most %d scans an hour; the next one in %s", scansPerHour, q.RetryAfter.Round(time.Minute))
}

type scanState struct {
	mu      sync.Mutex
	running string
	byUser  map[string][]time.Time
}

// ScanRequest is a scan asked for.
type ScanRequest struct {
	Target  string `json:"target"`
	Profile string `json:"profile"`
	Ports   string `json:"ports,omitempty"`
}

// StartScan checks a request and runs the scan as a job; it answers the
// scan's record at once.
func (e *Engine) StartScan(ctx context.Context, actor string, req ScanRequest) (storage.Scan, error) {
	if e.store == nil {
		return storage.Scan{}, errors.New("this node keeps no scans")
	}
	target, err := e.scanTarget(req.Target)
	if err != nil {
		return storage.Scan{}, err
	}
	if req.Profile == "" {
		req.Profile = "quick"
	}
	prof, ok := discovery.ProfileNamed(req.Profile)
	if !ok {
		return storage.Scan{}, fmt.Errorf("no scan profile %q", req.Profile)
	}
	if _, err := discovery.ScanArgs(req.Profile, req.Ports, target); err != nil {
		return storage.Scan{}, err
	}
	if !discovery.NmapAvailable() {
		return storage.Scan{}, discovery.ErrNoNmap
	}
	now := time.Now()
	e.scans.mu.Lock()
	if e.scans.running != "" {
		e.scans.mu.Unlock()
		return storage.Scan{}, ErrScanBusy
	}
	if e.scans.byUser == nil {
		e.scans.byUser = map[string][]time.Time{}
	}
	recent := slices.DeleteFunc(e.scans.byUser[actor], func(t time.Time) bool { return now.Sub(t) > time.Hour })
	if len(recent) >= scansPerHour {
		e.scans.byUser[actor] = recent
		e.scans.mu.Unlock()
		return storage.Scan{}, QuotaError{RetryAfter: time.Hour - now.Sub(recent[0])}
	}
	e.scans.byUser[actor] = append(recent, now)
	sc := storage.Scan{ID: confstore.NewID(), Started: now, Target: target, Profile: req.Profile, Ports: req.Ports, Actor: actor, State: "running"}
	e.scans.running = sc.ID
	e.scans.mu.Unlock()
	_ = e.store.PruneScans(ctx, now.Add(-storage.ScanRetention))
	args, _ := json.Marshal(map[string]string{"target": target, "profile": req.Profile, "ports": req.Ports})
	e.Audit(actor, "discovery_scan", string(args), nil)
	// The record is there before the job can end; the job works on its
	// own copy.
	if err := e.store.SaveScan(ctx, sc); err != nil {
		e.scans.mu.Lock()
		e.scans.running = ""
		e.scans.mu.Unlock()
		return storage.Scan{}, err
	}
	run := sc

	j := e.jobs.Start(ctx, jobs.Spec{Kind: "scan", Title: fmt.Sprintf("Scan %s (%s)", target, strings.ToLower(prof.Title)), Actor: actor, Area: "discovery", Cancellable: true},
		func(ctx context.Context, h *jobs.Handle) (jobs.Result, error) {
			defer func() { e.scans.mu.Lock(); e.scans.running = ""; e.scans.mu.Unlock() }()
			h.Progress(0, 1000, "", "starting nmap")
			found, err := discovery.RunScan(ctx, req.Profile, req.Ports, target, func(p discovery.Progress) {
				h.Progress(int64(p.Percent*10), 1000, "", p.Task)
			})
			run.Ended = time.Now()
			bg := context.WithoutCancel(ctx)
			if err != nil {
				run.State, run.Error = "failed", err.Error()
				if ctx.Err() != nil {
					run.State, run.Error = "cancelled", ""
				}
				_ = e.store.SaveScan(bg, run)
				return jobs.Result{}, err
			}
			hosts := make([]storage.ScanHost, 0, len(found))
			for _, d := range found {
				if e.inventory != nil {
					d.Reporter = "scan:" + run.ID
					e.inventory.Observe(d)
				}
				hosts = append(hosts, storage.ScanHost{IP: d.IP, MAC: d.MAC, Hostname: d.Hostname, Vendor: d.Vendor, Ports: d.OpenPorts, Services: d.Services,
					OS: d.OSHint, OSFamily: d.OSFamily, OSAccuracy: d.OSConfidence})
			}
			run.State, run.Hosts = "done", len(hosts)
			if err := e.store.SaveScanHosts(bg, run.ID, hosts); err != nil {
				return jobs.Result{}, err
			}
			if err := e.store.SaveScan(bg, run); err != nil {
				return jobs.Result{}, err
			}
			res, _ := e.ScanResult(bg, run.ID)
			e.driftAlerts(res)
			sum := fmt.Sprintf("%d %s up", len(hosts), plural(len(hosts), "host", "hosts"))
			if res.Previous != "" {
				sum += fmt.Sprintf(" · %d new · %d gone", res.New, len(res.Gone))
			}
			if res.Unknown > 0 {
				sum += fmt.Sprintf(" · %d not a host yet", res.Unknown)
			}
			return jobs.Result{Summary: sum, Link: "#/live/scans?open=" + run.ID}, nil
		})
	sc.Job = j.ID
	_ = e.store.SetScanJob(ctx, sc.ID, j.ID)
	return sc, nil
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// StopScan stops a running scan.
func (e *Engine) StopScan(ctx context.Context, id string) error {
	sc, err := e.store.GetScan(ctx, id)
	if err != nil {
		return err
	}
	if sc.State != "running" || sc.Job == "" {
		return errors.New("the scan is not running")
	}
	_, err = e.jobs.Cancel(sc.Job)
	return err
}

// ScanHostView is a found host with how it stands.
type ScanHostView struct {
	storage.ScanHost
	// Status against the scan before of the same target: new, changed or
	// same; empty without one.
	Status  string   `json:"status,omitempty"`
	Changes []string `json:"changes,omitempty"`
	// Host is the model's host that names this address, if one does.
	Host *model.OwnerRef `json:"host,omitempty"`
	// HostName is its name.
	HostName string `json:"host_name,omitempty"`
}

// ScanResultView is a scan's result.
type ScanResultView struct {
	Scan     storage.Scan       `json:"scan"`
	Hosts    []ScanHostView     `json:"hosts"`
	Gone     []storage.ScanHost `json:"gone,omitempty"`
	Previous string             `json:"previous,omitempty"`
	New      int                `json:"new"`
	Unknown  int                `json:"unknown"`
}

// ScanResult answers a scan with its hosts compared with the scan before
// and with the model's hosts.
func (e *Engine) ScanResult(ctx context.Context, id string) (ScanResultView, error) {
	return e.CompareScans(ctx, id, "")
}

// CompareScans is a scan's result against another scan; an empty against
// is the scan before of the same target.
func (e *Engine) CompareScans(ctx context.Context, id, against string) (ScanResultView, error) {
	sc, err := e.store.GetScan(ctx, id)
	if err != nil {
		return ScanResultView{}, err
	}
	hosts, err := e.store.ScanHosts(ctx, id)
	if err != nil {
		return ScanResultView{}, err
	}
	out := ScanResultView{Scan: sc}
	var prev map[string]storage.ScanHost
	var p storage.Scan
	if against != "" {
		if p, err = e.store.GetScan(ctx, against); err != nil {
			return ScanResultView{}, err
		}
		if p.ID == sc.ID {
			return ScanResultView{}, fmt.Errorf("%w: a scan compared with itself", ErrScanCompare)
		}
		if p.State != "done" {
			return ScanResultView{}, fmt.Errorf("%w: scan %s has not finished", ErrScanCompare, p.ID)
		}
	} else {
		p, err = e.store.PreviousScan(ctx, sc)
	}
	if err == nil {
		out.Previous = p.ID
		ph, _ := e.store.ScanHosts(ctx, p.ID)
		prev = map[string]storage.ScanHost{}
		for _, h := range ph {
			prev[h.IP] = h
		}
	}
	modelHosts := e.hostsByAddress()
	for _, h := range hosts {
		v := ScanHostView{ScanHost: h}
		if prev != nil {
			if p, ok := prev[h.IP]; !ok {
				v.Status = "new"
				out.New++
			} else {
				if !slices.Equal(p.Ports, h.Ports) {
					v.Changes = append(v.Changes, fmt.Sprintf("ports %s → %s", portList(p.Ports), portList(h.Ports)))
				}
				if p.MAC != "" && h.MAC != "" && p.MAC != h.MAC {
					v.Changes = append(v.Changes, "hardware address "+p.MAC+" → "+h.MAC)
				}
				v.Changes = append(v.Changes, serviceChanges(p.Services, h.Services)...)
				if p.OS != "" && h.OS != "" && p.OS != h.OS {
					v.Changes = append(v.Changes, fmt.Sprintf("operating system %s → %s (%d %%)", p.OS, h.OS, h.OSAccuracy))
				}
				v.Status = "same"
				if len(v.Changes) > 0 {
					v.Status = "changed"
				}
				delete(prev, h.IP)
			}
		}
		if m := modelHosts(h.IP); m != nil {
			v.Host, v.HostName = &model.OwnerRef{Kind: model.KindHost, ID: m.ID}, m.Name
		} else {
			out.Unknown++
		}
		out.Hosts = append(out.Hosts, v)
	}
	for _, p := range prev {
		out.Gone = append(out.Gone, p)
	}
	slices.SortFunc(out.Gone, func(a, b storage.ScanHost) int { return strings.Compare(a.IP, b.IP) })
	return out, nil
}

// serviceChanges says which services changed version on a port that was
// open in both scans ("22/tcp OpenSSH 9.6 → 9.7"). Ports that opened or
// closed are in the ports line already.
func serviceChanges(before, after []string) []string {
	byPort := func(svcs []string) map[string]string {
		m := map[string]string{}
		for _, s := range svcs {
			port, rest, _ := strings.Cut(s, " ")
			m[port] = rest
		}
		return m
	}
	b, a := byPort(before), byPort(after)
	var out []string
	for port, now := range a {
		if was, ok := b[port]; ok && was != now {
			out = append(out, fmt.Sprintf("%s: %s → %s", port, was, now))
		}
	}
	slices.Sort(out)
	return out
}

func portList(ps []uint16) string {
	if len(ps) == 0 {
		return "none"
	}
	s := make([]string, len(ps))
	for i, p := range ps {
		s[i] = fmt.Sprint(p)
	}
	return strings.Join(s, ",")
}

// hostsByAddress finds the model's host that names an address: one of
// its addresses, a network or a range holding it.
func (e *Engine) hostsByAddress() func(ip string) *model.Host {
	var hosts []*model.Host
	if e.conf.store != nil {
		for _, o := range e.conf.store.Current().List(model.KindHost) {
			hosts = append(hosts, o.(*model.Host))
		}
	}
	return func(ip string) *model.Host {
		a, err := netip.ParseAddr(ip)
		if err != nil {
			return nil
		}
		for _, h := range hosts {
			for _, x := range h.Addresses {
				if b, err := netip.ParseAddr(x); err == nil && b == a {
					return h
				}
				if p, err := netip.ParsePrefix(x); err == nil && p.Contains(a) && p.Bits() == p.Addr().BitLen() {
					return h
				}
			}
		}
		return nil
	}
}

// Scans lists the newest scans.
func (e *Engine) Scans(ctx context.Context, limit int) ([]storage.Scan, error) {
	if e.store == nil {
		return nil, nil
	}
	return e.store.ListScans(ctx, limit)
}

// RetryAfterSeconds says when the next scan may start.
func (q QuotaError) RetryAfterSeconds() int { return int(q.RetryAfter.Seconds()) + 1 }

// ScanSighting is a scan that found an address, and what it saw there.
type ScanSighting struct {
	Scan storage.Scan     `json:"scan"`
	Seen storage.ScanHost `json:"seen"`
}

// ScansSeeing lists the scans that found an address, newest first.
func (e *Engine) ScansSeeing(ctx context.Context, ip string) ([]ScanSighting, error) {
	if e.store == nil {
		return nil, nil
	}
	if _, err := netip.ParseAddr(ip); err != nil {
		return nil, fmt.Errorf("%q is not an address", ip)
	}
	scans, hosts, err := e.store.ScansWithAddress(ctx, ip, 50)
	out := make([]ScanSighting, len(scans))
	for i := range scans {
		out[i] = ScanSighting{Scan: scans[i], Seen: hosts[i]}
	}
	return out, err
}

// driftAlerts raises a warning when a scan finds a host of the model
// changed (docs/references/history/webui-concept-4.md §2.4): a port open that was closed in
// the scan before, or the host's hardware address answering at an address
// the host does not have.
func (e *Engine) driftAlerts(res ScanResultView) {
	if e.bus == nil {
		return
	}
	raise := func(msg string) {
		e.bus.Publish(events.Event{Kind: events.KindAnomaly, Time: time.Now(), Source: "discovery",
			Payload: events.AnomalyPayload{Severity: "WARN", Message: msg}})
	}
	var prev map[string]storage.ScanHost
	if res.Previous != "" {
		if ph, err := e.store.ScanHosts(context.Background(), res.Previous); err == nil {
			prev = map[string]storage.ScanHost{}
			for _, h := range ph {
				prev[h.IP] = h
			}
		}
	}
	var hosts []*model.Host
	if e.conf.store != nil {
		for _, o := range e.conf.store.Current().List(model.KindHost) {
			hosts = append(hosts, o.(*model.Host))
		}
	}
	for _, h := range res.Hosts {
		if h.Host != nil && prev != nil {
			if p, ok := prev[h.IP]; ok {
				var opened []string
				for _, port := range h.Ports {
					if !slices.Contains(p.Ports, port) {
						opened = append(opened, fmt.Sprint(port))
					}
				}
				if len(opened) > 0 {
					raise(fmt.Sprintf("host %s (%s) has %s open now, closed in the scan before", h.HostName, h.IP,
						plural(len(opened), "port "+strings.Join(opened, ", "), "ports "+strings.Join(opened, ", "))))
				}
			}
		}
		if h.MAC == "" {
			continue
		}
		for _, m := range hosts {
			if m.MAC == "" || !strings.EqualFold(m.MAC, h.MAC) || slices.Contains(m.Addresses, h.IP) {
				continue
			}
			raise(fmt.Sprintf("host %s's hardware address %s answers at %s, which is not one of its addresses", m.Name, h.MAC, h.IP))
		}
	}
}
