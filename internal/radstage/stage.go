// Package radstage applies network access (docs/decisions/0026-nac.md):
// it renders FreeRADIUS's configuration from the model through
// internal/radrender, checks it with "radiusd -XC" of Testudo's own build,
// swaps it in atomically and restarts the daemon. It implements
// confapply.Stage.
//
// Layout under Dir (/var/lib/testudo-radius, root:testudo-radius, setgid,
// so FreeRADIUS reads what the engine writes without a chown):
//
//	conf-<id>/   one rendered configuration, named by its content
//	active ->    the one the daemon runs (a symlink, swapped by rename)
//	decide.sock  Testudo's decision API (radiusd connects to it)
//
// Two kinds of file are not in the artifact: the quarantine list and the
// authorities' CRLs change without a model commit and without a countdown;
// Refresh writes them into the active configuration and reloads.
package radstage

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/nac"
	"github.com/dateo/testudo/internal/netops"
	"github.com/dateo/testudo/internal/radbuild"
	"github.com/dateo/testudo/internal/radrender"
	v3 "github.com/dateo/testudo/internal/radrender/v3"
)

// Runner is the privileged side: the daemon's unit. *netops.Writer
// implements it.
type Runner interface {
	WritesAllowed() bool
	DaemonControl(req netops.DaemonRequest) error
	DaemonStateOf(req netops.DaemonRequest) (string, error)
}

// Paths of an installed node.
const (
	DefaultDir    = "/var/lib/testudo-radius"
	DefaultLogDir = "/var/log/testudo-radius"
	RunDir        = "/run/testudo-radius"
)

// runtimeFiles are rendered but not part of the artifact (see the package
// comment): the quarantine list, the server certificate and its key (an
// ACME renewal), the trusted authorities with their CRLs (refreshed on
// their own schedule). Changing them starts no countdown.
var runtimeFiles = map[string]bool{"fallback/quarantine": true, "fallback/zone-ports": true, "certs/server.pem": true, "certs/server.key": true, "certs/ca.pem": true}

// restartFiles are run-time files FreeRADIUS reads only when it starts.
var restartFiles = map[string]bool{"certs/server.pem": true, "certs/server.key": true, "certs/ca.pem": true}

// placeholder stands for a run-time file's content in the artifact.
const placeholder = "(written at run time)"

// Stage implements confapply.Stage.
type Stage struct {
	Runner Runner
	Locate func(*confstore.State) (siteID, nodeID string)
	// Dir and LogDir default to DefaultDir and DefaultLogDir; Prefix to the
	// build's install prefix.
	Dir, LogDir, Prefix string
	// Listen are the addresses RADIUS is taken on for this node.
	Listen func(*confstore.State) []string
	// Deps reads secrets, certificates and authorities (nac.Deps without
	// the paths).
	Secret func(credID string) (string, error)
	// ServerCert reads a certificate of the state being rendered (it may be
	// created by the same change).
	ServerCert func(st *confstore.State, certID string) (chain, key string, err error)
	Authority  func(ca *model.CertificateAuthority) (chain, crl string, err error)
	Switch     func(clientID string) (nac.SwitchData, bool)
	// Verify checks the installed build; nil: radbuild.Verify(Prefix).
	Verify func() error
	// CheckConfig runs "radiusd -XC" on a configuration directory; nil:
	// the installed binary.
	CheckConfig func(ctx context.Context, dir string) error
	// Renderer is FreeRADIUS 3.2's unless set.
	Renderer radrender.Renderer

	mu      sync.Mutex
	applied *artifact
	// runtime are the run-time files of the generations Render made, for
	// Check and Apply (they get only the artifact); rtMu guards it, apart
	// from mu, which Apply holds while it writes a generation.
	rtMu    sync.Mutex
	runtime map[string]map[string][]byte
	// plan is the last applied plan; the decision API and Refresh read it.
	plan *nac.Plan
	// hupMu guards the reload pacing: lastLoad is when FreeRADIUS last
	// (re)loaded its modules, hupTimer a reload waiting for hupGap.
	hupMu    sync.Mutex
	lastLoad time.Time
	hupTimer *time.Timer
}

// hupGap: FreeRADIUS 3.2 ignores a HUP less than five seconds after the
// last one ("Ignoring HUP"), and silently does not reload a module within
// two seconds of its last load; lastLoad is when the restart or HUP was
// asked for, a little before the modules load. A reload sooner than this
// waits.
const hupGap = 7 * time.Second

