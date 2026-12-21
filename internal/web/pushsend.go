package web

import (
	"context"
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/dateo/testudo/internal/events"
	"github.com/dateo/testudo/internal/identity"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/pam"
	"github.com/dateo/testudo/internal/push"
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

// pushSender is push.Sender; tests replace it.
type pushSender interface {
	Send(ctx context.Context, d push.Device, collapse string) push.Result
}

type pushState struct {
	mu   sync.Mutex
	told map[string]string // device ID -> newest notice ID it was told about
	// activity is what each phone's Live Activity was last pushed.
	activity map[string]string
	// sender and the configuration it was made from.
	sender pushSender
	cfgKey string
	// newSender makes a sender and config reads the node settings; tests
	// replace them.
	newSender func(push.Config) (pushSender, error)
	config    func() (push.Config, bool, error)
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

// pushConfigured is the sender for the node settings, or nil while push is
// off or not set up.
func (s *Server) pushConfigured() pushSender {
	p := &s.push
	read := p.config
	if read == nil {
		read = s.Engine.PushConfig
	}
	cfg, ok, err := read()
	p.mu.Lock()
	defer p.mu.Unlock()
	if err != nil || !ok {
		if err != nil && err.Error() != p.lastErr {
			log.Printf("push: off: %v", err)
		}
		if err != nil {
			p.lastErr = err.Error()
		}
		p.sender, p.cfgKey = nil, ""
		return nil
	}
	key := cfg.KeyID + "|" + cfg.TeamID + "|" + cfg.Topic + "|" + string(cfg.Key)
	if p.sender != nil && p.cfgKey == key {
		return p.sender
	}
	mk := p.newSender
	if mk == nil {
		mk = func(c push.Config) (pushSender, error) { return push.New(c) }
	}
	snd, err := mk(cfg)
	if err != nil {
		if err.Error() != p.lastErr {
			log.Printf("push: off: %v", err)
		}
		p.lastErr = err.Error()
		return nil
	}
	p.sender, p.cfgKey, p.lastErr = snd, key, ""
	log.Printf("push: APNs on (key %s, team %s)", cfg.KeyID, cfg.TeamID)
	return snd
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
	snd := s.pushConfigured()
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
		res := snd.Send(ctx, push.Device{Token: reg.Token, Environment: reg.Environment}, newest)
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
