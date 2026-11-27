package infra

import (
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Configuration snapshots (N5 of docs/development/design-system/network-devices/
// adr-network-devices.md): what a device reports of its configuration and
// inventory, canonical so that two reads of an unchanged device are
// equal; kept when it changes and once a day, compared row by row.

// ConfigSnapshot is a device's reported configuration at one moment.
type ConfigSnapshot struct {
	At      time.Time     `json:"at"`
	Device  string        `json:"device"`
	System  System        `json:"system"`
	Chassis Chassis       `json:"chassis"`
	Stack   []StackMember `json:"stack,omitempty"`
	VLANs   []VLAN        `json:"vlans,omitempty"`
	Ports   []PortConfig  `json:"ports"`
	STP     *STPConfig    `json:"stp,omitempty"`
	PoE     []PoEConfig   `json:"poe,omitempty"`
	// Public is the result of the opt-in check for community public.
	Public string `json:"public,omitempty"`
}

// PortConfig is a port's settings, as the device reports them.
type PortConfig struct {
	IfIndex    int    `json:"if_index"`
	Name       string `json:"name"`
	Alias      string `json:"alias,omitempty"`
	Admin      string `json:"admin,omitempty"`
	Mode       string `json:"mode,omitempty"` // access, trunk
	PVID       int    `json:"pvid,omitempty"`
	Untagged   []int  `json:"untagged,omitempty"`
	Tagged     []int  `json:"tagged,omitempty"`
	VoiceVLAN  int    `json:"voice_vlan,omitempty"`
	Edge       bool   `json:"edge,omitempty"`
	BPDUGuard  string `json:"bpdu_guard,omitempty"`
	PoE        string `json:"poe,omitempty"` // enabled, disabled
	Aggregator int    `json:"aggregator,omitempty"`
}

// STPConfig is the bridge's spanning-tree setting.
type STPConfig struct {
	Priority int `json:"priority"`
}

// PoEConfig is a power source's budget.
type PoEConfig struct {
	Group        int `json:"group"`
	PowerW       int `json:"power_w"`
	ThresholdPct int `json:"threshold_pct,omitempty"`
}

// SnapshotOf takes the configuration part of a device (Uptime and
// everything that changes by itself left out).
func SnapshotOf(d Device, at time.Time) ConfigSnapshot {
	s := ConfigSnapshot{At: at.UTC(), Device: d.ID, System: d.System, Chassis: d.Chassis, VLANs: d.VLANs, Public: d.PublicCommunity}
	s.System.Uptime = ""
	for _, m := range d.Stack {
		m.Role = "" // a stack's roles move by themselves on a reload
		s.Stack = append(s.Stack, m)
	}
	for _, p := range d.Ports {
		pc := PortConfig{IfIndex: p.IfIndex, Name: p.Name, Alias: p.Alias, Admin: p.Admin, PVID: p.PVID, Untagged: p.Untagged,
			Tagged: p.Tagged, VoiceVLAN: p.VoiceVLAN, Edge: p.STPEdge, BPDUGuard: p.BPDUGuard, Aggregator: p.Aggregator}
		switch {
		case len(p.Tagged) > 0:
			pc.Mode = "trunk"
		case p.PVID > 0:
			pc.Mode = "access"
		}
		if p.PoE != nil {
			pc.PoE = map[bool]string{true: "enabled", false: "disabled"}[p.PoE.Enabled]
		}
		s.Ports = append(s.Ports, pc)
	}
	sort.Slice(s.Ports, func(i, j int) bool { return s.Ports[i].IfIndex < s.Ports[j].IfIndex })
	if d.STP != nil {
		s.STP = &STPConfig{Priority: d.STP.Priority}
	}
	for _, b := range d.PoE {
		s.PoE = append(s.PoE, PoEConfig{Group: b.Group, PowerW: b.PowerW, ThresholdPct: b.ThresholdPct})
	}
	return s
}

// Hash says whether two snapshots hold the same configuration.
func (s ConfigSnapshot) Hash() string {
	s.At = time.Time{}
	b, _ := json.Marshal(s)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// DiffRow is one setting that differs between two snapshots.
type DiffRow struct {
	Path   string `json:"path"` // "Gi1/0/14 · access VLAN"
	Before string `json:"before"`
	After  string `json:"after"`
	// Port is the port the setting belongs to (0 for the device).
	Port int `json:"port,omitempty"`
}

type flatRow struct {
	key, path, value string
	port             int
}

func ints(v []int) string {
	if len(v) == 0 {
		return ""
	}
	parts := make([]string, len(v))
	for i, n := range v {
		parts[i] = strconv.Itoa(n)
	}
	return strings.Join(parts, ", ")
}

// flatten lists a snapshot's settings by a stable key, with the words a
// person reads.
func (s ConfigSnapshot) flatten() []flatRow {
	var out []flatRow
	add := func(key, path, value string, port int) {
		out = append(out, flatRow{key, path, value, port})
	}
	add("sys.name", "System · name", s.System.Name, 0)
	add("sys.location", "System · location", s.System.Location, 0)
	add("sys.contact", "System · contact", s.System.Contact, 0)
	add("sys.descr", "System · description", firstLine(s.System.Descr), 0)
	add("chassis.model", "Model", s.Chassis.Model, 0)
	add("chassis.serial", "Serial number", s.Chassis.Serial, 0)
	add("chassis.firmware", "Firmware", firstNonEmpty(s.Chassis.Software, s.Chassis.Firmware), 0)
	for _, m := range s.Stack {
		n := strconv.Itoa(m.Number)
		add("stack."+n, "Stack member "+n, strings.TrimSpace(m.Model+" "+m.Serial), 0)
	}
	for _, v := range s.VLANs {
		id := strconv.Itoa(v.ID)
		add("vlan."+id, "VLAN "+id, firstNonEmpty(v.Name, "defined"), 0)
	}
	for _, p := range s.Ports {
		k, n := "port."+strconv.Itoa(p.IfIndex)+".", p.Name+" · "
		add(k+"alias", n+"description", p.Alias, p.IfIndex)
		add(k+"admin", n+"admin state", p.Admin, p.IfIndex)
		add(k+"mode", n+"mode", p.Mode, p.IfIndex)
		if p.Mode == "access" {
			add(k+"vlan", n+"access VLAN", strconv.Itoa(p.PVID), p.IfIndex)
		} else if p.PVID > 0 {
			add(k+"vlan", n+"native VLAN", strconv.Itoa(p.PVID), p.IfIndex)
		}
		add(k+"tagged", n+"tagged VLANs", ints(p.Tagged), p.IfIndex)
		if p.VoiceVLAN > 0 {
			add(k+"voice", n+"voice VLAN", strconv.Itoa(p.VoiceVLAN), p.IfIndex)
		}
		add(k+"edge", n+"edge port", map[bool]string{true: "yes", false: ""}[p.Edge], p.IfIndex)
		add(k+"bpdu", n+"BPDU guard", p.BPDUGuard, p.IfIndex)
		add(k+"poe", n+"PoE", p.PoE, p.IfIndex)
		if p.Aggregator > 0 {
			add(k+"lag", n+"LAG", strconv.Itoa(p.Aggregator), p.IfIndex)
		}
	}
	if s.STP != nil {
		add("stp.priority", "Spanning tree · priority", strconv.Itoa(s.STP.Priority), 0)
	}
	for _, b := range s.PoE {
		g := strconv.Itoa(b.Group)
		add("poe."+g, "PoE budget "+g, fmt.Sprintf("%d W", b.PowerW), 0)
	}
	add("public", "SNMPv2c community public", s.Public, 0)
	return out
}

func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}
	return ""
}

// DiffConfig lists what differs from a to b, in a's order then b's new
// rows.
func DiffConfig(a, b ConfigSnapshot) []DiffRow {
	af, bf := a.flatten(), b.flatten()
	bv := map[string]flatRow{}
	for _, r := range bf {
		bv[r.key] = r
	}
	seen := map[string]bool{}
	var out []DiffRow
	for _, r := range af {
		seen[r.key] = true
		n, ok := bv[r.key]
		if !ok {
			if r.value != "" {
				out = append(out, DiffRow{Path: r.path, Before: r.value, Port: r.port})
			}
			continue
		}
		if n.value != r.value {
			out = append(out, DiffRow{Path: n.path, Before: r.value, After: n.value, Port: n.port})
		}
	}
	for _, r := range bf {
		if !seen[r.key] && r.value != "" {
			out = append(out, DiffRow{Path: r.path, After: r.value, Port: r.port})
		}
	}
	return out
}

// SnapshotStore keeps snapshots per device as gzip JSON files.
type SnapshotStore struct {
	Dir       string
	Retention time.Duration // 90 days when zero
}

// ErrNoSnapshot is a device without a snapshot (or not at that time).
var ErrNoSnapshot = errors.New("no snapshot")

func (st SnapshotStore) dir(device string) string {
	return filepath.Join(st.Dir, safeName(device))
}

// safeName makes a device id a directory name.
func safeName(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '.' {
			return r
		}
		return '_'
	}, s)
}

