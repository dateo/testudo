package engine

import (
	"context"
	"fmt"
	"log"
	"net/netip"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/noahzmr/testudo/internal/events"
	"github.com/noahzmr/testudo/internal/infra"
	"github.com/noahzmr/testudo/internal/logstore"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/netcheck"
	"github.com/noahzmr/testudo/internal/storage"
	"github.com/noahzmr/testudo/internal/tsdb"
)

// The collection scheduler (network devices ADR N3): every device a crawl
// found is read by section on the section's interval (state every minute,
// addresses every 5, configuration every 15, inventory every 60), one
// session per device, eight devices at once, 20 requests a second each,
// backing off from a device that does not answer. Only devices inside a
// discovery's networks are read, with a profile of that discovery (and
// v2c only where it is allowed). A crawl still finds new devices on the
// discovery's schedule, and takes the scheduler's records of those it
// knows instead of asking them again.

// infraSchedule starts the scheduler and opens what keeps its reads
// (network devices ADR N5): per-port traffic, configuration snapshots.
func (e *Engine) infraSchedule(ctx context.Context) {
	if e.conf.store == nil || e.store == nil {
		return
	}
	if dir := e.cfg.StorageDir; dir != "" {
		ports, err := tsdb.Open(tsdb.Options{Dir: filepath.Join(dir, "netdev", "ports"), MaxSeries: portSeries, Tiers: portTiers})
		if err != nil {
			log.Printf("infra: port traffic: %v", err)
		}
		e.infra.mu.Lock()
		e.infra.ports = ports
		e.infra.snaps = &infra.SnapshotStore{Dir: filepath.Join(dir, "netdev", "snapshots")}
		e.infra.counters = map[string]portCounter{}
		e.infra.mu.Unlock()
	}
	s := &infra.Scheduler{Dial: infra.Dial, Workers: 8, OnRead: e.onInfraRead}
	e.infra.mu.Lock()
	e.infra.sched = s
	e.infra.mu.Unlock()
	var cached []infra.Target
	var at time.Time
	targets := func() []infra.Target {
		if cached == nil || time.Since(at) >= time.Minute {
			cached, at = e.infraTargets(ctx), time.Now()
		}
		return cached
	}
	e.wg.Add(1)
	go func() {
		defer e.wg.Done()
		s.Run(ctx, 10*time.Second, targets)
	}()
}

// infraTargets are the stored devices that a discovery applying here may
// ask, each with the profile it answered.
func (e *Engine) infraTargets(ctx context.Context) []infra.Target {
	st := e.conf.store.Current()
	type scope struct {
		nets     []netip.Prefix
		profiles []infra.Profile
	}
	var scopes []scope
	for _, d := range e.infraDiscoveries(st) {
		ps, err := e.snmpProfiles(st, d.Profiles, d.AllowV2C)
		if err != nil {
			continue
		}
		var nets []netip.Prefix
		for _, n := range d.Networks {
			if p, err := netip.ParsePrefix(n); err == nil {
				nets = append(nets, p.Masked())
			}
		}
		if len(nets) == 0 {
			_, nets, _ = infra.Expand(d.Seeds)
		}
		scopes = append(scopes, scope{nets, ps})
	}
	devs, err := e.store.InfraDevices(ctx)
	if err != nil {
		return nil
	}
	var out []infra.Target
	// Adopted devices first (N6): read wherever they are, with their own
	// profile and intervals, by the node of their site.
	adopted := map[string]bool{}
	site, _ := e.locate(st)
	for _, o := range st.List(model.KindNetworkDevice) {
		nd := o.(*model.NetworkDevice)
		if nd.Site.ID != "" && nd.Site.ID != site {
			continue
		}
		ps, err := e.snmpProfiles(st, []model.Ref[model.SNMPProfile]{nd.Profile}, nd.AllowV2C)
		if err != nil {
			continue
		}
		id := nd.Match
		for _, d := range devs {
			if d.ID == nd.Match || d.Address == nd.Match || d.Address == nd.Address {
				id = d.ID
				break
			}
		}
		every := map[string]time.Duration{}
		if d, err := time.ParseDuration(nd.StateEvery); err == nil && d >= 30*time.Second {
			every[infra.SectionState] = d
		}
		if d, err := time.ParseDuration(nd.ConfigEvery); err == nil && d >= time.Minute {
			every[infra.SectionConfig] = d
		}
		adopted[id] = true
		out = append(out, infra.Target{ID: id, Address: nd.Address, Profile: ps[0], Every: every, Adapter: nd.Adapter})
	}
	for _, d := range devs {
		if adopted[d.ID] {
			continue
		}
		addr, err := netip.ParseAddr(d.Address)
		if err != nil {
			continue // Testudo itself: read from the node, not over SNMP
		}
		for _, sc := range scopes {
			inside := slices.ContainsFunc(sc.nets, func(n netip.Prefix) bool { return n.Contains(addr) })
			i := slices.IndexFunc(sc.profiles, func(p infra.Profile) bool { return p.Name == d.Profile })
			if inside && i >= 0 {
				out = append(out, infra.Target{ID: d.ID, Address: d.Address, Profile: sc.profiles[i]})
				break
			}
		}
	}
	return out
}

