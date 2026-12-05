package engine

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/tsdb"
	"github.com/dateo/testudo/internal/wlc"
)

// Wireless controllers (network devices ADR N9): each enabled controller
// that applies to this node is read on its interval, read only, and its
// newest answer kept for the access point views and the checks.

type wlcState struct {
	mu    sync.Mutex
	snaps map[string]wlc.Snapshot // controller id -> newest read
	last  map[string]time.Time
}

func (e *Engine) wlcLoop(ctx context.Context) {
	if e.conf.store == nil {
		return
	}
	e.wlc.mu.Lock()
	e.wlc.snaps, e.wlc.last = map[string]wlc.Snapshot{}, map[string]time.Time{}
	e.wlc.mu.Unlock()
	e.wg.Add(1)
	go func() {
		defer e.wg.Done()
		tick := time.NewTicker(15 * time.Second)
		defer tick.Stop()
		for {
			e.readControllers(ctx)
			// The node's own access point: its clients over the day and
			// its entry in Health.
			e.recordLocalAP(time.Now())
			e.checkWiFi()
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			}
		}
	}()
}

func (e *Engine) readControllers(ctx context.Context) {
	st := e.conf.store.Current()
	site, node := e.locate(st)
	seen := map[string]bool{}
	for _, o := range st.List(model.KindWirelessController) {
		c := o.(*model.WirelessController)
		if !c.Enabled || !model.AppliesTo(o, site, node) {
			continue
		}
		seen[c.ID] = true
		every := time.Minute
		if d, err := time.ParseDuration(c.Every); err == nil && d >= 30*time.Second {
			every = d
		}
		e.wlc.mu.Lock()
		due := time.Since(e.wlc.last[c.ID]) >= every
		if due {
			e.wlc.last[c.ID] = time.Now()
		}
		e.wlc.mu.Unlock()
		if !due {
			continue
		}
		snap, err := e.readController(ctx, c)
		snap.Controller = c.Name
		if err == nil && e.tsdb != nil {
			// Clients per access point over time (the access point's day).
			var samples []tsdb.Sample
			for _, ap := range snap.APs {
				samples = append(samples, tsdb.Sample{Name: "ap_clients", Labels: tsdb.Labels{"ap": ap.MAC}, Value: float64(ap.Clients)})
			}
			_ = e.tsdb.Record(time.Now(), samples...)
		}
		if err != nil {
			snap.Error = err.Error()
			e.credLog("wireless controller "+c.Name, err)
		}
		e.wlc.mu.Lock()
		if err != nil {
			// The last good answer stays, with the error beside it.
			if old, ok := e.wlc.snaps[c.ID]; ok {
				old.Error = snap.Error
				snap = old
			}
		}
		e.wlc.snaps[c.ID] = snap
		e.wlc.mu.Unlock()
	}
	e.wlc.mu.Lock()
	for id := range e.wlc.snaps {
		if !seen[id] {
			delete(e.wlc.snaps, id)
		}
	}
	e.wlc.mu.Unlock()
}

func (e *Engine) readController(ctx context.Context, c *model.WirelessController) (wlc.Snapshot, error) {
	pass, err := e.credentialValue(c.Password.ID)
	if err != nil {
		return wlc.Snapshot{}, err
	}
	e.conf.creds.use(c.Password.ID)
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	switch c.Type {
	case "unifi":
		u := wlc.UniFi{BaseURL: c.URL, Site: c.Site, Username: c.Username, Password: pass, HTTP: pinnedClient(c.TLSFingerprint)}
		return u.Read(ctx)
	}
	return wlc.Snapshot{}, errors.New("controller type " + c.Type + " is not read")
}

// pinnedClient trusts exactly the certificate with this SHA-256 (hex) when
// one is given, else the system's CAs.
func pinnedClient(pin string) *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	if pin = strings.ToLower(strings.TrimSpace(pin)); pin != "" {
		tr.TLSClientConfig = &tls.Config{
			// The chain is not checked against CAs: the pin is the trust.
			InsecureSkipVerify: true,
			VerifyConnection: func(cs tls.ConnectionState) error {
				if len(cs.PeerCertificates) == 0 {
					return errors.New("the controller sent no certificate")
				}
				sum := sha256.Sum256(cs.PeerCertificates[0].Raw)
				if hex.EncodeToString(sum[:]) != pin {
					return errors.New("the controller's certificate does not match its pinned fingerprint")
				}
				return nil
			},
		}
	}
	return &http.Client{Timeout: 30 * time.Second, Transport: tr}
}

// Controllers are the newest reads of every controller, by name.
func (e *Engine) Controllers() []wlc.Snapshot {
	e.wlc.mu.Lock()
	defer e.wlc.mu.Unlock()
	out := make([]wlc.Snapshot, 0, len(e.wlc.snaps)+1)
	for _, s := range e.wlc.snaps {
		out = append(out, s)
	}
	if local, ok := e.LocalAP(); ok {
		out = append(out, local)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Controller < out[j].Controller })
	return out
}
