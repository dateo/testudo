package engine

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/events"
	"github.com/noahzmr/testudo/internal/intel"
	"github.com/noahzmr/testudo/internal/ips"
	"github.com/noahzmr/testudo/internal/ipsstage"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/netops"
)

// The IPS: the model's rule sources are kept on the node, Suricata runs
// as the IPS stage applies it, and its events become alerts and name the
// applications of flows.

type ipsState struct {
	rules *ips.RuleStore
	eve   *ips.Eve

	mu      sync.Mutex
	apps    map[string]appSeen   // by connection, both directions
	alerted map[string]time.Time // alerts raised, by rule and source
}

// appSeen is what Suricata recognised on a connection.
type appSeen struct {
	app, host string
	at        time.Time
}

const (
	appTTL     = 15 * time.Minute
	eveMaxSize = 64 << 20
)

func (e *Engine) ipsDir() string { return filepath.Join(e.cfg.StorageDir, "ips") }

func (e *Engine) openIPS() {
	e.ips.rules = ips.NewRuleStore(filepath.Join(e.cfg.StorageDir, "ips-rules"))
	// Cluster members copy the leader's rules: a cluster asks each source
	// once.
	e.ips.rules.Fetch = func(ctx context.Context, src ips.RuleSource, st ips.SourceStatus) (io.ReadCloser, string, error) {
		rc, sha, fromSource, err := e.leaderCopy(ctx, "/cluster/v1/ips-rules/"+src.ID, st.SHA256)
		if fromSource {
			return nil, "", ips.ErrFromSource
		}
		if err != nil {
			return nil, "", fmt.Errorf("ips: %w", err)
		}
		return rc, sha, nil
	}
	e.ips.eve = &ips.Eve{Path: filepath.Join(e.ipsDir(), ips.EveFile)}
	s := &ipsstage.Stage{Locate: e.locate, Dir: e.ipsDir(),
		Rules: func(id string) (string, bool) {
			p := e.ips.rules.RulesPath(id)
			_, err := os.Stat(p)
			return p, err == nil
		},
		Domains: func(cat string) []string {
			return e.IntelIndex().Domains([]intel.Filter{{Category: intel.Category(cat)}})
		},
		// The application rules' address sets with run-time aliases.
		Elements: func() map[string][]string {
			if e.conf.store == nil {
				return nil
			}
			return e.runtimeElements(e.conf.store.Current())
		}}
	if e.netops != nil {
		s.Runner = e.netops
	}
	e.conf.ips = s
}

// IPSRuleStatus reports the rule sources kept on the node.
func (e *Engine) IPSRuleStatus() []ips.SourceStatus {
	if e.ips.rules == nil {
		return nil
	}
	return e.ips.rules.Statuses()
}

func (e *Engine) ruleSources(st *confstore.State) []ips.RuleSource {
	var out []ips.RuleSource
	for _, o := range st.List(model.KindIPSRuleSource) {
		r := o.(*model.IPSRuleSource)
		if !r.Enabled {
			continue
		}
		src := ips.RuleSource{ID: r.ID, Name: r.Name, URL: r.URL, Token: r.Token, License: r.License}
		if r.Credential.ID != "" {
			tok, auth, err := e.credentialAuth(st, r.Credential)
			if err != nil {
				e.credLog("signature source "+r.Name, err)
				continue
			}
			src.Token, src.Auth = tok, auth
		}
		src.Refresh, _ = time.ParseDuration(r.Refresh)
		out = append(out, src)
	}
	return out
}

