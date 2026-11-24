package engine

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/netip"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/events"
	"github.com/noahzmr/testudo/internal/infra"
	"github.com/noahzmr/testudo/internal/jobs"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/netcheck"
	"github.com/noahzmr/testudo/internal/storage"
	"github.com/noahzmr/testudo/internal/tsdb"
)

// Infrastructure discovery (ADR 0018): the node polls the switches and
// firewalls its infra_discovery objects name, on their schedule or when
// asked, one run at a time, and keeps the newest record of each device.

type infraState struct {
	mu      sync.Mutex
	running string               // the job of the run in progress
	last    map[string]time.Time // discovery id -> when it last ran
	public  map[string]time.Time // device address -> when it was last asked with public
	sched   *infra.Scheduler     // reads known devices by section (N3)
	// What the reads keep (N5): port traffic, configuration snapshots, and
	// the counters of each port's last read.
	ports    *tsdb.DB
	snaps    *infra.SnapshotStore
	counters map[string]portCounter
	moves    []netcheck.Move // the last day's MAC moves (N8)
}

// ErrInfraBusy is a poll asked for while one runs.
var ErrInfraBusy = errors.New("an infrastructure poll runs already")

// ErrInfraNotReady is a discovery whose SNMP profiles cannot be used yet,
// such as a credential without its value.
var ErrInfraNotReady = errors.New("not ready")

// ErrInfraNone is a poll asked for where no discovery applies.
var ErrInfraNone = errors.New("no infrastructure discovery is enabled for this node")