// Times lists a device's snapshots, oldest first.
func (st SnapshotStore) Times(device string) ([]time.Time, error) {
	ents, err := os.ReadDir(st.dir(device))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []time.Time
	for _, e := range ents {
		n, ok := strings.CutSuffix(e.Name(), ".json.gz")
		if !ok {
			continue
		}
		if sec, err := strconv.ParseInt(n, 10, 64); err == nil {
			out = append(out, time.Unix(sec, 0).UTC())
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Before(out[j]) })
	return out, nil
}

// Load reads a device's snapshot taken at t.
func (st SnapshotStore) Load(device string, t time.Time) (ConfigSnapshot, error) {
	f, err := os.Open(filepath.Join(st.dir(device), strconv.FormatInt(t.Unix(), 10)+".json.gz"))
	if errors.Is(err, os.ErrNotExist) {
		return ConfigSnapshot{}, ErrNoSnapshot
	}
	if err != nil {
		return ConfigSnapshot{}, err
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return ConfigSnapshot{}, err
	}
	defer zr.Close()
	var s ConfigSnapshot
	return s, json.NewDecoder(zr).Decode(&s)
}

// Latest is a device's newest snapshot.
func (st SnapshotStore) Latest(device string) (ConfigSnapshot, error) {
	ts, err := st.Times(device)
	if err != nil {
		return ConfigSnapshot{}, err
	}
	if len(ts) == 0 {
		return ConfigSnapshot{}, ErrNoSnapshot
	}
	return st.Load(device, ts[len(ts)-1])
}