func (s *Stage) Name() string { return "nac" }

func (s *Stage) dir() string {
	if s.Dir == "" {
		return DefaultDir
	}
	return s.Dir
}

func (s *Stage) logDir() string {
	if s.LogDir == "" {
		return DefaultLogDir
	}
	return s.LogDir
}

func (s *Stage) prefix() string {
	if s.Prefix == "" {
		return radbuild.Prefix
	}
	return s.Prefix
}

func (s *Stage) renderer() radrender.Renderer {
	if s.Renderer == nil {
		return v3.New()
	}
	return s.Renderer
}

// DecisionSocket is where the decision API listens.
func (s *Stage) DecisionSocket() string { return filepath.Join(s.dir(), "decide.sock") }

type file struct {
	Data   string `json:"data"`
	Mode   uint32 `json:"mode"`
	Secret bool   `json:"secret,omitempty"`
}

type artifact struct {
	Enabled bool `json:"enabled"`
	// Generation names the configuration directory (conf-<generation>).
	Generation string `json:"generation,omitempty"`
	// Digest identifies the decision logic (policies, roles, scopes and
	// modes): a change of it is a change of this stage (ADR 0017).
	Digest   string          `json:"digest,omitempty"`
	Renderer string          `json:"renderer,omitempty"`
	Files    map[string]file `json:"files,omitempty"`
	Findings []nac.Finding   `json:"findings,omitempty"`
}

func (s *Stage) deps(st *confstore.State, confDir string) nac.Deps {
	d := nac.Deps{Prefix: s.prefix(), ConfDir: confDir, StateDir: filepath.Join(s.dir(), "state"), LogDir: s.logDir(),
		Decision: s.DecisionSocket(), Secret: s.Secret, Authority: s.Authority, Switch: s.Switch}
	if s.ServerCert != nil {
		d.ServerCert = func(id string) (string, string, error) { return s.ServerCert(st, id) }
	}
	if s.Listen != nil {
		d.Listen = s.Listen(st)
	}
	if d.Secret == nil {
		d.Secret = func(string) (string, error) { return "", errors.New("no secret store") }
	}
	if d.ServerCert == nil {
		d.ServerCert = func(string) (string, string, error) { return "", "", errors.New("no certificates") }
	}
	if d.Authority == nil {
		d.Authority = func(*model.CertificateAuthority) (string, string, error) { return "", "", errors.New("no authorities") }
	}
	return d
}

func (s *Stage) compile(st *confstore.State) (*nac.Plan, error) {
	site, node := "", ""
	if s.Locate != nil {
		site, node = s.Locate(st)
	}
	return nac.Compile(st, site, node)
}

// Render renders this node's FreeRADIUS configuration. The generation is
// the hash of the input without the run-time files, so the same model
// gives the same directory and a renewed certificate or a new CRL does
// not change it.
func (s *Stage) Render(st *confstore.State) ([]byte, error) {
	plan, err := s.compile(st)
	if err != nil {
		return nil, err
	}
	if !plan.Enabled() {
		return json.Marshal(artifact{Enabled: false})
	}
	in, err := plan.Input(s.deps(st, "@"))
	if err != nil {
		return nil, err
	}
	model := in
	model.TLS.Authorities = append([]radrender.Authority(nil), in.TLS.Authorities...)
	if model.TLS.ServerChainPEM != "" {
		model.TLS.ServerChainPEM, model.TLS.ServerKeyPEM = placeholder, placeholder
	}
	for i := range model.TLS.Authorities {
		model.TLS.Authorities[i].ChainPEM, model.TLS.Authorities[i].CRLPEM = placeholder, ""
	}
	// The zone scopes' ports follow the switches' polls: a run-time file,
	// not part of what names the generation.
	model.Fallback.ZonePorts = nil
	// The files themselves name it too, rendered at a fixed directory: a
	// Testudo that renders the same model differently gets a directory of
	// its own instead of keeping the old files.
	probe := model
	probe.ConfDir = "/generation"
	pf, err := s.renderer().Render(probe)
	if err != nil {
		return nil, err
	}
	raw, _ := json.Marshal(model)
	h := sha256.New()
	h.Write(raw)
	h.Write([]byte(s.renderer().Version()))
	for _, p := range pf.Paths() {
		h.Write([]byte(p))
		h.Write(pf[p].Data)
	}
	gen := hex.EncodeToString(h.Sum(nil)[:8])
	dir := filepath.Join(s.dir(), "conf-"+gen)
	model.ConfDir, in.ConfDir = dir, dir
	files, err := s.renderer().Render(model)
	if err != nil {
		return nil, err
	}
	real, err := s.renderer().Render(in)
	if err != nil {
		return nil, err
	}
	rt := map[string][]byte{}
	for p := range runtimeFiles {
		if f, ok := real[p]; ok {
			rt[p] = f.Data
		}
	}
	rt["fallback/quarantine"] = []byte(quarantineFile(plan.Quarantined()))
	s.rtMu.Lock()
	if s.runtime == nil {
		s.runtime = map[string]map[string][]byte{}
	}
	s.runtime[gen] = rt
	s.rtMu.Unlock()
	a := artifact{Enabled: true, Generation: gen, Digest: plan.Digest(), Renderer: s.renderer().Version(),
		Files: map[string]file{}, Findings: plan.Findings}
	for _, p := range files.Paths() {
		if runtimeFiles[p] {
			continue
		}
		f := files[p]
		a.Files[p] = file{Data: string(f.Data), Mode: uint32(f.Mode), Secret: f.Secret}
	}
	return json.MarshalIndent(a, "", " ")
}

