package engine

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/noahzmr/testudo/internal/confstore"
	"github.com/noahzmr/testudo/internal/lanid"
	"github.com/noahzmr/testudo/internal/model"
	"github.com/noahzmr/testudo/internal/secrets"
)

// TestVouchersAndSignIn: a batch's codes are good from their first use for
// their duration, recorded once; a device that signs in is in the portal's
// run-time content.
func TestVouchersAndSignIn(t *testing.T) {
	dir := t.TempDir()
	store, err := confstore.Open(filepath.Join(dir, "config"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	ctx := context.Background()
	zone := &model.Zone{Meta: model.Meta{ID: "00000000-0000-4000-8000-000000000001", Name: "guest"}, DefaultAction: "drop"}
	p := &model.CaptivePortal{Meta: model.Meta{ID: "00000000-0000-4000-8000-000000000002", Name: "guests"}, Enabled: true,
		Zones: []model.Ref[model.Zone]{{ID: zone.ID}}, Methods: []string{"vouchers"}}
	b := &model.VoucherBatch{Meta: model.Meta{ID: "00000000-0000-4000-8000-000000000003", Name: "lobby"}, Enabled: true,
		Portal: model.Ref[model.CaptivePortal]{ID: p.ID}, Count: 5, Duration: "1h", Devices: 2, ValidUntil: "2099-12-31"}
	for _, o := range []model.Entity{zone, p, b} {
		if _, err := store.Create(ctx, "test", o); err != nil {
			t.Fatal(err)
		}
	}
	e := &Engine{}
	e.conf.store, e.conf.secrets = store, secrets.Store{Dir: filepath.Join(dir, "secrets")}
	e.lan.m = lanid.New("")
	codes, err := e.VoucherCodes(b.ID)
	if err != nil || len(codes) != 5 {
		t.Fatalf("codes: %v %v", codes, err)
	}
	now := time.Now()
	v, err := e.UseVoucher(store.Current(), p.ID, strings.ToLower(codes[2].Code), now)
	if err != nil || v.Devices != 2 || !v.Until.Equal(now.Add(time.Hour)) {
		t.Fatalf("use: %+v %v", v, err)
	}
	// Later uses keep the first use's end.
	if v2, err := e.UseVoucher(store.Current(), p.ID, codes[2].Code, now.Add(30*time.Minute)); err != nil || !v2.Until.Equal(v.Until.Truncate(time.Second)) && v2.Until.Sub(v.Until) > time.Second {
		t.Errorf("second use: %+v %v", v2, err)
	}
	if _, err := e.UseVoucher(store.Current(), p.ID, codes[2].Code, now.Add(2*time.Hour)); err == nil {
		t.Error("a used-up voucher worked")
	}
	if _, err := e.UseVoucher(store.Current(), p.ID, "ABCDE-FGHJK", now); err == nil {
		t.Error("an unknown code worked")
	}
	if c, _ := e.VoucherCodes(b.ID); c[2].FirstUse.IsZero() || !c[0].FirstUse.IsZero() {
		t.Errorf("first uses: %+v", c)
	}
	if err := e.PortalSignIn(p.ID, "10.0.0.5", v.User, nil, time.Hour); err != nil {
		t.Fatal(err)
	}
	if _, ok := e.PortalSession(p.ID, "10.0.0.5"); !ok || len(e.PortalDevices(p.ID, v.User)) != 1 {
		t.Error("the sign-in is not there")
	}
	e.cfgElementsCheck(t, store.Current(), p.ID, "10.0.0.5")
	e.PortalSignOut(p.ID, "10.0.0.5")
	if _, ok := e.PortalSession(p.ID, "10.0.0.5"); ok {
		t.Error("signed out, still there")
	}
}

func (e *Engine) cfgElementsCheck(t *testing.T, st *confstore.State, portalID, addr string) {
	t.Helper()
	out := map[string][]string{}
	for _, en := range e.lan.m.List() {
		if en.Source == lanid.SourcePortal {
			out[en.NAS] = append(out[en.NAS], en.Address)
		}
	}
	if len(out[portalID]) != 1 || out[portalID][0] != addr {
		t.Errorf("portal content: %v", out)
	}
}
