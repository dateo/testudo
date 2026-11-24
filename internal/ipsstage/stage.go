// Package ipsstage applies the model's IPS policy: Suricata runs with a
// configuration rendered from it, the rule sources' rules as the policy
// changes them, and datasets of the threat domains the intelligence
// records list. A change of rules or domains is loaded over Suricata's
// command socket, without a restart.
package ipsstage

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/ips"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/netops"
)

// Runner is the privileged side. *netops.Writer implements it.
type Runner interface {
	DaemonControl(req netops.DaemonRequest) error
	DaemonState(name, runDir string) (string, error)
}

// Stage implements confapply.Stage.
type Stage struct {
	Runner Runner
	Locate func(*confstore.State) (siteID, nodeID string)
	// Dir holds everything of Suricata's: configuration, rules, datasets,
	// its socket and its events.
	Dir string
	// Rules returns the file with a rule source's rules, when the node has
	// them.
	Rules func(sourceID string) (string, bool)
	// Domains returns the domains the intelligence records list in a
	// threat category.
	Domains func(category string) []string
	// Elements returns the content of the run-time aliases, by alias ID,
	// for the application rules' address sets.
	Elements func() map[string][]string
	// Wait is how long Apply waits for the command socket; 0 is 2 minutes.
	Wait time.Duration

	mu      sync.Mutex
	applied *artifact
	loaded  map[string][]string // the datasets Suricata holds, by category
}

func (s *Stage) Name() string { return "ips" }

type artifact struct {
	Enabled bool       `json:"enabled"`
	Config  ips.Config `json:"config"`
	Sources []string   `json:"sources,omitempty"`
	Drop    []string   `json:"drop,omitempty"`
	Disable []string   `json:"disable,omitempty"`
	Enable  []string   `json:"enable,omitempty"`
	// Apps are the application rules that apply to the node; AppSets the
	// address sets of their sides with run-time aliases, whose content is
	// read when the files are written.
	Apps    []ips.AppRule    `json:"apps,omitempty"`
	AppSets []ips.AddressSet `json:"app_sets,omitempty"`
}

func (a artifact) policy() (ips.Policy, error) {
	p := ips.Policy{IPS: a.Config.IPS}
	var errs []error
	for _, list := range []struct {
		in  []string
		out *[]ips.Selector
	}{{a.Drop, &p.Drop}, {a.Disable, &p.Disabled}, {a.Enable, &p.Enable}} {
		for _, v := range list.in {
			sel, err := ips.ParseSelector(v)
			if err != nil {
				errs = append(errs, err)
				continue
			}
			*list.out = append(*list.out, sel)
		}
	}
	return p, errors.Join(errs...)
}

// Render picks the node's IPS policy.
func (s *Stage) Render(st *confstore.State) ([]byte, error) {
	var site, node string
	if s.Locate != nil {
		site, node = s.Locate(st)
	}
	var pol *model.IPSPolicy
	for _, o := range st.List(model.KindIPSPolicy) {
		if !model.AppliesTo(o, site, node) {
			continue
		}
		eff, _, err := model.Effective(o, site, node)
		if err != nil {
			return nil, err
		}
		if p := eff.(*model.IPSPolicy); p.Enabled && (pol == nil || scopeRank(string(p.Scope)) > scopeRank(string(pol.Scope))) {
			pol = p
		}
	}
	a := artifact{}
	if pol != nil {
		a.Enabled = true
		a.Config = ips.Config{IPS: pol.Mode == "ips", Queue: pol.Queue, Threads: max(pol.Threads, 1), FailOpen: !pol.FailClosed,
			HomeNet: pol.HomeNets, Categories: sortedUnique(pol.ThreatCategories), RunDir: s.Dir, LogDir: s.Dir}
		if !a.Config.IPS {
			a.Config.Interfaces = zoneDevices(st, pol.Zones, site, node)
			if len(a.Config.Interfaces) == 0 {
				return nil, fmt.Errorf("ips policy %s: its zones have no interface on this node", pol.Name)
			}
		}
		for _, r := range pol.RuleSources {
			a.Sources = append(a.Sources, r.ID)
		}
		a.Drop, a.Disable, a.Enable = pol.Drop, pol.Disable, pol.Enable
		if _, err := a.policy(); err != nil {
			return nil, fmt.Errorf("ips policy %s: %w", pol.Name, err)
		}
		apps, sets, err := appRules(st, site, node)
		if err != nil {
			return nil, err
		}
		a.Apps, a.AppSets, a.Config.Reputation = apps, sets, len(sets) > 0
		if _, err := ips.AppRulesText(apps, a.Config.IPS); err != nil {
			return nil, err
		}
	}
	return json.MarshalIndent(a, "", " ")
}

