package engine

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/dateo/testudo/internal/mdm"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/posture"
)

// Device posture from an MDM (docs/decisions/0044-mdm-posture.md): when a
// phone reports the serial number its MDM pushed to the app, Testudo asks
// the enabled MDM connections about it and keeps what they say next to
// the phone's report; posture.Read hands that to every check. A record
// counts only when it belongs to the phone's own user and no other
// paired phone claims the serial number.

const (
	// mdmEvery is how often one device is looked up when its phone
	// reports; the leader looks up every device every mdmRefresh.
	mdmEvery   = 5 * time.Minute
	mdmRefresh = 15 * time.Minute
)

// mdmState is the engine's MDM clients (they keep their tokens) and when
// each device was looked up last.
type mdmState struct {
	mu      sync.Mutex
	clients map[string]mdmClient
	asked   map[string]time.Time
	running bool
	// newClient makes a connection's client; tests replace it.
	newClient func(*model.MDMConnection, string, *http.Client) (mdm.Client, error)
}

type mdmClient struct {
	key    string // the connection's settings and secret it was made with
	client mdm.Client
}

// mdmClientFor is the client of a connection, made again when its
// settings or secret changed.
func (e *Engine) mdmClientFor(c *model.MDMConnection) (mdm.Client, error) {
	secret, err := e.credentialValue(c.Credential.ID)
	if err != nil {
		return nil, err
	}
	key := strings.Join([]string{c.Type, c.TenantID, c.URL, c.ClientID, c.ComplianceGroup, secret}, "\x00")
	m := &e.mdm
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.clients == nil {
		m.clients = map[string]mdmClient{}
	}
	if have, ok := m.clients[c.ID]; ok && have.key == key {
		return have.client, nil
	}
	mk := m.newClient
	if mk == nil {
		mk = mdm.New
	}
	cl, err := mk(c, secret, nil)
	if err != nil {
		return nil, err
	}
	m.clients[c.ID] = mdmClient{key, cl}
	e.conf.creds.use(c.Credential.ID)
	return cl, nil
}

// CheckMDM looks up a device's serial number in the MDM connections and
// keeps the answer, at most every mdmEvery unless force.
func (e *Engine) CheckMDM(ctx context.Context, deviceID string, force bool) {
	if e.conf.store == nil {
		return
	}
	e.checkMDM(ctx, e.conf.store.Current(), deviceID, force)
}

func (e *Engine) checkMDM(ctx context.Context, st gateState, deviceID string, force bool) {
	m := &e.mdm
	m.mu.Lock()
	if m.asked == nil {
		m.asked = map[string]time.Time{}
	}
	if !force && time.Since(m.asked[deviceID]) < mdmEvery {
		m.mu.Unlock()
		return
	}
	m.asked[deviceID] = time.Now()
	m.mu.Unlock()

	state, ok := e.judgeMDM(ctx, st, deviceID)
	if !ok {
		posture.ForgetMDM(e.conf.secrets, deviceID)
		return
	}
	if err := posture.WriteMDM(e.conf.secrets, state); err != nil {
		log.Printf("mdm: keeping what the MDM said about %s: %v", deviceID, err)
	}
}

