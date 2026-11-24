package engine

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"log"
	"os"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/harender"
	"github.com/noahzmr/testudo/internal/hastage"
	"github.com/noahzmr/testudo/internal/lbrender"
)

// pairRole says whether this node is in an enabled HA pair and whether it
// holds the pair's virtual addresses now.
func (e *Engine) pairRole(st *confstore.State) (inPair, active bool) {
	site, node := e.locate(st)
	res, err := harender.Render(st, harender.Options{SiteID: site, NodeID: node})
	if err != nil || !res.Enabled {
		return false, false
	}
	active, _ = hastage.Active(res.VirtualIPs)
	return true, active
}

// acmeShareLoop keeps the ACME certificates of an HA pair on both nodes.
// The node that holds the pair's addresses is the only one ACME challenges
// reach, so only it orders (lbrender.Options.ACMEPassive); what its proxy
// obtained it copies into the secret store, which the cluster gives the
// partner, and every node's proxy serves the copies. When a node becomes
// or stops being the active one, or a copy arrives, its proxy is applied
// again (lbstage.Stage.Refresh). On every node that orders, a certificate
// that is still missing is ordered again (acmeRetry).
func (e *Engine) acmeShareLoop(ctx context.Context) {
	tick := time.NewTicker(10 * time.Second)
	defer tick.Stop()
	retry := newACMERetry()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		c := &e.conf
		if c.proxy == nil || c.apply == nil {
			continue
		}
		st := c.store.Current()
		if pair, active := e.pairRole(st); pair && active {
			e.copyACMECertificates(c.proxy.Applied())
		}
		if _, pending := c.apply.Pending(); pending {
			continue
		}
		if err := c.proxy.Refresh(ctx, st); err != nil {
			log.Printf("config: proxy after a role or certificate change: %v", err)
		}
		// A certificate the proxy could not obtain when it started is
		// ordered again only at its daily renewal check: start it again.
		if missing := c.proxy.MissingACME(); retry.due(len(missing) > 0, time.Now()) {
			log.Printf("config: no certificate for %v yet; the proxy is started again to order it", missing)
			if err := c.proxy.Restart(); err != nil {
				log.Printf("config: proxy restart: %v", err)
			}
		}
	}
}

// copyACMECertificates copies each certificate the proxy holds in its ACME
// stores into the secret store, where it differs from the copy there.
func (e *Engine) copyACMECertificates(res lbrender.Result) {
	sec := e.conf.secrets
	for _, c := range res.ACME {
		if len(c.Domains) == 0 {
			continue
		}
		raw, err := os.ReadFile(c.Store)
		if err != nil || len(raw) == 0 {
			continue
		}
		var store map[string]struct {
			Certificates []struct {
				Domain struct {
					Main string `json:"main"`
				} `json:"domain"`
				Certificate string `json:"certificate"`
				Key         string `json:"key"`
			} `json:"Certificates"`
		}
		if json.Unmarshal(raw, &store) != nil {
			continue
		}
		for _, got := range store[c.Resolver].Certificates {
			if got.Domain.Main != c.Domains[0] {
				continue
			}
			cert, err1 := base64.StdEncoding.DecodeString(got.Certificate)
			key, err2 := base64.StdEncoding.DecodeString(got.Key)
			if err1 != nil || err2 != nil || len(cert) == 0 || len(key) == 0 {
				continue
			}
			if old, err := sec.Get(lbrender.ACMECertRef(c.ID)); err == nil && bytes.Equal(old, cert) {
				continue
			}
			// The key first: a node that sees the certificate has its key.
			if err := sec.Put(lbrender.ACMEKeyRef(c.ID), key); err != nil {
				log.Printf("config: copy of certificate %s: %v", c.ID, err)
				continue
			}
			if err := sec.Put(lbrender.ACMECertRef(c.ID), cert); err != nil {
				log.Printf("config: copy of certificate %s: %v", c.ID, err)
				continue
			}
			log.Printf("config: the certificate for %s is shared with the HA partner", c.Domains[0])
		}
	}
}