func scopeRank(s string) int {
	switch {
	case strings.HasPrefix(s, "node:"):
		return 2
	case strings.HasPrefix(s, "site:"):
		return 1
	}
	return 0
}

func sortedUnique(in []string) []string {
	out := slices.Clone(in)
	sort.Strings(out)
	return slices.Compact(out)
}

// zoneDevices are the node's devices in the zones.
func zoneDevices(st *confstore.State, zones []model.Ref[model.Zone], site, node string) []string {
	want := map[string]bool{}
	for _, z := range zones {
		want[z.ID] = true
	}
	var out []string
	for _, o := range st.List(model.KindInterface) {
		if !model.AppliesTo(o, site, node) {
			continue
		}
		if i := o.(*model.Interface); i.Enabled && want[i.Zone.ID] {
			out = append(out, i.Device)
		}
	}
	return sortedUnique(out)
}

func decode(raw []byte) (artifact, error) {
	var a artifact
	err := json.Unmarshal(raw, &a)
	return a, err
}

// files writes everything Suricata reads for a into dir, and reports
// which of them changed.
// rendered is every file of a's configuration for dir, by path; ruleFiles
// are those whose change Suricata takes with a rule reload. Datasets are
// loaded entry by entry (reload).
func (s *Stage) rendered(a artifact, dir string) (files map[string][]byte, confFile string, ruleFiles []string, err error) {
	files = map[string][]byte{}
	c := a.Config
	c.RunDir, c.LogDir = dir, dir
	confFile = filepath.Join(dir, ips.ConfFile)
	files[confFile] = []byte(c.YAML())
	pol, err := a.policy()
	if err != nil {
		return nil, "", nil, err
	}
	var buf bytes.Buffer
	buf.WriteString("# Written by testudo from the rule sources; changes are overwritten.\n")
	for _, id := range a.Sources {
		path, ok := "", false
		if s.Rules != nil {
			path, ok = s.Rules(id)
		}
		if !ok {
			continue // not fetched yet
		}
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		_, err = pol.Apply(f, &buf)
		f.Close()
		if err != nil {
			return nil, "", nil, err
		}
	}
	rules := map[string][]byte{
		filepath.Join(dir, ips.RulesFile):  buf.Bytes(),
		filepath.Join(dir, ips.IntelRules): []byte(ips.IntelRulesText(c.Categories, c.IPS)),
	}
	apps, err := ips.AppRulesText(a.Apps, c.IPS)
	if err != nil {
		return nil, "", nil, err
	}
	rules[filepath.Join(dir, ips.AppsFile)] = []byte(apps)
	if len(a.AppSets) > 0 {
		var content map[string][]string
		if s.Elements != nil {
			content = s.Elements()
		}
		rules[filepath.Join(dir, ips.CategoriesFile)] = []byte(ips.CategoriesText(a.AppSets))
		// The reputation is loaded again with the rules.
		rules[filepath.Join(dir, ips.ReputationFile)] = []byte(ips.ReputationText(a.AppSets, content))
	}
	for path, b := range rules {
		files[path] = b
		ruleFiles = append(ruleFiles, path)
	}
	for _, cat := range c.Categories {
		files[c.DatasetFile(cat)] = []byte(ips.DatasetText(s.domains(cat)))
	}
	return files, confFile, ruleFiles, nil
}

// files writes a's configuration into dir and reports whether Suricata's
// configuration and its rules changed.
func (s *Stage) files(a artifact, dir string) (conf, rules bool, err error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return false, false, err
	}
	all, confFile, ruleFiles, err := s.rendered(a, dir)
	if err != nil {
		return false, false, err
	}
	for path, b := range all {
		changed, err := writeIfChanged(path, b)
		if err != nil {
			return conf, rules, err
		}
		switch {
		case !changed:
		case path == confFile:
			conf = true
		case slices.Contains(ruleFiles, path):
			rules = true
		}
	}
	return conf, rules, nil
}

