package wifistage

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dateo/testudo/internal/model"
)

// TestRenderEnterprise: an enterprise network asks the node's FreeRADIUS
// as its RADIUS client, reports accounting there, takes Disconnect and
// CoA on its DAS port, and puts a session into the bridge of the VLAN
// network access hands it. The shared secret is read from the secret
// store and hidden in the plan.
func TestRenderEnterprise(t *testing.T) {
	f := newFixture(t)
	r := f.radio(&model.WiFiRadio{Enabled: true, Device: "wlp7s0", Band: "2.4ghz", Channel: 6, Country: "DE"})
	staff := f.create(&model.Bridge{Meta: model.Meta{Name: "staff"}, Enabled: true, Device: "br-staff"}).GetMeta().ID
	iot := f.create(&model.Bridge{Meta: model.Meta{Name: "iot"}, Enabled: true, Device: "br-v30"}).GetMeta().ID
	secretID := f.create(&model.Credential{Meta: model.Meta{Name: "ap-radius"}, Type: "psk", ValueSet: true}).GetMeta().ID
	client := f.create(&model.RADIUSClient{Meta: model.Meta{Name: "this-ap"}, Enabled: true, Addresses: []string{"127.0.0.1"},
		Secret: model.Ref[model.Credential]{ID: secretID}, Vendor: "hostapd", CoA: true}).GetMeta().ID
	f.network(r, &model.WiFiNetwork{Meta: model.Meta{Name: "corp"}, Enabled: true, SSID: "Corp", Security: "wpa2-enterprise",
		RADIUS: model.Ref[model.RADIUSClient]{ID: client},
		VLANs:  []model.WiFiVLAN{{VID: 30, Bridge: model.Ref[model.Bridge]{ID: iot}}, {VID: 20, Bridge: model.Ref[model.Bridge]{ID: staff}}}})

	secret := func(id string) (string, error) {
		if id == secretID {
			return "s3cret-for-the-ap", nil
		}
		return "", errors.New("no value")
	}
	res, err := Render(f.state(), Options{NodeID: f.node, Dir: "/var/lib/testudo/wifi", Secret: secret})
	if err != nil {
		t.Fatal(err)
	}
	conf := res.Radios[0].Conf
	for _, want := range []string{"ieee8021x=1", "own_ip_addr=127.0.0.1", "auth_server_addr=127.0.0.1", "auth_server_port=1812",
		"auth_server_shared_secret=s3cret-for-the-ap", "acct_server_port=1813", "wpa_key_mgmt=WPA-EAP WPA-EAP-SHA256", "ieee80211w=1",
		"radius_das_port=3799", "radius_das_client=127.0.0.1 s3cret-for-the-ap", "dynamic_vlan=1",
		"vlan_file=/var/lib/testudo/wifi/wlp7s0.vlan"} {
		if !strings.Contains(conf, want+"\n") {
			t.Errorf("the configuration lacks %q:\n%s", want, conf)
		}
	}
	if strings.Contains(conf, "wpa_passphrase") || strings.Contains(conf, "wpa_key_mgmt=WPA-PSK") {
		t.Errorf("an enterprise network has a passphrase:\n%s", conf)
	}
	if got := res.Radios[0].VLANFiles["wlp7s0.vlan"]; !strings.Contains(got, "20 wlp7s0.20 br-staff\n30 wlp7s0.30 br-v30\n") {
		t.Errorf("VLAN file:\n%s", got)
	}

	// The plan shows no secret.
	s := &Stage{}
	raw, _ := (&Stage{Secret: secret}).Render(f.state())
	if red := string(s.Redact(raw)); strings.Contains(red, "s3cret") {
		t.Errorf("the plan shows the shared secret:\n%s", red)
	}

	// Without the secret store, or the secret, the network is refused.
	if _, err := Render(f.state(), Options{NodeID: f.node}); err == nil || !strings.Contains(err.Error(), "secret") {
		t.Errorf("no secret store: %v", err)
	}
}

func TestEnterpriseRefusals(t *testing.T) {
	for _, tc := range []struct {
		name   string
		client model.RADIUSClient
		want   string
	}{
		{"vendor", model.RADIUSClient{Enabled: true, Addresses: []string{"127.0.0.1"}, Vendor: "cisco"}, "vendor hostapd"},
		{"address", model.RADIUSClient{Enabled: true, Addresses: []string{"192.0.2.1"}, Vendor: "hostapd"}, "127.0.0.1"},
		{"disabled", model.RADIUSClient{Addresses: []string{"127.0.0.0/8"}, Vendor: "hostapd"}, "disabled"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			r := f.radio(&model.WiFiRadio{Enabled: true, Device: "wlp7s0", Band: "2.4ghz", Channel: 6, Country: "DE"})
			c := tc.client
			c.Name, c.Secret = "c", model.Ref[model.Credential]{ID: f.cred}
			id := f.create(&c).GetMeta().ID
			f.network(r, &model.WiFiNetwork{Enabled: true, SSID: "Corp", Security: "wpa3-enterprise", RADIUS: model.Ref[model.RADIUSClient]{ID: id}})
			_, err := Render(f.state(), Options{NodeID: f.node, Secret: func(string) (string, error) { return "x", nil }})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err %v, want %q", err, tc.want)
			}
		})
	}
}

// TestSyncVLANFiles: the files are written, kept when unchanged, and
// removed with the network.
func TestSyncVLANFiles(t *testing.T) {
	s := &Stage{Dir: t.TempDir()}
	r := Radio{Device: "wlp7s0", VLANFiles: map[string]string{"wlp7s0_1.vlan": "20 wlp7s0_1.20 br-staff\n"}}
	if changed, err := s.syncVLANFiles(r); err != nil || !changed {
		t.Fatalf("first write: %v %v", changed, err)
	}
	if changed, _ := s.syncVLANFiles(r); changed {
		t.Error("an unchanged file counted as a change")
	}
	if changed, _ := s.syncVLANFiles(Radio{Device: "wlp7s0"}); !changed {
		t.Error("removing the file is no change")
	}
	if _, err := os.Stat(filepath.Join(s.Dir, "wlp7s0_1.vlan")); !os.IsNotExist(err) {
		t.Error("the old file stayed")
	}
}