// infraDiscoveries are the enabled discoveries that apply to this node.
func (e *Engine) infraDiscoveries(st *confstore.State) []*model.InfraDiscovery {
	site, node := e.locate(st)
	var out []*model.InfraDiscovery
	for _, o := range st.List(model.KindInfraDiscovery) {
		if !model.AppliesTo(o, site, node) {
			continue
		}
		eff, _, err := model.Effective(o, site, node)
		if err != nil {
			continue
		}
		if d := eff.(*model.InfraDiscovery); d.Enabled {
			out = append(out, d)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// snmpProfiles are a discovery's profiles with their secrets. A v2c
// profile is left out unless the discovery allows SNMPv2c (network
// devices ADR N2).
func (e *Engine) snmpProfiles(st *confstore.State, refs []model.Ref[model.SNMPProfile], allowV2C bool) ([]infra.Profile, error) {
	var out []infra.Profile
	skipped := 0
	for _, r := range refs {
		o, ok := st.Get(model.KindSNMPProfile, r.ID)
		if !ok {
			continue
		}
		p := o.(*model.SNMPProfile)
		if p.Version == "v2c" && !allowV2C {
			skipped++
			continue
		}
		ip := infra.Profile{Name: p.Name, Version: p.Version, Username: p.Username, SecurityLevel: p.SecurityLevel,
			AuthProtocol: p.AuthProtocol, PrivProtocol: p.PrivProtocol, Context: p.Context, Port: p.Port, Retries: p.Retries}
		if p.Timeout != "" {
			ip.Timeout, _ = time.ParseDuration(p.Timeout)
		}
		var err error
		get := func(ref model.Ref[model.Credential]) string {
			if ref.IsZero() || err != nil {
				return ""
			}
			var v string
			if v, err = e.credentialValue(ref.ID); err != nil {
				err = fmt.Errorf("SNMP profile %s: %w", p.Name, err)
			}
			return v
		}
		ip.AuthPassword, ip.PrivPassword, ip.Community = get(p.AuthCredential), get(p.PrivCredential), get(p.Community)
		if err != nil {
			return nil, err
		}
		out = append(out, ip)
	}
	if len(out) == 0 && skipped > 0 {
		return nil, errors.New("its only SNMP profiles are v2c, and SNMPv2c is not allowed here")
	}
	if len(out) == 0 {
		return nil, errors.New("none of its SNMP profiles exists")
	}
	return out, nil
}

// StartInfraPoll polls every discovery that applies here now, as one job.
func (e *Engine) StartInfraPoll(ctx context.Context, actor string) (string, error) {
	if e.conf.store == nil || e.store == nil {
		return "", errors.New("this node keeps no inventory")
	}
	ds := e.infraDiscoveries(e.conf.store.Current())
	if len(ds) == 0 {
		return "", ErrInfraNone
	}
	return e.startInfra(ctx, actor, ds)
}

func (e *Engine) startInfra(ctx context.Context, actor string, ds []*model.InfraDiscovery) (string, error) {
	// Every profile's secrets first: a discovery imported with its
	// credentials gets their values a moment later, and a poll started in
	// between would only fail.
	st := e.conf.store.Current()
	profiles := map[string][]infra.Profile{}
	for _, d := range ds {
		ps, err := e.snmpProfiles(st, d.Profiles, d.AllowV2C)
		if err != nil {
			return "", fmt.Errorf("%w: %s: %v", ErrInfraNotReady, d.Name, err)
		}
		profiles[d.ID] = ps
	}
	e.infra.mu.Lock()
	if e.infra.running != "" {
		e.infra.mu.Unlock()
		return "", ErrInfraBusy
	}
	if e.infra.last == nil {
		e.infra.last = map[string]time.Time{}
	}
	now := time.Now()
	var names []string
	for _, d := range ds {
		e.infra.last[d.ID] = now
		names = append(names, d.Name)
	}
	e.infra.running = "starting"
	e.infra.mu.Unlock()
	e.Audit(actor, "infra_poll", strings.Join(names, ", "), nil)
	j := e.jobs.Start(ctx, jobs.Spec{Kind: "infra", Title: "Infrastructure poll: " + strings.Join(names, ", "), Actor: actor,
		Area: "discovery", Cancellable: true},
		func(ctx context.Context, h *jobs.Handle) (jobs.Result, error) {
			defer func() { e.infra.mu.Lock(); e.infra.running = ""; e.infra.mu.Unlock() }()
			return e.runInfra(ctx, h, ds, profiles)
		})
	e.infra.mu.Lock()
	e.infra.running = j.ID
	e.infra.mu.Unlock()
	return j.ID, nil
}

func (e *Engine) runInfra(ctx context.Context, h *jobs.Handle, ds []*model.InfraDiscovery, byID map[string][]infra.Profile) (jobs.Result, error) {
	bg := context.WithoutCancel(ctx)
	_ = e.store.PruneInfra(bg, time.Now())
	var found []infra.Device
	failed := 0
	for _, d := range ds {
		profiles := byID[d.ID]
		var nets []netip.Prefix
		for _, n := range d.Networks {
			if p, err := netip.ParsePrefix(n); err == nil {
				nets = append(nets, p.Masked())
			}
		}
		c := infra.Crawl{Seeds: d.Seeds, Networks: nets, Profiles: profiles, Follow: d.FollowNeighbors, Max: d.MaxDevices, Known: e.knownDevice(ctx),
			Progress: func(done, total int, addr string) { h.Progress(int64(done), int64(total), "addresses", addr) }}
		res, err := c.Run(ctx)
		if err != nil && ctx.Err() != nil {
			return jobs.Result{}, err
		}
		if d.AllowV2C && d.CheckPublic {
			e.checkPublic(ctx, res.Devices)
		}
		found = append(found, res.Devices...)
		failed += len(res.Failed)
		for addr, why := range res.Failed {
			log.Printf("infra: %s: %s", addr, why)
		}
	}
	if self, err := e.selfDevice(); err == nil {
		found = append(found, self)
	}
	changes := 0
	for _, d := range found {
		if d.PublicCheckedAt.IsZero() {
			// Not checked this time: the last answer stays.
			if old, err := e.store.InfraDevice(bg, d.ID); err == nil && old != nil {
				d.PublicCommunity, d.PublicCheckedAt = old.PublicCommunity, old.PublicCheckedAt
			}
		}
		prev, err := e.store.SaveInfraDevice(bg, d)
		if err != nil {
			return jobs.Result{}, err
		}
		if prev == nil {
			continue
		}
		diff := infra.Diff(*prev, d)
		changes += len(diff)
		if err := e.store.AddInfraChanges(bg, diff); err != nil {
			return jobs.Result{}, err
		}
		for _, c := range diff {
			if c.Severity == "warning" && e.bus != nil {
				e.bus.Publish(events.Event{Kind: events.KindAnomaly, Time: time.Now(), Source: "infra",
					Payload: events.AnomalyPayload{Severity: string(events.SevWarn), Message: c.Name + ": " + c.Detail}})
			}
		}
	}
	all, _ := e.store.InfraDevices(bg)
	m := infra.Build(all)
	sum := fmt.Sprintf("%d %s answered · %d %s · %d %s", len(found)-1, plural(len(found)-1, "device", "devices"),
		len(m.Links), plural(len(m.Links), "link", "links"), changes, plural(changes, "change", "changes"))
	if failed > 0 {
		sum += fmt.Sprintf(" · %d did not answer", failed)
	}
	return jobs.Result{Summary: sum, Link: "#/live/infrastructure"}, nil
}

// infraLoop runs each discovery on its schedule.
func (e *Engine) infraLoop(ctx context.Context) {
	if e.conf.store == nil || e.store == nil {
		return
	}
	e.wg.Add(1)
	go func() {
		defer e.wg.Done()
		tick := time.NewTicker(time.Minute)
		defer tick.Stop()
		notReady := ""
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			}
			var due []*model.InfraDiscovery
			now := time.Now()
			e.infra.mu.Lock()
			for _, d := range e.infraDiscoveries(e.conf.store.Current()) {
				every, err := time.ParseDuration(d.Every)
				if err != nil || every < 5*time.Minute {
					continue
				}
				if now.Sub(e.infra.last[d.ID]) >= every {
					due = append(due, d)
				}
			}
			e.infra.mu.Unlock()
			if len(due) > 0 {
				_, err := e.startInfra(ctx, "schedule:infrastructure", due)
				switch {
				case err == nil, errors.Is(err, ErrInfraBusy):
				case errors.Is(err, ErrInfraNotReady):
					// Not run: it is tried again at the next tick, and said
					// once per cause.
					if msg := err.Error(); msg != notReady {
						log.Printf("infra: waits: %v", err)
						notReady = msg
					}
					continue
				default:
					log.Printf("infra: %v", err)
				}
				notReady = ""
			}
		}
	}()
}

// selfDevice is this node as a device of the map: its interfaces and
// addresses, its neighbour table, and the LLDP neighbours it hears.
func (e *Engine) selfDevice() (infra.Device, error) {
	host, _ := os.Hostname()
	d := infra.Device{ID: strings.ToLower(host), Address: "", Profile: "local", PolledAt: time.Now().UTC(),
		System: infra.System{Name: host, Descr: "Testudo"}}
	ifs, err := net.Interfaces()
	if err != nil {
		return d, err
	}
	byName := map[string]int{}
	for _, i := range ifs {
		p := infra.Port{IfIndex: i.Index, Name: i.Name, MAC: i.HardwareAddr.String(), MTU: i.MTU, Admin: "down", Oper: "down", Type: 6}
		if i.Flags&net.FlagLoopback != 0 {
			p.Type = 24
		}
		if i.Flags&net.FlagUp != 0 {
			p.Admin = "up"
		}
		if i.Flags&net.FlagRunning != 0 {
			p.Oper = "up"
		}
		d.Ports = append(d.Ports, p)
		byName[i.Name] = i.Index
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok && !n.IP.IsLoopback() && !n.IP.IsLinkLocalUnicast() {
				d.Addresses = append(d.Addresses, infra.IfAddress{Address: n.String(), IfIndex: i.Index})
				if d.Address == "" && n.IP.To4() != nil {
					d.Address = n.IP.String()
				}
			}
		}
	}
	if e.netops != nil {
		if ns, err := e.netops.ListNeighbours(); err == nil {
			for _, n := range ns {
				if n.MAC != "" && n.State != "FAILED" && n.State != "INCOMPLETE" {
					d.ARP = append(d.ARP, infra.ARPEntry{IP: n.IP, MAC: strings.ToLower(n.MAC), IfIndex: byName[n.Dev]})
				}
			}
		}
	}
	if e.inventory != nil {
		for _, dev := range e.inventory.Snapshot() {
			if dev.LLDPChassisID == "" {
				continue
			}
			d.Neighbors = append(d.Neighbors, infra.Neighbor{Protocol: "lldp", IfIndex: byName[dev.LLDPLocalIface],
				LocalPort: dev.LLDPLocalIface, ChassisID: infra.NormMAC(dev.LLDPChassisID), PortID: dev.LLDPPortID,
				PortDescr: dev.LLDPPortDesc, SysName: dev.SysName, SysDescr: dev.SysDescr, Caps: dev.LLDPCapabilities,
				Management: dev.LLDPMgmtAddrs})
		}
	}
	return d, nil
}