// onInfraRead keeps a read: the record, its changes, a warning for a
// change on a port with a neighbour and for a device that stopped
// answering.
func (e *Engine) onInfraRead(t infra.Target, d infra.Device, sections []string, err error, h infra.Health) {
	ctx := context.Background()
	if err != nil {
		if h.Misses == 3 && e.bus != nil {
			e.bus.Publish(events.Event{Kind: events.KindAnomaly, Time: time.Now(), Source: "infra",
				Payload: events.AnomalyPayload{Severity: string(events.SevWarn), Message: t.Address + " stopped answering SNMP: " + h.LastError}})
		}
		return
	}
	if old, err := e.store.InfraDevice(ctx, d.ID); err == nil && old != nil && d.PublicCheckedAt.IsZero() {
		d.PublicCommunity, d.PublicCheckedAt = old.PublicCommunity, old.PublicCheckedAt
	}
	prev, err := e.store.SaveInfraDevice(ctx, d)
	if err != nil {
		log.Printf("infra: %s: %v", t.Address, err)
		return
	}
	now := time.Now()
	name := firstNonEmpty(d.System.Name, d.Address, d.ID)
	if slices.Contains(sections, infra.SectionState) {
		e.recordPortTraffic(d, now)
	}
	if slices.Contains(sections, infra.SectionConfig) || slices.Contains(sections, infra.SectionInventory) {
		e.keepSnapshot(d, name, now)
	}
	if slices.Contains(sections, infra.SectionConfig) {
		e.nacPolled() // ports and VLANs: zone scopes
	}
	if slices.Contains(sections, infra.SectionAddresses) {
		moves, err := e.store.SeeMACs(ctx, d.ID, d.FDB, now)
		if err != nil {
			log.Printf("infra: %s: MACs: %v", t.Address, err)
		}
		var nm []netcheck.Move
		for _, m := range moves {
			from, to := portName(d, m.FromPort), portName(d, m.ToPort)
			e.netdevLog(name, "MAC moved", fmt.Sprintf("%s in VLAN %d: %s › %s", m.MAC, m.VLAN, from, to), "info")
			nm = append(nm, netcheck.Move{Device: d.ID, MAC: m.MAC, From: from, To: to, VLAN: m.VLAN, At: now})
		}
		e.noteMoves(nm, now)
	}
	if prev == nil {
		return
	}
	diff := infra.Diff(*prev, d)
	if err := e.store.AddInfraChanges(ctx, diff); err != nil {
		log.Printf("infra: %s: %v", t.Address, err)
	}
	for _, c := range diff {
		e.netdevLog(name, changeWords[c.Kind], c.Detail, c.Severity)
		if c.Severity == "warning" && e.bus != nil {
			e.bus.Publish(events.Event{Kind: events.KindAnomaly, Time: time.Now(), Source: "infra",
				Payload: events.AnomalyPayload{Severity: string(events.SevWarn), Message: c.Name + ": " + c.Detail}})
		}
	}
}

// changeWords name a change's kind in the log.
var changeWords = map[string]string{"port": "Link", "vlan": "VLAN", "neighbor": "Neighbour", "mac": "MAC moved"}

// netdevLog writes a line to Logs › Network devices.
func (e *Engine) netdevLog(device, what, detail, severity string) {
	if e.logs == nil {
		return
	}
	if what == "" {
		what = "Change"
	}
	e.logs.Add(logstore.Record{Time: time.Now(), Category: "netdev", Source: device, Action: what, Message: detail, Severity: severity})
}

// portName is a port's name on a device, else its number.
func portName(d infra.Device, ifIndex int) string {
	if p := d.Port(ifIndex); p != nil && p.Name != "" {
		return p.Name
	}
	return "port " + strconv.Itoa(ifIndex)
}

// Port traffic (N5): in and out per port, 5-minute points for 7 days and
// hourly for 90 days, at most portSeries series.
var portTiers = []tsdb.Tier{{Name: "5m", Step: 5 * time.Minute, Slots: 7 * 24 * 12}, {Name: "1h", Step: time.Hour, Slots: 90 * 24}}

const portSeries = 10000

// portSample is a port's counters at a read.
type portSample struct {
	in, out, inPkts, outPkts, errs uint64
	at                             time.Time
}

// portCounter is a port's last read, and one about errorWindow older for
// the error rate (N8).
type portCounter struct {
	portSample
	old portSample
}