// Redact hides shared secrets and keys in an artifact a person sees.
func (s *Stage) Redact(raw []byte) []byte {
	var a artifact
	if json.Unmarshal(raw, &a) != nil {
		return nil
	}
	for p, f := range a.Files {
		if f.Secret {
			f.Data = "(secret: " + fmt.Sprint(len(f.Data)) + " bytes)"
			a.Files[p] = f
		}
	}
	out, _ := json.MarshalIndent(a, "", " ")
	return out
}

func decode(raw []byte) (artifact, error) {
	var a artifact
	err := json.Unmarshal(raw, &a)
	return a, err
}

func (s *Stage) verify() error {
	if s.Verify != nil {
		return s.Verify()
	}
	return radbuild.Verify(s.prefix())
}

// Check writes the configuration into its generation directory (not the
// active one) and has radiusd check it. Nothing that runs changes.
func (s *Stage) Check(ctx context.Context, raw []byte) error {
	a, err := decode(raw)
	if err != nil || !a.Enabled {
		return err
	}
	if err := s.verify(); err != nil {
		return fmt.Errorf("network access: %w", err)
	}
	dir, err := s.writeGeneration(a)
	if err != nil {
		return err
	}
	return s.check(ctx, dir)
}

func (s *Stage) check(ctx context.Context, dir string) error {
	if s.CheckConfig != nil {
		return s.CheckConfig(ctx, dir)
	}
	cctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(cctx, filepath.Join(s.prefix(), "sbin", "radiusd"), "-XC", "-d", dir).CombinedOutput()
	if err != nil {
		return fmt.Errorf("FreeRADIUS refused the configuration: %s", lastLines(string(out), 6))
	}
	return nil
}

func lastLines(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, " | ")
}

// writeGeneration writes a configuration into conf-<generation>, built in
// a temporary directory and renamed into place; one that exists is kept
// (its name is its content).
func (s *Stage) writeGeneration(a artifact) (string, error) {
	final := filepath.Join(s.dir(), "conf-"+a.Generation)
	if _, err := os.Stat(filepath.Join(final, "radiusd.conf")); err == nil {
		return final, nil
	}
	if err := os.MkdirAll(s.dir(), 0o750); err != nil {
		return "", err
	}
	tmp, err := os.MkdirTemp(s.dir(), ".tmp-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	if err := os.Chmod(tmp, 0o750); err != nil {
		return "", err
	}
	paths := make([]string, 0, len(a.Files))
	for p := range a.Files {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		if strings.Contains(p, "..") || filepath.IsAbs(p) {
			return "", fmt.Errorf("network access: bad file name %q", p)
		}
		path := filepath.Join(tmp, p)
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			return "", err
		}
		if err := os.WriteFile(path, []byte(a.Files[p].Data), 0o640); err != nil {
			return "", err
		}
		// UMask 0077 of the engine: the mode is set explicitly.
		if err := os.Chmod(path, 0o640); err != nil {
			return "", err
		}
	}
	// The run-time files as Render made them for this generation.
	s.rtMu.Lock()
	rt := s.runtime[a.Generation]
	s.rtMu.Unlock()
	for p, data := range rt {
		path := filepath.Join(tmp, p)
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			return "", err
		}
		if err := os.WriteFile(path, data, 0o640); err != nil {
			return "", err
		}
		os.Chmod(path, 0o640)
	}
	if err := filepath.Walk(tmp, func(p string, fi os.FileInfo, err error) error {
		if err == nil && fi.IsDir() {
			return os.Chmod(p, 0o750)
		}
		return err
	}); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, final); err != nil {
		if _, serr := os.Stat(filepath.Join(final, "radiusd.conf")); serr == nil {
			return final, nil // written meanwhile by another check
		}
		return "", err
	}
	return final, nil
}

