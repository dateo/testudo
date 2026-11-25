package engine

import (
	"crypto/rand"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/lanid"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/portal"
)

// Captive portals: a device that signs in is an entry of the LAN identity
// map (source "portal", reported by the portal), so it is a user on the
// network for its session, kept over a restart and shared with the HA
// partner; the packet filter lets the portal's entries through. The keys
// and the first use of vouchers are in the secret store, which a cluster
// replicates.

const (
	voucherKeyName = "portal-voucher-key"
	voucherUsePref = "portal-voucher-used-"
)

// NodeLocation is where this node is in the model.
func (e *Engine) NodeLocation(st *confstore.State) (siteID, nodeID string) { return e.locate(st) }

// PortalSignIn lets the device at addr through portal for d, as user.
func (e *Engine) PortalSignIn(portalID, addr, user string, groups []string, d time.Duration) error {
	if e.lan.m == nil {
		return errors.New("no map of users on the network")
	}
	now := time.Now()
	e.lan.m.Put(lanid.Entry{Address: addr, User: user, Groups: groups, Source: lanid.SourcePortal, NAS: portalID,
		Updated: now, Expires: now.Add(d)})
	// A device network access sent to registration is registered by this
	// sign-in, for as long as it lasts.
	go e.nacRegister(addr, user, now.Add(d).UTC())
	return nil
}

// PortalSignOut ends the session of the device at addr at a portal.
func (e *Engine) PortalSignOut(portalID, addr string) {
	// End, not Remove: the HA partner may hold a session of its own for
	// the device, from a sign-in while it held the addresses.
	if en, ok := e.PortalSession(portalID, addr); ok {
		e.lan.m.End(en.Address, en.User)
	}
}

// PortalSession is the sign-in of the device at addr at a portal.
func (e *Engine) PortalSession(portalID, addr string) (lanid.Entry, bool) {
	if e.lan.m == nil {
		return lanid.Entry{}, false
	}
	for _, en := range e.lan.m.List() {
		if en.Source == lanid.SourcePortal && en.NAS == portalID && en.Address == addr {
			return en, true
		}
	}
	return lanid.Entry{}, false
}

// PortalDevices are the devices signed in as user at a portal.
func (e *Engine) PortalDevices(portalID, user string) []lanid.Entry {
	if e.lan.m == nil {
		return nil
	}
	var out []lanid.Entry
	for _, en := range e.lan.m.List() {
		if en.Source == lanid.SourcePortal && en.NAS == portalID && en.User == user {
			out = append(out, en)
		}
	}
	return out
}

// VoucherKey is the cluster's key the voucher codes are made from. The
// member that does the cluster's chores makes it; the others get it
// through the replicated secret store.
func (e *Engine) VoucherKey() ([]byte, error) {
	if e.conf.secrets.Dir == "" {
		return nil, errors.New("no secret store")
	}
	if k, err := e.conf.secrets.Get(voucherKeyName); err == nil && len(k) == 32 {
		return k, nil
	}
	if !e.LeadsCluster() {
		return nil, errors.New("the cluster's voucher key has not reached this member yet")
	}
	k := make([]byte, 32)
	if _, err := rand.Read(k); err != nil {
		return nil, err
	}
	if err := e.conf.secrets.Put(voucherKeyName, k); err != nil {
		return nil, err
	}
	return k, nil
}

// VoucherCode is one code of a batch as the console shows it.
type VoucherCode struct {
	Code     string    `json:"code"`
	FirstUse time.Time `json:"first_use,omitzero"`
}

// VoucherCodes lists a batch's codes, for printing.
func (e *Engine) VoucherCodes(batchID string) ([]VoucherCode, error) {
	if e.conf.store == nil {
		return nil, errors.New("no configuration")
	}
	o, ok := e.conf.store.Current().Get(model.KindVoucherBatch, batchID)
	if !ok {
		return nil, fmt.Errorf("no voucher batch %s", batchID)
	}
	b := o.(*model.VoucherBatch)
	key, err := e.VoucherKey()
	if err != nil {
		return nil, err
	}
	out := make([]VoucherCode, b.Count)
	for i := range out {
		out[i].Code = portal.Voucher(key, b.ID, i)
		out[i].FirstUse, _ = e.voucherUsed(b.ID, i)
	}
	return out, nil
}

func (e *Engine) voucherUsed(batch string, i int) (time.Time, bool) {
	raw, err := e.conf.secrets.Get(voucherUsePref + batch + "-" + strconv.Itoa(i))
	if err != nil {
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339, string(raw))
	return t, err == nil
}

// Voucher is a code checked against a portal's batches.
type Voucher struct {
	Batch, User string
	Until       time.Time
	Devices     int
}

// UseVoucher finds code among the enabled batches of a portal and returns
// until when it is good, from its first use (recorded now if this is it).
func (e *Engine) UseVoucher(st *confstore.State, portalID, code string, now time.Time) (Voucher, error) {
	key, err := e.VoucherKey()
	if err != nil {
		return Voucher{}, err
	}
	for _, o := range st.List(model.KindVoucherBatch) {
		b := o.(*model.VoucherBatch)
		if !b.Enabled || b.Portal.ID != portalID {
			continue
		}
		i := portal.FindVoucher(key, b.ID, b.Count, code)
		if i < 0 {
			continue
		}
		d, err := time.ParseDuration(b.Duration)
		if err != nil {
			return Voucher{}, err
		}
		first, used := e.voucherUsed(b.ID, i)
		if !used {
			if b.ValidUntil != "" {
				if last, err := time.Parse("2006-01-02", b.ValidUntil); err == nil && now.After(last.Add(24*time.Hour)) {
					return Voucher{}, errors.New("this voucher can no longer be used")
				}
			}
			first = now
			if err := e.conf.secrets.Put(voucherUsePref+b.ID+"-"+strconv.Itoa(i), []byte(now.UTC().Format(time.RFC3339))); err != nil {
				return Voucher{}, err
			}
		}
		until := first.Add(d)
		if !now.Before(until) {
			return Voucher{}, errors.New("this voucher has run out")
		}
		return Voucher{Batch: b.Name, User: "voucher:" + portal.NormalizeCode(code), Until: until, Devices: max(b.Devices, 1)}, nil
	}
	return Voucher{}, errors.New("unknown voucher")
}