// recordPortTraffic turns two reads' counters into bit rates per port.
func (e *Engine) recordPortTraffic(d infra.Device, now time.Time) {
	e.infra.mu.Lock()
	defer e.infra.mu.Unlock()
	if e.infra.ports == nil {
		return
	}
	var samples []tsdb.Sample
	for _, p := range d.Ports {
		if p.Position == nil && p.Type != 161 { // front ports and LAGs
			continue
		}
		k := d.ID + "|" + strconv.Itoa(p.IfIndex)
		was, ok := e.infra.counters[k]
		cur := portSample{p.InOctets, p.OutOctets, p.InPackets, p.OutPackets, p.InErrors + p.OutErrors + p.FCSErrors, now}
		next := portCounter{portSample: cur, old: was.old}
		switch {
		case !ok || cur.errs < was.old.errs || cur.inPkts < was.old.inPkts:
			next.old = cur // new, or the counters started again
		case now.Sub(was.old.at) > 2*errorWindow:
			next.old = was.portSample
		}
		e.infra.counters[k] = next
		dt := now.Sub(was.at).Seconds()
		// A counter that went back (a reload, a 32-bit wrap) gives no rate.
		if !ok || dt < 1 || p.InOctets < was.in || p.OutOctets < was.out {
			continue
		}
		lb := tsdb.Labels{"device": d.ID, "port": strconv.Itoa(p.IfIndex)}
		samples = append(samples,
			tsdb.Sample{Name: "port_in_bps", Labels: lb, Value: float64(p.InOctets-was.in) * 8 / dt},
			tsdb.Sample{Name: "port_out_bps", Labels: lb, Value: float64(p.OutOctets-was.out) * 8 / dt})
	}
	if len(samples) > 0 {
		if err := e.infra.ports.Record(now, samples...); err != nil {
			log.Printf("infra: port traffic: %v", err)
		}
	}
}

// keepSnapshot keeps the configuration when it changed (or daily) and
// logs every setting that changed.
func (e *Engine) keepSnapshot(d infra.Device, name string, now time.Time) {
	e.infra.mu.Lock()
	snaps := e.infra.snaps
	e.infra.mu.Unlock()
	if snaps == nil {
		return
	}
	rows, _, err := snaps.Keep(infra.SnapshotOf(d, now))
	if err != nil {
		log.Printf("infra: %s: snapshot: %v", name, err)
		return
	}
	for _, r := range rows {
		e.netdevLog(name, "Configuration", fmt.Sprintf("%s: %s › %s", r.Path, orDash(r.Before), orDash(r.After)), "info")
	}
}

func orDash(s string) string {
	if s == "" {
		return "–"
	}
	return s
}

// InfraPorts is the store of port traffic, or nil.
func (e *Engine) InfraPorts() *tsdb.DB {
	e.infra.mu.Lock()
	defer e.infra.mu.Unlock()
	return e.infra.ports
}

// InfraSnapshots is the store of configuration snapshots, or nil.
func (e *Engine) InfraSnapshots() *infra.SnapshotStore {
	e.infra.mu.Lock()
	defer e.infra.mu.Unlock()
	return e.infra.snaps
}

// InfraMACs lists the MACs a device learned (or where a MAC was seen).
func (e *Engine) InfraMACs(ctx context.Context, device, mac string) ([]storage.MACSeen, error) {
	if e.store == nil {
		return nil, nil
	}
	return e.store.MACs(ctx, device, mac)
}

// InfraReadNow reads every section of a known device at once. False when
// the scheduler does not read that device.
func (e *Engine) InfraReadNow(id string) bool {
	e.infra.mu.Lock()
	s := e.infra.sched
	e.infra.mu.Unlock()
	if s == nil || !s.ReadNow(id) {
		return false
	}
	s.Step(context.Background())
	return true
}

// InfraHealth is how reading a device goes, when the scheduler reads it.
func (e *Engine) InfraHealth(id string) (infra.Health, bool) {
	e.infra.mu.Lock()
	s := e.infra.sched
	e.infra.mu.Unlock()
	if s == nil {
		return infra.Health{}, false
	}
	return s.Health(id)
}

// knownDevice answers the crawl with the stored record of a device the
// scheduler reads, so the crawl does not ask it again.
func (e *Engine) knownDevice(ctx context.Context) func(string) (infra.Device, bool) {
	e.infra.mu.Lock()
	s := e.infra.sched
	e.infra.mu.Unlock()
	if s == nil {
		return nil
	}
	devs, err := e.store.InfraDevices(ctx)
	if err != nil {
		return nil
	}
	byAddr := map[string]infra.Device{}
	for _, d := range devs {
		if _, ok := s.Health(d.ID); ok {
			byAddr[d.Address] = d
		}
	}
	return func(addr string) (infra.Device, bool) {
		d, ok := byAddr[addr]
		return d, ok
	}
}

// InfraDevices are the newest records of every device (Testudo itself
// among them, with the profile "local").
func (e *Engine) InfraDevices(ctx context.Context) ([]infra.Device, error) {
	if e.store == nil {
		return nil, nil
	}
	return e.store.InfraDevices(ctx)
}
