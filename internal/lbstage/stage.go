// Package lbstage applies the proxy configuration that internal/lbrender
// produces: it writes the proxy's files, keeps the proxy process running
// through the privileged side, and asks the proxy's own API whether it
// accepted what it was given.
package lbstage

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/lbrender"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/netops"
)

// Runner is the privileged side. *netops.Writer implements it.
type Runner interface {
	ProxyControl(mode netops.ProxyMode, configFile, logFile string) error
	ProxyState() (string, error)
}

// Stage implements confapply.Stage.
type Stage struct {
	// Runner may be nil on a node without privileges; then only a model
	// without proxy services can be applied.
	Runner Runner
	Locate func(*confstore.State) (siteID, nodeID string)
	// Dir holds the proxy's files; SecretsDir is the node's secret store.
	Dir, SecretsDir string
	// APIAddr is the loopback address of the proxy's API; AuthURL is where
	// it asks about logins.
	APIAddr, AuthURL string
	// Settle is how long the proxy gets to take over a new configuration.
	Settle time.Duration
	// Role says whether this node is in an HA pair and holds the pair's
	// addresses; nil is a node on its own. ACME challenges reach the node
	// with the addresses, so only that one orders certificates.
	Role func(*confstore.State) (inPair, active bool)
	// Credential reads a credential's user name and value, for the DNS-01
	// providers the proxy's environment names (ADR 0035, DD6).
	Credential func(id string) (username, value string, err error)
	// AuthorityPEM reads one of the appliance's authorities by name, for
	// backends checked against it (issue #12); nil refuses.
	AuthorityPEM func(name string) (string, error)

	mu      sync.Mutex
	applied lbrender.Result
	static  string // the static configuration the running proxy was started with
	envSum  string // what the running proxy's environment was made from
}

// envRunner is a runner that also writes the proxy's environment file.
type envRunner interface {
	ProxyControlEnv(mode netops.ProxyMode, configFile, logFile string, env map[string]string) error
}