// unchanged reports whether a's configuration is the one in the stage's
// directory, which a running Suricata was started with or reloaded to.
func (s *Stage) unchanged(a artifact) bool {
	all, _, _, err := s.rendered(a, s.Dir)
	if err != nil {
		return false
	}
	for path, b := range all {
		old, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(old, b) {
			return false
		}
	}
	return true
}

func (s *Stage) domains(cat string) []string {
	if s.Domains == nil {
		return nil
	}
	return s.Domains(cat)
}

func writeIfChanged(path string, body []byte) (bool, error) {
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, body) {
		return false, nil
	}
	if err := os.WriteFile(path+".tmp", body, 0o600); err != nil {
		return false, err
	}
	return true, os.Rename(path+".tmp", path)
}

// Check makes sure Suricata is installed and takes the configuration with
// its rules.
func (s *Stage) Check(ctx context.Context, raw []byte) error {
	a, err := decode(raw)
	if err != nil || !a.Enabled {
		return err
	}
	if s.Runner == nil {
		return errors.New("the IPS is not available on this node (no network privileges)")
	}
	st, err := s.Runner.DaemonState("suricata", s.Dir)
	if err != nil || st == "missing" {
		return fmt.Errorf("the IPS needs Suricata, which is not installed (%v)", err)
	}
	// What runs already was checked when it was applied. With a full rule
	// set "suricata -T" takes as long as a start (some 100 seconds on a
	// small node) next to the running one: every change of the model, a
	// host or a user, waited for it on every member.
	if st == "running" && s.unchanged(a) {
		return nil
	}
	tmp, err := os.MkdirTemp("", "testudo-ips-check-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if _, _, err := s.files(a, tmp); err != nil {
		return err
	}
	cctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	out, err := exec.CommandContext(cctx, suricataBin(), "-T", "-c", filepath.Join(tmp, ips.ConfFile)).CombinedOutput()
	if err != nil {
		return fmt.Errorf("Suricata refuses the configuration: %s", lastLines(string(out), 6))
	}
	return nil
}