func (s *Stage) active() string { return filepath.Join(s.dir(), "active") }

func (s *Stage) request(mode netops.DaemonMode) netops.DaemonRequest {
	return netops.DaemonRequest{Name: "radiusd", Mode: mode, ConfigFile: filepath.Join(s.active(), "radiusd.conf"), RunDir: RunDir}
}

// Apply swaps the configuration in and restarts FreeRADIUS; a disabled
// artifact stops it.
func (s *Stage) Apply(ctx context.Context, raw []byte) error {
	a, err := decode(raw)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !a.Enabled {
		if _, err := os.Lstat(s.active()); err == nil {
			if s.Runner != nil {
				if err := s.Runner.DaemonControl(s.request(netops.DaemonStop)); err != nil {
					return err
				}
			}
			os.Remove(s.active())
		}
		s.applied = &a
		return nil
	}
	if s.Runner == nil {
		return errors.New("network access is not available on this node (no privileged helper)")
	}
	if err := s.verify(); err != nil {
		return fmt.Errorf("network access: %w", err)
	}
	dir, err := s.writeGeneration(a)
	if err != nil {
		return err
	}
	same := false
	if cur, err := os.Readlink(s.active()); err == nil && cur == filepath.Base(dir) {
		same = true
	}
	if !same {
		tmp := s.active() + ".new"
		os.Remove(tmp)
		if err := os.Symlink(filepath.Base(dir), tmp); err != nil {
			return err
		}
		if err := os.Rename(tmp, s.active()); err != nil {
			return err
		}
	}
	mode := netops.DaemonRestart
	if same {
		mode = netops.DaemonEnsure
	}
	if err := s.Runner.DaemonControl(s.request(mode)); err != nil {
		return err
	}
	if mode == netops.DaemonRestart {
		s.loaded()
	}
	s.applied = &a
	s.prune(filepath.Base(dir))
	return nil
}

// prune removes configurations other than the active one and the one
// before it.
func (s *Stage) prune(keep string) {
	entries, err := os.ReadDir(s.dir())
	if err != nil {
		return
	}
	type gen struct {
		name string
		mod  time.Time
	}
	var gens []gen
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "conf-") && e.Name() != keep {
			if fi, err := e.Info(); err == nil {
				gens = append(gens, gen{e.Name(), fi.ModTime()})
			}
		}
	}
	sort.Slice(gens, func(i, j int) bool { return gens[i].mod.After(gens[j].mod) })
	for i, g := range gens {
		if i >= 1 {
			os.RemoveAll(filepath.Join(s.dir(), g.name))
		}
	}
}

// Healthy reports whether FreeRADIUS runs after an apply that needs it.
func (s *Stage) Healthy(context.Context) error {
	s.mu.Lock()
	a := s.applied
	s.mu.Unlock()
	if a == nil || !a.Enabled || s.Runner == nil {
		return nil
	}
	state, err := s.Runner.DaemonStateOf(s.request(netops.DaemonStatus))
	if err != nil {
		return err
	}
	if state != "running" {
		return fmt.Errorf("FreeRADIUS is %s; see %s", state, filepath.Join(s.logDir(), "radius.log"))
	}
	return nil
}