// environment is the proxy's environment with the credentials' values,
// and a digest of it that holds no secret.
func (s *Stage) environment(vars []lbrender.EnvVar) (map[string]string, string, error) {
	env := map[string]string{}
	for _, v := range vars {
		val := v.Value
		if v.Credential != "" {
			if s.Credential == nil {
				return nil, "", fmt.Errorf("the proxy's %s needs a credential and this node reads none", v.Name)
			}
			user, secret, err := s.Credential(v.Credential)
			if err != nil {
				return nil, "", fmt.Errorf("the proxy's %s: %w", v.Name, err)
			}
			val = secret
			if v.Part == "username" {
				val = user
			}
		}
		env[v.Name] = val
	}
	if len(env) == 0 {
		return env, "", nil
	}
	keys := make([]string, 0, len(env))
	for k := range env {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	h := sha256.New()
	for _, k := range keys {
		fmt.Fprintf(h, "%s=%s\x00", k, env[k])
	}
	return env, hex.EncodeToString(h.Sum(nil)), nil
}

// control starts or restarts the proxy, with its environment when it has
// one or had one.
func (s *Stage) control(mode netops.ProxyMode, conf string, env map[string]string, sum string) error {
	logFile := filepath.Join(s.Dir, "traefik.log")
	if er, ok := s.Runner.(envRunner); ok && (sum != "" || s.envSum != "") {
		if err := er.ProxyControlEnv(mode, conf, logFile, env); err != nil {
			return err
		}
	} else if sum != "" {
		return errors.New("the proxy's DNS-01 credentials cannot be handed to it on this node")
	} else if err := s.Runner.ProxyControl(mode, conf, logFile); err != nil {
		return err
	}
	s.envSum = sum
	return nil
}

func (s *Stage) Name() string { return "load-balancer" }

func (s *Stage) options(st *confstore.State) lbrender.Options {
	opt := lbrender.Options{Dir: s.Dir, SecretsDir: s.SecretsDir, APIAddr: s.APIAddr, AuthURL: s.AuthURL, AuthorityPEM: s.AuthorityPEM}
	if s.Locate != nil {
		opt.SiteID, opt.NodeID = s.Locate(st)
	}
	if s.Role != nil {
		pair, active := s.Role(st)
		opt.ACMEPassive = pair && !active
	}
	opt.ACMECopies = s.copies()
	return opt
}

// copies lists the ACME certificates (model ids) whose copy and key are in
// the secret store.
func (s *Stage) copies() map[string]bool {
	out := map[string]bool{}
	entries, err := os.ReadDir(s.SecretsDir)
	if err != nil {
		return out
	}
	have := map[string]bool{}
	for _, e := range entries {
		have[e.Name()] = true
	}
	for name := range have {
		if id, ok := strings.CutPrefix(name, lbrender.ACMECertRef("")); ok && have[lbrender.ACMEKeyRef(id)] {
			out[id] = true
		}
	}
	return out
}

// Refresh renders the configuration again and applies it when it differs
// from what runs: after this node became or stopped being the active node
// of its pair, or a copy of a certificate arrived. No model change; the
// configuration is the one already confirmed.
func (s *Stage) Refresh(ctx context.Context, st *confstore.State) error {
	raw, err := s.Render(st)
	if err != nil {
		return err
	}
	res, err := decode(raw)
	if err != nil {
		return err
	}
	s.mu.Lock()
	same := res.Static == s.static && equalFiles(res.Files, s.applied.Files) && res.ACMEPassive == s.applied.ACMEPassive
	s.mu.Unlock()
	if same {
		return nil
	}
	return s.Apply(ctx, raw)
}

func equalFiles(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// MissingACME names the domains of the certificates this node orders by
// ACME that are not in their store yet: on the partner of an HA pair,
// which orders nothing, there are none.
func (s *Stage) MissingACME() []string {
	s.mu.Lock()
	res := s.applied
	s.mu.Unlock()
	if res.ACMEPassive {
		return nil
	}
	var out []string
	for _, c := range res.ACME {
		if len(c.Domains) > 0 && !inStore(c) {
			out = append(out, c.Domains[0])
		}
	}
	return out
}

// inStore reports whether the resolver's store holds a certificate for the
// certificate's first name.
func inStore(c lbrender.ACMECert) bool {
	raw, err := os.ReadFile(c.Store)
	if err != nil || len(raw) == 0 {
		return false
	}
	var store map[string]struct {
		Certificates []struct {
			Domain struct {
				Main string `json:"main"`
			} `json:"domain"`
			Certificate string `json:"certificate"`
		} `json:"Certificates"`
	}
	if json.Unmarshal(raw, &store) != nil {
		return false
	}
	for _, x := range store[c.Resolver].Certificates {
		if x.Domain.Main == c.Domains[0] && x.Certificate != "" {
			return true
		}
	}
	return false
}

// Restart starts the running proxy again with the configuration it has:
// it orders the certificates missing from its stores when it starts.
func (s *Stage) Restart() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Runner == nil || s.static == "" {
		return nil
	}
	// A copy the partner shared goes into the store first: the proxy
	// then has the certificate without ordering it again.
	if !s.applied.ACMEPassive {
		if _, err := s.seedStores(s.applied); err != nil {
			return err
		}
	}
	env, sum, err := s.environment(s.applied.Env)
	if err != nil {
		return err
	}
	return s.control(netops.ProxyRestart, filepath.Join(s.Dir, lbrender.StaticFile), env, sum)
}

// Applied is what the proxy runs.
func (s *Stage) Applied() lbrender.Result {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.applied
}

// seedStores puts the copies of ACME certificates into the stores of the
// resolvers that order them, where a store lacks them: a node that has
// just become the active one of its pair then renews the certificate its
// partner obtained instead of ordering a new one (Let's Encrypt limits
// duplicate certificates). It reports whether a store changed; the proxy
// reads its stores when it starts.
func (s *Stage) seedStores(res lbrender.Result) (bool, error) {
	changed := false
	for _, c := range res.ACME {
		if len(c.Domains) == 0 {
			continue
		}
		cert, err1 := os.ReadFile(filepath.Join(s.SecretsDir, lbrender.ACMECertRef(c.ID)))
		key, err2 := os.ReadFile(filepath.Join(s.SecretsDir, lbrender.ACMEKeyRef(c.ID)))
		if err1 != nil || err2 != nil {
			continue
		}
		store := map[string]map[string]any{}
		if raw, err := os.ReadFile(c.Store); err == nil && len(raw) > 0 {
			if err := json.Unmarshal(raw, &store); err != nil {
				return changed, fmt.Errorf("ACME store %s: %w", c.Store, err)
			}
		}
		resolver := store[c.Resolver]
		if resolver == nil {
			resolver = map[string]any{"Account": nil}
		}
		certs, _ := resolver["Certificates"].([]any)
		present := false
		for _, x := range certs {
			if m, ok := x.(map[string]any); ok {
				if d, ok := m["domain"].(map[string]any); ok && d["main"] == c.Domains[0] {
					present = true
				}
			}
		}
		if present {
			continue
		}
		domain := map[string]any{"main": c.Domains[0]}
		if len(c.Domains) > 1 {
			domain["sans"] = c.Domains[1:]
		}
		resolver["Certificates"] = append(certs, map[string]any{"domain": domain,
			"certificate": base64.StdEncoding.EncodeToString(cert), "key": base64.StdEncoding.EncodeToString(key), "Store": "default"})
		store[c.Resolver] = resolver
		raw, err := json.MarshalIndent(store, "", "  ")
		if err != nil {
			return changed, err
		}
		if err := os.WriteFile(c.Store+".tmp", raw, 0o600); err != nil {
			return changed, err
		}
		if err := os.Rename(c.Store+".tmp", c.Store); err != nil {
			return changed, err
		}
		changed = true
	}
	return changed, nil
}

// Render builds the proxy configuration for this node.
func (s *Stage) Render(st *confstore.State) ([]byte, error) {
	res, err := lbrender.Render(st, s.options(st))
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(res, "", " ")
}

// Redact shows a person the two configuration files instead of the JSON
// envelope around them.
func (s *Stage) Redact(artifact []byte) []byte {
	var res lbrender.Result
	if json.Unmarshal(artifact, &res) != nil || res.Empty {
		return nil
	}
	return []byte("# " + lbrender.StaticFile + "\n" + res.Files[lbrender.StaticFile] +
		"\n# " + lbrender.DynamicFile + "\n" + res.Files[lbrender.DynamicFile])
}

func decode(raw []byte) (lbrender.Result, error) {
	var res lbrender.Result
	err := json.Unmarshal(raw, &res)
	return res, err
}

// Check makes sure the proxy can be run here. The proxy has no offline
// validator for its dynamic configuration; what it makes of a configuration
// is checked after the apply, and a refusal rolls the change back.
func (s *Stage) Check(_ context.Context, raw []byte) error {
	res, err := decode(raw)
	if err != nil || res.Empty {
		return err
	}
	if s.Runner == nil {
		return errors.New("the load balancer is not available on this node (no privileges)")
	}
	state, err := s.Runner.ProxyState()
	if err != nil {
		return err
	}
	if state == "missing" {
		return errors.New("the proxy (traefik) is not installed on this node")
	}
	return nil
}

// Apply writes the files and makes the proxy run with them.
func (s *Stage) Apply(_ context.Context, raw []byte) error {
	res, err := decode(raw)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	conf := filepath.Join(s.Dir, lbrender.StaticFile)
	if res.Empty {
		// Nothing to serve. Stop a proxy this program started, and leave a
		// node that never had one untouched.
		if _, err := os.Stat(conf); err != nil || s.Runner == nil {
			s.applied = res
			return nil
		}
		if err := s.Runner.ProxyControl(netops.ProxyStop, "", ""); err != nil {
			return err
		}
		_ = os.Remove(conf)
		s.applied, s.static = res, ""
		return nil
	}
	if s.Runner == nil {
		return errors.New("the load balancer is not available on this node (no privileges)")
	}
	for _, sub := range []string{"", "dynamic", "certs"} {
		if err := os.MkdirAll(filepath.Join(s.Dir, sub), 0o700); err != nil {
			return err
		}
	}
	// The dynamic file last: it is the one the proxy watches, and by then
	// the certificates it names exist.
	names := make([]string, 0, len(res.Files))
	for name := range res.Files {
		if name != lbrender.DynamicFile {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, name := range append(names, lbrender.DynamicFile) {
		path := filepath.Join(s.Dir, name)
		tmp := path + ".tmp"
		if err := os.WriteFile(tmp, []byte(res.Files[name]), 0o600); err != nil {
			return err
		}
		if err := os.Rename(tmp, path); err != nil {
			return err
		}
	}
	// Certificates no router uses any more.
	if entries, err := os.ReadDir(filepath.Join(s.Dir, "certs")); err == nil {
		for _, e := range entries {
			if _, used := res.Files["certs/"+e.Name()]; !used {
				_ = os.Remove(filepath.Join(s.Dir, "certs", e.Name()))
			}
		}
	}
	// The active node of a pair: the copies its partner obtained into its
	// own stores, read by the proxy when it (re)starts.
	seeded := false
	if !res.ACMEPassive {
		if seeded, err = s.seedStores(res); err != nil {
			return err
		}
	}
	env, sum, err := s.environment(res.Env)
	if err != nil {
		return err
	}
	mode := netops.ProxyEnsure
	if state, _ := s.Runner.ProxyState(); state != "running" || s.static != res.Static || seeded || sum != s.envSum {
		// Entry points are static: a new or changed listener needs a
		// restart. Routers, services and certificates do not. The
		// environment is read when the proxy starts: a new credential
		// value needs a restart too.
		mode = netops.ProxyRestart
	}
	if err := s.control(mode, conf, env, sum); err != nil {
		return err
	}
	s.applied, s.static = res, res.Static
	return nil
}

func (s *Stage) get(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+s.APIAddr+path, nil)
	if err != nil {
		return err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return err
	}
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("proxy API %s: %s", path, res.Status)
	}
	if out == nil {
		return nil
	}
	if text, ok := out.(*string); ok {
		*text = string(body)
		return nil
	}
	return json.Unmarshal(body, out)
}

type apiRouter struct {
	Name   string   `json:"name"`
	Status string   `json:"status"`
	Error  []string `json:"error"`
}

// Healthy waits for the proxy to take over the configuration and reports
// what it refused. Every router of the artifact has to be there and enabled.
func (s *Stage) Healthy(ctx context.Context) error {
	s.mu.Lock()
	res := s.applied
	s.mu.Unlock()
	if res.Empty || len(res.Files) == 0 {
		return nil
	}
	settle := s.Settle
	if settle <= 0 {
		settle = 10 * time.Second
	}
	var last error
	for deadline := time.Now().Add(settle); ; time.Sleep(200 * time.Millisecond) {
		last = s.accepted(ctx, res)
		if last == nil || time.Now().After(deadline) {
			return last
		}
		var refused *refusedError
		if errors.As(last, &refused) {
			return last // the proxy read the configuration and said no; waiting does not help
		}
	}
}

type refusedError struct{ msgs []string }

func (e *refusedError) Error() string {
	return "the proxy refused part of the configuration: " + strings.Join(e.msgs, "; ")
}

func (s *Stage) accepted(ctx context.Context, res lbrender.Result) error {
	if err := s.get(ctx, "/ping", nil); err != nil {
		return fmt.Errorf("the proxy does not answer: %w", err)
	}
	have := map[string]apiRouter{}
	for _, family := range []string{"http", "tcp", "udp"} {
		var list []apiRouter
		if err := s.get(ctx, "/api/"+family+"/routers", &list); err != nil {
			return err
		}
		for _, r := range list {
			have[strings.TrimSuffix(r.Name, "@file")] = r
		}
	}
	var refused, missing []string
	for name := range res.Routers {
		r, ok := have[name]
		switch {
		case !ok:
			missing = append(missing, name)
		case r.Status != "enabled" || len(r.Error) > 0:
			refused = append(refused, fmt.Sprintf("%s: %s", name, strings.Join(r.Error, ", ")))
		}
	}
	sort.Strings(refused)
	sort.Strings(missing)
	if len(refused) > 0 {
		return &refusedError{refused}
	}
	if len(missing) > 0 {
		return fmt.Errorf("the proxy has not loaded: %s", strings.Join(missing, ", "))
	}
	return nil
}

// Kinds are the kinds of the model Render reads (ADR 0013).
func (s *Stage) Kinds() []model.Kind {
	return []model.Kind{
		model.KindAlias,
		model.KindCertificate,
		model.KindFilterRule,
		model.KindLBBackendPool,
		model.KindLBRouter,
		model.KindLBService,
		model.KindMiddleware,
	}
}