func suricataBin() string {
	for _, p := range []string{"/usr/bin/suricata", "/usr/sbin/suricata"} {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return "suricata"
}

func lastLines(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

func (s *Stage) request(a artifact, mode netops.DaemonMode) netops.DaemonRequest {
	r := netops.DaemonRequest{Name: "suricata", Mode: mode, ConfigFile: filepath.Join(s.Dir, ips.ConfFile), RunDir: s.Dir,
		LogFile: filepath.Join(s.Dir, "suricata.log")}
	if a.Config.IPS {
		for q := a.Config.Queue; q < a.Config.Queue+max(a.Config.Threads, 1); q++ {
			r.Options = append(r.Options, "queue:"+strconv.Itoa(q))
		}
	} else {
		r.Options = []string{"ids"}
	}
	return r
}

// Apply runs Suricata as the policy says, or stops it.
func (s *Stage) Apply(ctx context.Context, raw []byte) error {
	a, err := decode(raw)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.applyLocked(ctx, a)
}

func (s *Stage) applyLocked(ctx context.Context, a artifact) error {
	if !a.Enabled {
		if s.Runner != nil && s.applied != nil && s.applied.Enabled {
			if err := s.Runner.DaemonControl(netops.DaemonRequest{Name: "suricata", Mode: netops.DaemonStop, RunDir: s.Dir}); err != nil {
				return err
			}
		}
		s.applied, s.loaded = &a, nil
		return nil
	}
	if s.Runner == nil {
		return errors.New("the IPS is not available on this node (no network privileges)")
	}
	prev := s.applied
	if prev == nil {
		// Suricata may have run on while Testudo restarted (its own unit):
		// it holds the datasets its files had before this apply.
		s.loaded = s.onDisk(a)
	}
	confChanged, rulesChanged, err := s.files(a, s.Dir)
	if err != nil {
		return err
	}
	// A running Suricata with the same configuration is kept; the runner
	// restarts it when its command line changed.
	mode := netops.DaemonEnsure
	if confChanged || prev != nil && !slices.Equal(s.request(*prev, "").Options, s.request(a, "").Options) {
		mode = netops.DaemonRestart
	}
	if st, _ := s.Runner.DaemonState("suricata", s.Dir); st != "running" {
		mode = netops.DaemonRestart
	}
	if err := s.Runner.DaemonControl(s.request(a, mode)); err != nil {
		return err
	}
	s.applied = &a
	if mode == netops.DaemonRestart {
		// Started with the files as they are now.
		s.loaded = s.current(a)
		return nil
	}
	return s.reload(ctx, a, rulesChanged)
}

// current is what the dataset files hold.
func (s *Stage) current(a artifact) map[string][]string {
	out := map[string][]string{}
	for _, cat := range a.Config.Categories {
		out[cat] = sortedUnique(s.domains(cat))
	}
	return out
}

// onDisk is what the dataset files in the directory hold.
func (s *Stage) onDisk(a artifact) map[string][]string {
	c := a.Config
	c.RunDir = s.Dir
	out := map[string][]string{}
	for _, cat := range c.Categories {
		raw, err := os.ReadFile(c.DatasetFile(cat))
		if err != nil {
			continue
		}
		var list []string
		for _, line := range strings.Fields(string(raw)) {
			if d, err := base64.StdEncoding.DecodeString(line); err == nil {
				list = append(list, string(d))
			}
		}
		out[cat] = sortedUnique(list)
	}
	return out
}

// reload brings a running Suricata to the files: changed datasets entry
// by entry, then the rules when they changed.
func (s *Stage) reload(ctx context.Context, a artifact, rules bool) error {
	want := s.current(a)
	var cmds []ips.Command
	for cat, list := range want {
		have := s.loaded[cat]
		set := ips.DatasetName(cat)
		for _, d := range list {
			if _, found := slices.BinarySearch(have, d); !found {
				cmds = append(cmds, ips.DatasetAdd(set, d))
			}
		}
		for _, d := range have {
			if _, found := slices.BinarySearch(list, d); !found {
				cmds = append(cmds, ips.DatasetRemove(set, d))
			}
		}
	}
	if rules {
		cmds = append(cmds, ips.ReloadRules())
	}
	if len(cmds) == 0 {
		return nil
	}
	wait := s.Wait
	if wait == 0 {
		wait = 2 * time.Minute
	}
	ctl := ips.Control{Socket: filepath.Join(s.Dir, ips.SocketFile)}
	deadline := time.Now().Add(wait)
	for {
		err := ctl.Do(ctx, cmds...)
		if err == nil {
			s.loaded = want
			return nil
		}
		if time.Now().After(deadline) || !strings.Contains(err.Error(), "control socket") {
			return err
		}
		time.Sleep(500 * time.Millisecond) // Suricata opens its socket once its rules are loaded
	}
}

// Refresh writes the rules and datasets again from the sources and the
// records and loads what changed, without a restart.
func (s *Stage) Refresh(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.applied == nil || !s.applied.Enabled {
		return nil
	}
	_, rules, err := s.files(*s.applied, s.Dir)
	if err != nil {
		return err
	}
	return s.reload(ctx, *s.applied, rules)
}

// Healthy reports whether Suricata runs while the policy wants it.
func (s *Stage) Healthy(context.Context) error {
	s.mu.Lock()
	a := s.applied
	s.mu.Unlock()
	if a == nil || !a.Enabled {
		return nil
	}
	if st, err := s.Runner.DaemonState("suricata", s.Dir); err != nil || st != "running" {
		return fmt.Errorf("Suricata is not running (%s%v)", st, err)
	}
	return nil
}

// Running reports whether the policy wants Suricata on this node.
func (s *Stage) Running() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.applied != nil && s.applied.Enabled
}

// Kinds are the kinds of the model Render reads (ADR 0013).
func (s *Stage) Kinds() []model.Kind {
	return []model.Kind{
		model.KindAlias,
		model.KindAppRule,
		model.KindInterface,
		model.KindIPSPolicy,
	}
}