// startIPS keeps the rule sources and reads Suricata's events.
func (e *Engine) startIPS(ctx context.Context) {
	if e.conf.store == nil || e.ips.rules == nil {
		return
	}
	changes, cancel := e.conf.store.Subscribe(16)
	e.wg.Add(2)
	go func() {
		defer e.wg.Done()
		defer cancel()
		tick := time.NewTicker(time.Minute)
		defer tick.Stop()
		dirty := false
		var retry <-chan time.Time
		for {
			if e.ips.rules.Sync(ctx, e.ruleSources(e.conf.store.Current())) {
				dirty = true
			}
			if dirty {
				if _, pending := e.conf.apply.Pending(); pending {
					retry = time.After(2 * time.Second)
				} else {
					if err := e.conf.ips.Refresh(ctx); err != nil {
						log.Printf("ips: rules: %v", err)
					}
					dirty, retry = false, nil
				}
			}
			select {
			case <-ctx.Done():
				return
			case ev := <-changes:
				if !ev.Resync && !touches(ev.Changes, model.KindIPSRuleSource) {
					continue
				}
			case <-retry:
			case <-tick.C:
			}
		}
	}()
	go func() {
		defer e.wg.Done()
		tick := time.NewTicker(2 * time.Second)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			}
			if !e.conf.ips.Running() {
				continue
			}
			size, err := e.ips.eve.Read(e.ipsEvent)
			if err != nil {
				continue
			}
			if size > eveMaxSize && e.netops != nil {
				// Keep one old file; Suricata opens a new one on SIGHUP.
				p := e.ips.eve.Path
				if os.Rename(p, p+".1") == nil {
					_ = e.netops.DaemonControl(netops.DaemonRequest{Name: "suricata", Mode: netops.DaemonReload, RunDir: e.ipsDir(),
						ConfigFile: filepath.Join(e.ipsDir(), ips.ConfFile)})
				}
			}
		}
	}()
}

func connKey(proto, a string, ap int, b string, bp int) string {
	return proto + "|" + a + "|" + strconv.Itoa(ap) + "|" + b + "|" + strconv.Itoa(bp)
}

// ipsEvent takes one of Suricata's events.
func (e *Engine) ipsEvent(ev ips.Event) {
	now := time.Now()
	e.ips.mu.Lock()
	defer e.ips.mu.Unlock()
	if ev.Alert == nil {
		if e.ips.apps == nil {
			e.ips.apps = map[string]appSeen{}
		}
		if len(e.ips.apps) > 100000 {
			for k, v := range e.ips.apps {
				if now.Sub(v.at) > appTTL {
					delete(e.ips.apps, k)
				}
			}
		}
		seen := appSeen{app: ev.App, host: ev.Host, at: now}
		e.ips.apps[connKey(ev.Proto, ev.Src, ev.SrcPort, ev.Dst, ev.DstPort)] = seen
		e.ips.apps[connKey(ev.Proto, ev.Dst, ev.DstPort, ev.Src, ev.SrcPort)] = seen
		return
	}
	// One alert per rule and source in ten minutes.
	key := strconv.FormatUint(ev.Alert.SID, 10) + "|" + ev.Src
	if t, ok := e.ips.alerted[key]; ok && now.Sub(t) < 10*time.Minute {
		return
	}
	if e.ips.alerted == nil || len(e.ips.alerted) > 10000 {
		e.ips.alerted = map[string]time.Time{}
	}
	e.ips.alerted[key] = now
	sev := events.SevInfo
	switch ev.Alert.Severity {
	case 1:
		sev = events.SevError
	case 2:
		sev = events.SevWarn
	}
	verb := "seen"
	if ev.Alert.Action == "blocked" {
		verb = "blocked"
	}
	e.bus.Publish(events.Event{Kind: events.KindAnomaly, Time: now, Source: "ips",
		Payload: events.AnomalyPayload{Severity: string(sev),
			Message: fmt.Sprintf("IPS %s: %s (sid %d) %s %s:%d -> %s:%d", verb, ev.Alert.Signature, ev.Alert.SID,
				strings.ToUpper(ev.Proto), ev.Src, ev.SrcPort, ev.Dst, ev.DstPort)}})
}

// appOf names the application Suricata recognised on a connection.
func (e *Engine) appOf(proto, a string, ap int, b string, bp int) (app, host string) {
	e.ips.mu.Lock()
	defer e.ips.mu.Unlock()
	if s, ok := e.ips.apps[connKey(proto, a, ap, b, bp)]; ok && time.Since(s.at) < appTTL {
		return s.app, s.host
	}
	return "", ""
}
