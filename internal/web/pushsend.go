package web

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/dateo/testudo/internal/events"
	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/pam"
	"github.com/dateo/testudo/internal/push"
	"github.com/dateo/testudo/internal/pushrelay"
)

// Sending pushes (ADR 0042, M2). Who is told what follows the notices:
// a phone gets a push when GET /api/v1/me/notices has something newer for
// its user than what the phone was last told about. The push itself is
// content-free (internal/push); the app fetches the notices.
//
// A round runs after every access event and every pushTick (for "ending
// soon"), on the node that does the cluster's chores only, so a phone is
// not told twice. What each phone was told is kept in memory: after a
// restart the first round only takes note.

const pushTick = 30 * time.Second

// pushSender is the push relay's client (internal/pushrelay); tests
// replace it. A push.Device's Token is a relay handle here, never an APNs
// token.
type pushSender interface {
	Send(ctx context.Context, d push.Device, collapse string) push.Result
	SendActivity(ctx context.Context, d push.Device, a push.Activity) push.Result
	Handle(ctx context.Context, token, environment, kind string) (string, int, error)
}

type pushState struct {
	mu   sync.Mutex
	told map[string]string // device ID -> newest notice ID it was told about
	// activity is what each phone's Live Activity was last pushed.
	activity map[string]string
	// sender and the relay URL it was made for.
	sender pushSender
	cfgKey string
	// newSender makes a sender for a relay and config reads the node
	// settings; tests replace them.
	newSender func(ctx context.Context, url string) (pushSender, error)
	config    func() (string, bool, error)
	lastErr   string
}

// pushLoop runs rounds until ctx ends: after access events, after alerts
// the alert log kept (kick), and every pushTick.
func (s *Server) pushLoop(ctx context.Context, kick <-chan struct{}) {
	sub := s.Engine.Bus().SubscribeKinds(events.KindAnomaly)
	defer sub.Close()
	t := time.NewTicker(pushTick)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case ev, ok := <-sub.C():
			if !ok {
				return
			}
			if ev.Source != "pam" {
				continue
			}
		case <-kick:
		case <-t.C:
		}
		s.pushRound(ctx, time.Now())
	}
}

// pushRelayEntry keeps the node's registration with the relay in the
// secret store, shared by the members of a cluster.
const pushRelayEntry = "push-relay-node"

type pushRelayDoc struct {
	URL    string `json:"url"`
	NodeID string `json:"node_id"`
	Secret string `json:"secret"`
}

// relayClient is the relay's client with this node's registration; the
// node registers when it has none for this relay.
func (s *Server) relayClient(ctx context.Context, url string) (pushSender, error) {
	sec := s.Engine.LocalSecrets()
	if sec == nil {
		return nil, errors.New("no secret store")
	}
	var doc pushRelayDoc
	if raw, err := sec.Get(pushRelayEntry); err == nil {
		_ = json.Unmarshal(raw, &doc)
	}
	c := &pushrelay.Client{URL: url}
	if doc.URL != url || doc.NodeID == "" {
		id, secret, err := c.Register(ctx)
		if err != nil {
			return nil, err
		}
		doc = pushRelayDoc{URL: url, NodeID: id, Secret: secret}
		b, _ := json.Marshal(doc)
		if err := sec.Put(pushRelayEntry, b); err != nil {
			return nil, err
		}
		log.Printf("push: registered with the relay %s as %s", url, id)
	}
	c.NodeID, c.Secret = doc.NodeID, doc.Secret
	return c, nil
}

// forgetRelay drops the node's registration: the relay no longer knows it.
func (s *Server) forgetRelay() {
	if sec := s.Engine.LocalSecrets(); sec != nil && sec.Has(pushRelayEntry) {
		_ = sec.Delete(pushRelayEntry)
	}
	s.push.mu.Lock()
	s.push.sender, s.push.cfgKey = nil, ""
	s.push.mu.Unlock()
}

// pushConfigured is the sender for the node settings, or nil while push is
// off, no relay is set or the relay cannot be reached.
func (s *Server) pushConfigured(ctx context.Context) pushSender {
	p := &s.push
	read := p.config
	if read == nil {
		read = s.Engine.PushRelay
	}
	url, ok, err := read()
	p.mu.Lock()
	if err != nil || !ok {
		if err != nil && err.Error() != p.lastErr {
			log.Printf("push: off: %v", err)
		}
		if err != nil {
			p.lastErr = err.Error()
		}
		p.sender, p.cfgKey = nil, ""
		p.mu.Unlock()
		return nil
	}
	if p.sender != nil && p.cfgKey == url {
		defer p.mu.Unlock()
		return p.sender
	}
	mk := p.newSender
	p.mu.Unlock()
	if mk == nil {
		mk = s.relayClient
	}
	snd, err := mk(ctx, url)
	p.mu.Lock()
	defer p.mu.Unlock()
	if err != nil {
		if err.Error() != p.lastErr {
			log.Printf("push: off: %v", err)
		}
		p.lastErr = err.Error()
		return nil
	}
	p.sender, p.cfgKey, p.lastErr = snd, url, ""
	log.Printf("push: through the relay %s", url)
	return snd
}

