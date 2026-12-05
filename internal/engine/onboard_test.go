package engine

import (
	"context"
	"strings"
	"testing"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
)

func TestDeviceCertName(t *testing.T) {
	if got := deviceCertName("ana@example.com", "0A:1B:2C:3D:4E:5F"); !strings.HasPrefix(got, "ana-example.com-") || len(got) > 64 {
		t.Errorf("deviceCertName = %q", got)
	}
	long := strings.Repeat("x", 200)
	if got := deviceCertName(long, "abcdef0123456789"); len(got) != 59 {
		t.Errorf("a long name is %d long: %q", len(got), got)
	}
	if deviceCertRefused(nil, "ab") != "" || deviceCertRefused(nil, "") != "" {
		t.Error("no model refuses nothing")
	}
}

// TestDeletedDeviceCertFromTheRecord: a change event names a deleted
// device certificate without its fields; its serial, which the
// revocation needs, comes from the change's record.
func TestDeletedDeviceCertFromTheRecord(t *testing.T) {
	ctx := context.Background()
	store, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	mk := func(e model.Entity, scope model.Scope) string {
		t.Helper()
		e.GetMeta().Scope = scope
		out, err := store.Create(ctx, "t", e)
		if err != nil {
			t.Fatal(err)
		}
		return out.GetMeta().ID
	}
	site := mk(&model.Site{Meta: model.Meta{Name: "hq"}}, model.ScopeGlobal)
	node := mk(&model.ClusterNode{Meta: model.Meta{Name: "fw1"}, Site: model.Ref[model.Site]{ID: site}, Hostname: "fw1", Address: "10.255.0.1"}, model.ScopeGlobal)
	radio := mk(&model.WiFiRadio{Meta: model.Meta{Name: "radio0"}, Device: "wlan0", Band: "2.4ghz", Channel: 6, Country: "DE"}, model.NodeScope(node))
	network := mk(&model.WiFiNetwork{Meta: model.Meta{Name: "corp"}, SSID: "Corp", Security: "open", Radio: model.Ref[model.WiFiRadio]{ID: radio}}, model.NodeScope(node))
	user := mk(&model.User{Meta: model.Meta{Name: "ana"}, Username: "ana", Source: "local"}, model.ScopeGlobal)
	id := mk(&model.DeviceCertificate{Meta: model.Meta{Name: "ana-5746fc32"}, User: model.Ref[model.User]{ID: user},
		Network: model.Ref[model.WiFiNetwork]{ID: network}, Serial: "5746fc32a5657769"}, model.ScopeGlobal)

	events, cancel := store.Subscribe(4)
	defer cancel()
	cur, _ := store.Current().Get(model.KindDeviceCertificate, id)
	if _, err := store.Commit(ctx, "t", "", []confstore.Op{{Type: confstore.OpDelete, Kind: model.KindDeviceCertificate, ID: id, IfMatch: cur.GetMeta().Version}}); err != nil {
		t.Fatal(err)
	}
	ev := <-events
	if len(ev.Changes) != 1 || len(ev.Changes[0].Before) != 0 {
		t.Fatalf("the event: %+v", ev)
	}
	rec, err := store.RecordAt(ev.Index)
	if err != nil {
		t.Fatal(err)
	}
	dc := deletedDeviceCert(&rec, id)
	if dc == nil || dc.Serial != "5746fc32a5657769" || dc.User.ID != user {
		t.Fatalf("deletedDeviceCert = %+v", dc)
	}
	if deletedDeviceCert(&rec, "other") != nil {
		t.Error("another id was found")
	}
}