// judgeMDM is what the MDM connections say about a device now; false
// when the device reports no serial number (or is gone).
func (e *Engine) judgeMDM(ctx context.Context, st gateState, deviceID string) (posture.MDMState, bool) {
	obj, ok := st.Get(model.KindMobileDevice, deviceID)
	if !ok {
		return posture.MDMState{}, false
	}
	dev := obj.(*model.MobileDevice)
	rep, ok := posture.ReadReport(e.conf.secrets, deviceID)
	if !ok || rep.MDMSerial == "" {
		return posture.MDMState{}, false
	}
	serial := rep.MDMSerial
	out := posture.MDMState{Device: deviceID, Serial: serial, CheckedAt: time.Now().UTC()}
	if old, ok := posture.ReadMDM(e.conf.secrets, deviceID); ok && strings.EqualFold(old.Serial, serial) {
		out.Posture, out.Connection = old.Posture, old.Connection
	}
	settle := func(problem string) (posture.MDMState, bool) {
		out.Posture, out.Connection, out.Problem = nil, "", problem
		return out, true
	}
	if dev.Disabled {
		return settle("the device is disabled")
	}
	// One serial number, one phone: a second phone that claims it could
	// be a tampered app borrowing a colleague's device.
	for _, e2 := range st.List(model.KindMobileDevice) {
		other := e2.(*model.MobileDevice)
		if other.ID == deviceID || other.Disabled {
			continue
		}
		if r, ok := posture.ReadReport(e.conf.secrets, other.ID); ok && strings.EqualFold(r.MDMSerial, serial) {
			return settle(fmt.Sprintf("two paired devices claim serial %s (%s and %s)", serial, dev.Name, other.Name))
		}
	}
	uobj, ok := st.Get(model.KindUser, dev.User.ID)
	if !ok {
		return settle("the device's user is gone")
	}
	user := uobj.(*model.User)
	conns := []*model.MDMConnection{}
	for _, c := range st.List(model.KindMDMConnection) {
		if c := c.(*model.MDMConnection); c.Enabled {
			conns = append(conns, c)
		}
	}
	if len(conns) == 0 {
		return settle("no MDM connection is enabled")
	}
	slices.SortFunc(conns, func(a, b *model.MDMConnection) int { return strings.Compare(a.Name, b.Name) })
	var failed []string
	for _, c := range conns {
		cl, err := e.mdmClientFor(c)
		if err != nil {
			failed = append(failed, c.Name+": "+err.Error())
			continue
		}
		cctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		rec, err := cl.Lookup(cctx, serial)
		cancel()
		if err != nil {
			failed = append(failed, c.Name+": "+err.Error())
			continue
		}
		if rec == nil {
			continue
		}
		if !model.SameMDMUser(user, rec.User, rec.Email) {
			return settle(fmt.Sprintf("%s gives serial %s to %s, not to %s", c.Name, serial, firstOf(rec.User, rec.Email, "nobody"), user.Username))
		}
		p := rec.Posture(deviceID)
		out.Posture, out.Connection, out.Problem = &p, c.ID, ""
		return out, true
	}
	if len(failed) > 0 {
		// Keep what the MDM said before: it goes stale by its own age,
		// and then the step fails (fail closed).
		out.Problem = "the MDM could not be asked: " + strings.Join(failed, "; ")
		return out, true
	}
	return settle(fmt.Sprintf("no MDM knows serial %s", serial))
}

func firstOf(s ...string) string {
	for _, v := range s {
		if v != "" {
			return v
		}
	}
	return ""
}

// refreshMDM looks up again every device that reports a serial number,
// so a device that falls out of compliance is paused without waiting for
// its phone. The leader runs it every mdmRefresh; one run at a time.
func (e *Engine) refreshMDM(ctx context.Context) {
	m := &e.mdm
	m.mu.Lock()
	if m.running {
		m.mu.Unlock()
		return
	}
	m.running = true
	m.mu.Unlock()
	defer func() { m.mu.Lock(); m.running = false; m.mu.Unlock() }()
	st := e.conf.store.Current()
	if len(st.List(model.KindMDMConnection)) == 0 {
		return
	}
	for _, d := range st.List(model.KindMobileDevice) {
		if ctx.Err() != nil {
			return
		}
		if r, ok := posture.ReadReport(e.conf.secrets, d.GetMeta().ID); ok && r.MDMSerial != "" {
			e.CheckMDM(ctx, d.GetMeta().ID, true)
		}
	}
}

// testMDM tries a connection for the credential page's Test: it logs in
// and asks about a serial number no device has.
func (e *Engine) testMDM(ctx context.Context, c *model.MDMConnection) error {
	cl, err := e.mdmClientFor(c)
	if err != nil {
		return err
	}
	_, err = cl.Lookup(ctx, "TESTUDOCHECK0")
	return err
}