// InfraMap is the map of every device's newest record.
func (e *Engine) InfraMap(ctx context.Context) (infra.Map, error) {
	if e.store == nil {
		return infra.Map{}, errors.New("this node keeps no inventory")
	}
	all, err := e.store.InfraDevices(ctx)
	if err != nil {
		return infra.Map{}, err
	}
	var set []infra.Override
	if e.conf.store != nil {
		for _, o := range e.conf.store.Current().List(model.KindDeviceClass) {
			c := o.(*model.DeviceClass)
			set = append(set, infra.Override{Match: c.Match, Class: c.Class, Name: c.DisplayName})
		}
	}
	return infra.BuildWith(all, set), nil
}

// InfraDevice is one device's newest record.
func (e *Engine) InfraDevice(ctx context.Context, id string) (*infra.Device, error) {
	if e.store == nil {
		return nil, storage.ErrNoInfraDevice
	}
	return e.store.InfraDevice(ctx, id)
}

// InfraChanges are the changes of the last days, newest first.
func (e *Engine) InfraChanges(ctx context.Context, since time.Time, device string) ([]infra.Change, error) {
	if e.store == nil {
		return nil, nil
	}
	return e.store.InfraChanges(ctx, since, device, 1000)
}

// InfraRunning is the job of the poll in progress, or "".
func (e *Engine) InfraRunning() string {
	e.infra.mu.Lock()
	defer e.infra.mu.Unlock()
	if e.infra.running == "starting" {
		return ""
	}
	return e.infra.running
}

// publicCheckEvery is how often a device is asked with the community
// public, when its discovery opts in.
const publicCheckEvery = 24 * time.Hour

// checkPublic asks each device, at most once a day, for its sysObjectID
// with the community public over SNMPv2c; each question is audited.
func (e *Engine) checkPublic(ctx context.Context, devs []infra.Device) {
	pub := infra.Profile{Name: "public", Version: "v2c", Community: "public", Timeout: 2 * time.Second, Retries: 1}
	for i := range devs {
		d := &devs[i]
		e.infra.mu.Lock()
		if e.infra.public == nil {
			e.infra.public = map[string]time.Time{}
		}
		last := e.infra.public[d.Address]
		due := time.Since(last) >= publicCheckEvery
		if due {
			e.infra.public[d.Address] = time.Now()
		}
		e.infra.mu.Unlock()
		if !due {
			continue
		}
		_, err := infra.Probe(ctx, d.Address, []infra.Profile{pub})
		d.PublicCheckedAt = time.Now().UTC()
		d.PublicCommunity = "closed"
		if err == nil {
			d.PublicCommunity = "open"
		}
		e.Audit("system", "snmp_public_check", d.Address+": "+d.PublicCommunity, nil)
	}
}