// Keep stores s when the device's configuration changed since its newest
// snapshot, or that one is a day old; it answers what changed (nil for
// a first or a daily snapshot) and whether s was stored.
func (st SnapshotStore) Keep(s ConfigSnapshot) ([]DiffRow, bool, error) {
	prev, err := st.Latest(s.Device)
	first := errors.Is(err, ErrNoSnapshot)
	if err != nil && !first {
		return nil, false, err
	}
	var rows []DiffRow
	switch {
	case first:
	case prev.Hash() != s.Hash():
		rows = DiffConfig(prev, s)
	case s.At.Sub(prev.At) < 24*time.Hour:
		return nil, false, nil
	}
	if err := st.write(s); err != nil {
		return nil, false, err
	}
	return rows, true, st.prune(s.Device, s.At)
}

func (st SnapshotStore) write(s ConfigSnapshot) error {
	dir := st.dir(s.Device)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	path := filepath.Join(dir, strconv.FormatInt(s.At.Unix(), 10)+".json.gz")
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o640)
	if err != nil {
		return err
	}
	zw := gzip.NewWriter(f)
	err = json.NewEncoder(zw).Encode(s)
	if cerr := zw.Close(); err == nil {
		err = cerr
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, path)
}

func (st SnapshotStore) prune(device string, now time.Time) error {
	keep := st.Retention
	if keep <= 0 {
		keep = 90 * 24 * time.Hour
	}
	ts, err := st.Times(device)
	if err != nil {
		return err
	}
	for _, t := range ts[:max(0, len(ts)-1)] { // the newest always stays
		if now.Sub(t) > keep {
			os.Remove(filepath.Join(st.dir(device), strconv.FormatInt(t.Unix(), 10)+".json.gz"))
		}
	}
	return nil
}