// Refresh writes the run-time files (the quarantine list, the server
// certificate, the authorities and their CRLs) into the active
// configuration: FreeRADIUS reloads for the quarantine list and restarts
// for a certificate or CRL, which it reads only at its start. None needs
// a commit (R3, R11).
func (s *Stage) Refresh(ctx context.Context, st *confstore.State) error {
	s.mu.Lock()
	applied := s.applied
	s.mu.Unlock()
	if applied == nil || !applied.Enabled || s.Runner == nil {
		return nil
	}
	raw, err := s.Render(st)
	if err != nil {
		return err
	}
	// Material arrived that the running generation waited for (a server
	// certificate ACME issued after the change, an authority's chain): the
	// same decision logic in a new generation. It is checked and applied
	// here; a change of the logic is a change of the model and goes
	// through commit-confirm instead.
	if a, err := decode(raw); err == nil && a.Enabled && a.Generation != applied.Generation && a.Digest == applied.Digest {
		if err := s.Check(ctx, raw); err != nil {
			return fmt.Errorf("network access: the new material does not check: %w", err)
		}
		if err := s.Apply(ctx, raw); err != nil {
			return err
		}
		log.Printf("network access: generation %s applied (new certificates or keys)", a.Generation)
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	plan, err := s.compile(st)
	if err == nil {
		s.plan = plan
	}
	s.rtMu.Lock()
	rt := s.runtime[applied.Generation]
	s.rtMu.Unlock()
	if rt == nil {
		// The model moved on: its own apply writes the files.
		return nil
	}
	reload, restart := false, false
	for p, data := range rt {
		path := filepath.Join(s.active(), p)
		if old, err := os.ReadFile(path); err == nil && string(old) == string(data) {
			continue
		}
		os.MkdirAll(filepath.Dir(path), 0o750)
		tmp := path + ".new"
		if err := os.WriteFile(tmp, data, 0o640); err != nil {
			return err
		}
		os.Chmod(tmp, 0o640)
		if err := os.Rename(tmp, path); err != nil {
			return err
		}
		if restartFiles[p] {
			restart = true
		} else {
			reload = true
		}
	}
	switch {
	case restart:
		if err := s.Runner.DaemonControl(s.request(netops.DaemonRestart)); err != nil {
			return err
		}
		s.loaded()
		return nil
	case reload:
		return s.reload()
	}
	return nil
}

// loaded notes that FreeRADIUS (re)loaded its modules now.
func (s *Stage) loaded() {
	s.hupMu.Lock()
	s.lastLoad = time.Now()
	s.hupMu.Unlock()
}

// reload makes FreeRADIUS read its run-time files again (the quarantine
// list, the zone ports). FreeRADIUS 3.2 acts on a HUP only when a file its
// parser read changed, and not soon after the last load or HUP (hupGap):
// radiusd.conf is touched, and a reload that comes too soon waits (several
// within the gap are one). In debug mode (-X) it ignores HUPs altogether.
func (s *Stage) reload() error {
	s.hupMu.Lock()
	defer s.hupMu.Unlock()
	if s.hupTimer != nil {
		return nil // one is waiting; it reads the files as they are then
	}
	if wait := time.Until(s.lastLoad.Add(hupGap)); wait > 0 {
		s.hupTimer = time.AfterFunc(wait, func() {
			s.hupMu.Lock()
			s.hupTimer = nil
			err := s.hup()
			s.hupMu.Unlock()
			if err != nil {
				log.Printf("network access: reload: %v", err)
			}
		})
		return nil
	}
	return s.hup()
}

// hup touches radiusd.conf and sends the HUP (hupMu held).
func (s *Stage) hup() error {
	conf := filepath.Join(s.active(), "radiusd.conf")
	now := time.Now()
	if fi, err := os.Stat(conf); err == nil && !now.After(fi.ModTime().Add(time.Second)) {
		now = fi.ModTime().Add(time.Second) // the parser compares whole seconds
	}
	if err := os.Chtimes(conf, now, now); err != nil {
		return err
	}
	if err := s.Runner.DaemonControl(s.request(netops.DaemonReload)); err != nil {
		return err
	}
	s.lastLoad = time.Now()
	return nil
}

// quarantineFile is the fallback table's quarantine list (rlm_files).
func quarantineFile(macs []string) string {
	var b strings.Builder
	b.WriteString("# Rendered by Testudo: endpoints in quarantine, for when Testudo cannot be asked.\n")
	for _, m := range macs {
		fmt.Fprintf(&b, "\"%s\"\n\tTestudo-Fallback-Role := \"quarantine\"\n\n", m)
	}
	return b.String()
}

// Findings are the last applied plan's findings.
func (s *Stage) Findings() []nac.Finding {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.applied == nil {
		return nil
	}
	return s.applied.Findings
}

// Kinds are the kinds Render reads (ADR 0013).
func (s *Stage) Kinds() []model.Kind {
	return []model.Kind{
		model.KindRADIUSClient, model.KindNACScope, model.KindNACSettings, model.KindNACRole,
		model.KindNACPolicy, model.KindCertificateAuthority,
		model.KindInterface, model.KindVLAN, model.KindClusterNode, model.KindCertificate,
	}
}