// relayHandle trades a phone's APNs token for the relay's handle; the
// node registers again once when the relay no longer knows it.
func (s *Server) relayHandle(ctx context.Context, token, environment, kind string) (string, error) {
	for try := 0; try < 2; try++ {
		snd := s.pushConfigured(ctx)
		if snd == nil {
			return "", errors.New("the push relay is not set up or cannot be reached")
		}
		h, status, err := snd.Handle(ctx, token, environment, kind)
		if status == http.StatusUnauthorized {
			s.forgetRelay()
			continue
		}
		return h, err
	}
	return "", errors.New("the push relay does not take this node")
}

// deviceSubject is who a phone acts as now, as its tokens would: false for
// a disabled device or a user who may no longer sign in.
func (s *Server) deviceSubject(dev *model.MobileDevice) (pam.Subject, identity.Principal, bool) {
	if dev.Disabled {
		return pam.Subject{}, identity.Principal{}, false
	}
	var ld mobileLoginDoc
	if !s.shared.get(mobileLoginEntry+dev.ID, &ld) {
		return pam.Subject{}, identity.Principal{}, false
	}
	st := s.modelState()
	if u := identity.UserFor(st, ld.Login); u == nil || u.ID != dev.User.ID {
		return pam.Subject{}, identity.Principal{}, false
	}
	p, err := identity.Resolve(st, ld.Login)
	if err != nil || !consoleAccess(p) {
		return pam.Subject{}, identity.Principal{}, false
	}
	return pam.Subject{Name: p.Name, Role: p.LegacyRole(), Device: dev.ID}, p, true
}

// pushRound tells every registered phone with something new.
func (s *Server) pushRound(ctx context.Context, now time.Time) {
	if !s.Engine.LeadsCluster() {
		return
	}
	snd := s.pushConfigured(ctx)
	sec := s.Engine.LocalSecrets()
	st := s.modelState()
	if snd == nil || sec == nil || st == nil {
		return
	}
	var a *pam.Activity
	m := s.accessManager()
	if m != nil {
		act, err := m.Activity(ctx, 200)
		if err != nil {
			log.Printf("push: reading the access log: %v", err)
			return
		}
		a = &act
	}
	p := &s.push
	for _, obj := range st.List(model.KindMobileDevice) {
		dev := obj.(*model.MobileDevice)
		raw, err := sec.Get(mobilePushEntry + dev.ID)
		if err != nil {
			continue // not registered
		}
		var reg mobilePushDoc
		if json.Unmarshal(raw, &reg) != nil {
			continue
		}
		subj, principal, ok := s.deviceSubject(dev)
		if !ok {
			continue
		}
		p.mu.Lock()
		told, known := p.told[dev.ID]
		p.mu.Unlock()
		var news []notice
		if a != nil {
			news = accessNotices(*a, subj, now)
		}
		news = finishNotices(append(news, s.alertNotices(principal, now)...), told)
		if len(news) == 0 {
			if !known {
				p.setTold(dev.ID, "")
			}
			continue
		}
		newest := news[0].ID
		if !known {
			p.setTold(dev.ID, newest) // first round since the start: only take note
			continue
		}
		res := snd.Send(ctx, push.Device{Token: reg.Handle}, newest)
		switch {
		case res.OK:
			p.setTold(dev.ID, newest)
		case res.Gone:
			log.Printf("push: %s no longer takes pushes (%s); its registration goes", dev.ID, res.Reason)
			s.forgetPush(dev.ID)
		default:
			log.Printf("push: to %s failed: %d %s", dev.ID, res.Status, res.Reason)
		}
	}
	if m != nil {
		if ov, err := m.Overview(ctx); err == nil {
			s.activityRound(ctx, snd, m, ov, st)
		}
	}
}

func (p *pushState) setTold(device, id string) {
	p.mu.Lock()
	if p.told == nil {
		p.told = map[string]string{}
	}
	p.told[device] = id
	p.mu.Unlock()
}
