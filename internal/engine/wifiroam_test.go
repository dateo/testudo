package engine

import (
	"context"
	"strings"
	"testing"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
)

// TestRoamingHint: members of a group on overlapping 2.4 GHz channels get
// a hint in Health; 1 and 6 do not overlap.
func TestRoamingHint(t *testing.T) {
	s, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	mk := func(e model.Entity) string {
		t.Helper()
		out, err := s.Create(ctx, "t", e)
		if err != nil {
			t.Fatal(err)
		}
		return out.GetMeta().ID
	}
	site := mk(&model.Site{Meta: model.Meta{Name: "hq"}})
	psk := mk(&model.Credential{Meta: model.Meta{Name: "psk"}, Type: "psk", ValueSet: true})
	radios := map[string]string{}
	member := func(name string, channel int) string {
		node := mk(&model.ClusterNode{Meta: model.Meta{Name: name}, Site: model.Ref[model.Site]{ID: site}, Hostname: name, Address: "10.0.0.1"})
		at := model.NodeScope(node)
		radios[name] = mk(&model.WiFiRadio{Meta: model.Meta{Name: name + "-radio", Scope: at}, Enabled: true, Device: "wlan0", Band: "2.4ghz", Channel: channel, Country: "DE"})
		mk(&model.WiFiNetwork{Meta: model.Meta{Name: name + "-corp", Scope: at}, Enabled: true, Radio: model.Ref[model.WiFiRadio]{ID: radios[name]},
			SSID: "corp", Security: "wpa2", Credential: model.Ref[model.Credential]{ID: psk}})
		return node
	}
	fw1, _ := member("fw1", 1), member("fw2", 3)
	var nets []model.Ref[model.WiFiNetwork]
	for _, e := range s.Current().List(model.KindWiFiNetwork) {
		nets = append(nets, model.Ref[model.WiFiNetwork]{ID: e.GetMeta().ID})
	}
	mk(&model.WiFiRoamingGroup{Meta: model.Meta{Name: "corp", Scope: model.SiteScope(site)}, Enabled: true, Networks: nets})

	if h := roamingHint(s.Current(), site, fw1); !strings.Contains(h, "channel 1 here and 3 on fw2-corp overlap") {
		t.Errorf("overlap: %q", h)
	}
	e, _ := s.Current().Get(model.KindWiFiRadio, radios["fw2"])
	r := e.(*model.WiFiRadio)
	r.Channel = 6
	if _, err := s.Update(ctx, "t", r, r.Version); err != nil {
		t.Fatal(err)
	}
	if h := roamingHint(s.Current(), site, fw1); h != "" {
		t.Errorf("1 and 6: %q", h)
	}
}
