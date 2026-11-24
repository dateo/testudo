package wlc

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// The controller's answers, written from the UniFi Network API's shapes
// (not recorded from a controller; all values made up): one access point
// with three radios and three wireless networks: Corp in network VLAN 20
// (new style: through networkconf_id), Guest with its VLAN on the WLAN
// itself (older controllers), Lab without a VLAN.
const (
	stDevice = `{"meta":{"rc":"ok"},"data":[
	 {"type":"usw","mac":"AA:00:00:00:00:01","name":"switch"},
	 {"type":"uap","mac":"F4:39:09:6E:51:00","name":"ap-floor2-01","model":"U6PRO","version":"6.6.55.15189","ip":"10.40.0.21","state":1,"num_sta":46,
	  "radio_table":[{"name":"ra0","radio":"ng","channel":6,"ht":"20"},{"name":"rai0","radio":"na","channel":36,"ht":"80"},{"name":"rax0","radio":"6e","channel":37,"ht":"160"}],
	  "radio_table_stats":[{"name":"ra0","radio":"ng","channel":6,"cu_total":64,"num_sta":12,"tx_power":14},
	   {"name":"rai0","radio":"na","channel":36,"cu_total":23,"num_sta":31,"tx_power":20},{"name":"rax0","radio":"6e","channel":"37","cu_total":4,"num_sta":3,"tx_power":21}],
	  "vap_table":[{"essid":"Corp","radio":"ng","num_sta":10,"wlanconf_id":"w1"},{"essid":"Corp","radio":"na","num_sta":24,"wlanconf_id":"w1"},
	   {"essid":"Guest","radio":"na","num_sta":9,"wlanconf_id":"w2"},{"essid":"Lab","radio":"ng","num_sta":0,"wlanconf_id":"w3"}],
	  "uplink":{"type":"wire","speed":2500,"full_duplex":true,"uplink_mac":"00:1B:21:AA:00:01","uplink_remote_port":21}}]}`
	stWLAN = `{"meta":{"rc":"ok"},"data":[{"_id":"w1","name":"Corp","enabled":true,"networkconf_id":"n20"},
	 {"_id":"w2","name":"Guest","enabled":true,"vlan_enabled":true,"vlan":"99"},{"_id":"w3","name":"Lab","enabled":true,"networkconf_id":"n0"}]}`
	stNets = `{"meta":{"rc":"ok"},"data":[{"_id":"n20","name":"Clients","vlan_enabled":true,"vlan":20},{"_id":"n0","name":"LAN","purpose":"corporate"}]}`
)

// controller serves the API as UniFi OS does (os) or a classic controller.
func controller(t *testing.T, os bool, user, pass string) *httptest.Server {
	prefix := ""
	if os {
		prefix = "/proxy/network"
	}
	mux := http.NewServeMux()
	login := func(w http.ResponseWriter, r *http.Request) {
		var in map[string]string
		json.NewDecoder(r.Body).Decode(&in)
		if in["username"] != user || in["password"] != pass {
			http.Error(w, `{"meta":{"rc":"error","msg":"api.err.Invalid"}}`, http.StatusUnauthorized)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "TOKEN", Value: "t", Path: "/"})
		w.Header().Set("X-CSRF-Token", "csrf-1")
		w.Write([]byte(`{"meta":{"rc":"ok"},"data":[]}`))
	}
	if os {
		mux.HandleFunc("POST /api/auth/login", login)
		mux.HandleFunc("POST /api/auth/logout", func(w http.ResponseWriter, r *http.Request) {})
	} else {
		mux.HandleFunc("POST /api/login", login)
		mux.HandleFunc("POST /api/logout", func(w http.ResponseWriter, r *http.Request) {})
	}
	serve := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if c, err := r.Cookie("TOKEN"); err != nil || c.Value != "t" {
				http.Error(w, "login first", http.StatusUnauthorized)
				return
			}
			if os && r.Header.Get("X-CSRF-Token") != "csrf-1" {
				http.Error(w, "csrf", http.StatusForbidden)
				return
			}
			if r.Method != http.MethodGet {
				t.Errorf("%s %s: the reader changes nothing", r.Method, r.URL.Path)
			}
			w.Write([]byte(body))
		}
	}
	mux.HandleFunc(prefix+"/api/s/default/stat/device", serve(stDevice))
	mux.HandleFunc(prefix+"/api/s/default/rest/wlanconf", serve(stWLAN))
	mux.HandleFunc(prefix+"/api/s/default/rest/networkconf", serve(stNets))
	return httptest.NewServer(mux)
}

func TestUniFi(t *testing.T) {
	for _, os := range []bool{true, false} {
		srv := controller(t, os, "readonly", "s3cret")
		snap, err := UniFi{BaseURL: srv.URL, Username: "readonly", Password: "s3cret"}.Read(context.Background())
		srv.Close()
		if err != nil {
			t.Fatalf("os %v: %v", os, err)
		}
		if len(snap.APs) != 1 {
			t.Fatalf("os %v: aps %+v", os, snap.APs)
		}
		ap := snap.APs[0]
		if ap.MAC != "f4:39:09:6e:51:00" || ap.Name != "ap-floor2-01" || !ap.Online || ap.Clients != 46 || ap.Model != "U6PRO" {
			t.Errorf("ap: %+v", ap)
		}
		wantRadios := []Radio{{Band: "2.4 GHz", Channel: 6, WidthMHz: 20, TxPowerDBm: 14, Utilisation: 64, Clients: 12},
			{Band: "5 GHz", Channel: 36, WidthMHz: 80, TxPowerDBm: 20, Utilisation: 23, Clients: 31},
			{Band: "6 GHz", Channel: 37, WidthMHz: 160, TxPowerDBm: 21, Utilisation: 4, Clients: 3}}
		if !reflect.DeepEqual(ap.Radios, wantRadios) {
			t.Errorf("radios: %+v", ap.Radios)
		}
		wantWLANs := []WLAN{{SSID: "Corp", VLAN: 20, Clients: 34}, {SSID: "Guest", VLAN: 99, Clients: 9}, {SSID: "Lab", VLAN: 0, Clients: 0}}
		if !reflect.DeepEqual(ap.WLANs, wantWLANs) {
			t.Errorf("wlans: %+v", ap.WLANs)
		}
		if ap.Uplink != (Uplink{SpeedMbps: 2500, FullDuplex: true, SwitchMAC: "00:1b:21:aa:00:01", SwitchPort: 21}) {
			t.Errorf("uplink: %+v", ap.Uplink)
		}
	}
}

func TestUniFiRefusesAWrongPassword(t *testing.T) {
	for _, os := range []bool{true, false} {
		srv := controller(t, os, "readonly", "s3cret")
		_, err := UniFi{BaseURL: srv.URL, Username: "readonly", Password: "wrong"}.Read(context.Background())
		srv.Close()
		if !errors.Is(err, ErrLogin) {
			t.Errorf("os %v: %v", os, err)
		}
	}
	if !strings.Contains(Band("na"), "5") {
		t.Error("band words")
	}
}
