package wifistage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dateo/testudo/internal/confstore"
	"github.com/dateo/testudo/internal/model"
	"github.com/dateo/testudo/internal/netops"
)

type fixture struct {
	t     *testing.T
	store *confstore.Store
	node  string
	site  string
	cred  string
	value string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	store, err := confstore.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	ctx := context.Background()
	site, err := store.Create(ctx, "t", &model.Site{Meta: model.Meta{Name: "hq"}})
	if err != nil {
		t.Fatal(err)
	}
	node, err := store.Create(ctx, "t", &model.ClusterNode{Meta: model.Meta{Name: "fw1"},
		Site: model.Ref[model.Site]{ID: site.GetMeta().ID}, Hostname: "fw1", Address: "10.255.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	cred, err := store.Create(ctx, "t", &model.Credential{Meta: model.Meta{Name: "office-wifi"}, Type: "psk", ValueSet: true})
	if err != nil {
		t.Fatal(err)
	}
	return &fixture{t: t, store: store, node: node.GetMeta().ID, site: site.GetMeta().ID, cred: cred.GetMeta().ID, value: "correct horse battery"}
}

func (f *fixture) create(e model.Entity) model.Entity {
	f.t.Helper()
	e.GetMeta().Scope = model.NodeScope(f.node)
	out, err := f.store.Create(context.Background(), "t", e)
	if err != nil {
		f.t.Fatal(err)
	}
	return out
}

func (f *fixture) radio(r *model.WiFiRadio) string {
	if r.Name == "" {
		r.Name = "radio0"
	}
	return f.create(r).GetMeta().ID
}

func (f *fixture) network(radio string, n *model.WiFiNetwork) {
	if n.Name == "" {
		n.Name = "office"
	}
	n.Radio = model.Ref[model.WiFiRadio]{ID: radio}
	if n.Security != "open" && !n.Enterprise() && n.Credential.ID == "" {
		n.Credential = model.Ref[model.Credential]{ID: f.cred}
	}
	f.create(n)
}

// state is the model with the credential's value filled in, as the engine
// hands it to the stage.
func (f *fixture) state() *confstore.State {
	return f.store.Current().WithSecrets(func(id string) ([]byte, error) {
		if id == f.cred {
			return []byte(f.value), nil
		}
		return nil, errors.New("no value")
	})
}

func (f *fixture) render() (Result, error) {
	return Render(f.state(), Options{SiteID: f.site, NodeID: f.node, CtrlDir: "/run/testudo-wifi/hostapd"})
}

// TestRenderWPA2On24: the FW6D's card, 2.4 GHz, WPA2/WPA3 transition.
func TestRenderWPA2WPA3On24(t *testing.T) {
	f := newFixture(t)
	r := f.radio(&model.WiFiRadio{Enabled: true, Device: "wlp7s0", Band: "2.4ghz", Channel: 6, Country: "de"})
	f.network(r, &model.WiFiNetwork{Enabled: true, SSID: "Brightwater Office", Security: "wpa2-wpa3", Isolate: true})
	res, err := f.render()
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Radios) != 1 || res.Radios[0].Device != "wlp7s0" {
		t.Fatalf("radios: %+v", res.Radios)
	}
	want := `# Written by Testudo for the Wi-Fi radio "radio0"; changes here are overwritten.
interface=wlp7s0
driver=nl80211
ctrl_interface=/run/testudo-wifi/hostapd
country_code=DE
ieee80211d=1
hw_mode=g
channel=6
wmm_enabled=1
ieee80211n=1
ssid2=4272696768747761746572204f6666696365
utf8_ssid=1
ap_isolate=1
auth_algs=1
wpa=2
rsn_pairwise=CCMP
wpa_key_mgmt=WPA-PSK SAE
ieee80211w=1
sae_require_mfp=1
wpa_passphrase=correct horse battery
`
	if got := res.Radios[0].Conf; got != want {
		t.Errorf("conf:\n%s\nwant:\n%s", got, want)
	}
}

func TestRender5GHz80AC(t *testing.T) {
	f := newFixture(t)
	r := f.radio(&model.WiFiRadio{Enabled: true, Device: "wlan0", Band: "5ghz", Channel: 44, Width: 80, Standard: "ac", Country: "DE"})
	f.network(r, &model.WiFiNetwork{Enabled: true, SSID: "fast", Security: "wpa3", Hidden: true, MaxClients: 30})
	res, err := f.render()
	if err != nil {
		t.Fatal(err)
	}
	conf := res.Radios[0].Conf
	for _, l := range []string{"hw_mode=a", "ieee80211h=1", "channel=44", "ht_capab=[HT40+]", "ieee80211ac=1",
		"vht_oper_chwidth=1", "vht_oper_centr_freq_seg0_idx=42", "wpa_key_mgmt=SAE", "ieee80211w=2",
		"ignore_broadcast_ssid=1", "max_num_sta=30"} {
		if !strings.Contains(conf, l+"\n") {
			t.Errorf("missing %q in:\n%s", l, conf)
		}
	}
}

func TestRenderOpenHasNoKey(t *testing.T) {
	f := newFixture(t)
	r := f.radio(&model.WiFiRadio{Enabled: true, Device: "wlan0", Band: "2.4ghz", Channel: 11, Width: 40, Country: "DE"})
	f.network(r, &model.WiFiNetwork{Enabled: true, SSID: "guest", Security: "open"})
	res, err := f.render()
	if err != nil {
		t.Fatal(err)
	}
	conf := res.Radios[0].Conf
	if strings.Contains(conf, "wpa") {
		t.Errorf("open network with WPA lines:\n%s", conf)
	}
	if !strings.Contains(conf, "ht_capab=[HT40-]\n") {
		t.Errorf("channel 11 at 40 MHz needs HT40-:\n%s", conf)
	}
}

func TestRenderSkipsDisabledAndOthers(t *testing.T) {
	f := newFixture(t)
	off := f.radio(&model.WiFiRadio{Meta: model.Meta{Name: "off"}, Device: "wlan1", Band: "2.4ghz", Channel: 1, Country: "DE"})
	f.network(off, &model.WiFiNetwork{Enabled: true, SSID: "a", Security: "wpa2"})
	on := f.radio(&model.WiFiRadio{Enabled: true, Device: "wlan0", Band: "2.4ghz", Channel: 1, Country: "DE"})
	f.network(on, &model.WiFiNetwork{Meta: model.Meta{Name: "b"}, SSID: "b", Security: "wpa2"}) // disabled
	res, err := f.render()
	if err != nil || len(res.Radios) != 0 {
		t.Fatalf("got %+v, %v", res, err)
	}
}

func TestRenderRefuses(t *testing.T) {
	for name, tc := range map[string]struct {
		value string
		nets  []*model.WiFiNetwork
		want  string
	}{
		"short passphrase": {"short", []*model.WiFiNetwork{{SSID: "x", Security: "wpa2"}}, "8 to 63"},
		"no value":         {"", []*model.WiFiNetwork{{SSID: "x", Security: "wpa2"}}, "no passphrase"},
		"not ascii":        {"pässwörter123", []*model.WiFiNetwork{{SSID: "x", Security: "wpa2"}}, "printable ASCII"},
		"hex for wpa3":     {strings.Repeat("ab", 32), []*model.WiFiNetwork{{SSID: "x", Security: "wpa3"}}, "WPA3 needs"},
		"two networks": {"correct horse battery", []*model.WiFiNetwork{{Meta: model.Meta{Name: "n1"}, SSID: "x", Security: "wpa2"},
			{Meta: model.Meta{Name: "n2"}, SSID: "y", Security: "wpa2"}}, "only one network may use the radio's own device; give n2 a bridge"},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			f.value = tc.value
			r := f.radio(&model.WiFiRadio{Enabled: true, Device: "wlan0", Band: "2.4ghz", Channel: 6, Country: "DE"})
			for _, n := range tc.nets {
				n.Enabled = true
				f.network(r, n)
			}
			if _, err := f.render(); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestRenderHexKeyForWPA2(t *testing.T) {
	f := newFixture(t)
	f.value = strings.Repeat("AB", 32)
	r := f.radio(&model.WiFiRadio{Enabled: true, Device: "wlan0", Band: "2.4ghz", Channel: 6, Country: "DE"})
	f.network(r, &model.WiFiNetwork{Enabled: true, SSID: "x", Security: "wpa2"})
	res, err := f.render()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.Radios[0].Conf, "wpa_psk="+strings.Repeat("ab", 32)+"\n") {
		t.Errorf("conf:\n%s", res.Radios[0].Conf)
	}
}

func TestTwoRadiosOneDevice(t *testing.T) {
	f := newFixture(t)
	f.radio(&model.WiFiRadio{Meta: model.Meta{Name: "a"}, Enabled: true, Device: "wlan0", Band: "2.4ghz", Channel: 6, Country: "DE"})
	f.radio(&model.WiFiRadio{Meta: model.Meta{Name: "b"}, Enabled: true, Device: "wlan0", Band: "2.4ghz", Channel: 1, Country: "DE"})
	if _, err := f.render(); err == nil || !strings.Contains(err.Error(), "both use wlan0") {
		t.Fatalf("err = %v", err)
	}
}

func TestModelRules(t *testing.T) {
	for _, tc := range []struct {
		e    model.Entity
		want string
	}{
		{&model.WiFiRadio{Meta: model.Meta{Name: "r"}, Device: "wlan0", Band: "2.4ghz", Channel: 36, Country: "DE"}, "channel"},
		{&model.WiFiRadio{Meta: model.Meta{Name: "r"}, Device: "wlan0", Band: "5ghz", Channel: 7, Country: "DE"}, "channel"},
		{&model.WiFiRadio{Meta: model.Meta{Name: "r"}, Device: "wlan0", Band: "2.4ghz", Channel: 6, Width: 80, Country: "DE"}, "width"},
		{&model.WiFiRadio{Meta: model.Meta{Name: "r"}, Device: "wlan0", Band: "5ghz", Channel: 36, Width: 80, Country: "DE"}, "width"},
		{&model.WiFiNetwork{Meta: model.Meta{Name: "n"}, Radio: model.Ref[model.WiFiRadio]{ID: "x"}, SSID: "a", Security: "wpa2"}, "credential"},
		{&model.WiFiNetwork{Meta: model.Meta{Name: "n"}, Radio: model.Ref[model.WiFiRadio]{ID: "x"}, SSID: strings.Repeat("a", 33), Security: "open"}, "ssid"},
	} {
		err := model.Validate(tc.e)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%+v: err = %v, want %q", tc.e, err, tc.want)
		}
	}
	ok := &model.WiFiRadio{Meta: model.Meta{ID: confstore.NewID(), Name: "r", Scope: model.NodeScope(confstore.NewID())},
		Device: "wlp7s0", Band: "2.4ghz", Channel: 6, Country: "DE"}
	if err := model.Validate(ok); err != nil {
		t.Errorf("valid radio refused: %v", err)
	}
}

func TestRedactHidesThePassphrase(t *testing.T) {
	raw, _ := json.Marshal(Result{Radios: []Radio{{Device: "wlan0", Conf: "ssid2=61\nwpa_passphrase=s3cret-pass\nwpa_psk=abcd\n"}}})
	out := string((&Stage{}).Redact(raw))
	if strings.Contains(out, "s3cret-pass") || strings.Contains(out, "abcd") {
		t.Fatalf("redacted artifact holds the key:\n%s", out)
	}
	if !strings.Contains(out, "ssid2=61") {
		t.Errorf("redaction lost the rest:\n%s", out)
	}
}

// fakeRunner records the privileged side's jobs.
type fakeRunner struct {
	jobs  []string
	state string
}

func (r *fakeRunner) DaemonControl(req netops.DaemonRequest) error {
	r.jobs = append(r.jobs, string(req.Mode)+" "+req.Interface+" "+filepath.Base(req.ConfigFile))
	return nil
}

func (r *fakeRunner) DaemonStateOf(netops.DaemonRequest) (string, error) { return r.state, nil }

func TestApplyWritesStartsRestartsStops(t *testing.T) {
	settle, poll = 200*time.Millisecond, 10*time.Millisecond
	f := newFixture(t)
	r := f.radio(&model.WiFiRadio{Enabled: true, Device: "wlp7s0", Band: "2.4ghz", Channel: 6, Country: "DE"})
	f.network(r, &model.WiFiNetwork{Enabled: true, SSID: "office", Security: "wpa2"})
	run := &fakeRunner{state: "running"}
	dir := t.TempDir()
	var link atomic.Bool
	link.Store(true)
	s := &Stage{Runner: run, Dir: dir, RunDir: "/run/x", Wireless: func(string) error { return nil },
		Sending: func(string) bool { return link.Load() }, Locate: func(*confstore.State) (string, string) { return "", f.node }}
	ctx := context.Background()
	raw, err := s.Render(f.state())
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Check(ctx, raw); err != nil {
		t.Fatal(err)
	}
	if err := s.Apply(ctx, raw); err != nil {
		t.Fatal(err)
	}
	if err := s.Healthy(ctx); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(filepath.Join(dir, "wlp7s0.hostapd.conf"))
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("file: %v %v", fi, err)
	}
	// The same again: hostapd is only made sure of.
	if err := s.Apply(ctx, raw); err != nil {
		t.Fatal(err)
	}
	// Nothing left: stopped and the file removed.
	empty, _ := json.Marshal(Result{})
	if err := s.Apply(ctx, empty); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "wlp7s0.hostapd.conf")); !os.IsNotExist(err) {
		t.Errorf("file kept: %v", err)
	}
	want := []string{"ensure wlp7s0 wlp7s0.hostapd.conf", "ensure wlp7s0 wlp7s0.hostapd.conf", "stop wlp7s0 wlp7s0.hostapd.conf"}
	if strings.Join(run.jobs, "|") != strings.Join(want, "|") {
		t.Errorf("jobs %q, want %q", run.jobs, want)
	}
	// A down hostapd fails the health check, which rolls the change back.
	run.state = "stopped"
	_ = s.Apply(ctx, raw)
	if err := s.Healthy(ctx); err == nil {
		t.Error("stopped hostapd passed the health check")
	}
	// Running, but the radio never sends (hostapd waiting on a channel
	// the card may not use): failed once the time is up.
	run.state = "running"
	link.Store(false)
	if err := s.Healthy(ctx); err == nil || !strings.Contains(err.Error(), "does not send") {
		t.Errorf("a radio that does not send: %v", err)
	}
	// The link comes up a little later (hostapd's country update):
	// healthy once it does.
	go func() { time.Sleep(50 * time.Millisecond); link.Store(true) }()
	if err := s.Healthy(ctx); err != nil {
		t.Errorf("a radio that comes up within the time: %v", err)
	}
}

func TestCheckRefuses(t *testing.T) {
	raw, _ := json.Marshal(Result{Radios: []Radio{{Device: "wlan9", Conf: "x"}}})
	ctx := context.Background()
	if err := (&Stage{}).Check(ctx, raw); err == nil || !strings.Contains(err.Error(), "no privileges") {
		t.Errorf("no runner: %v", err)
	}
	if err := (&Stage{Runner: &fakeRunner{state: "missing"}}).Check(ctx, raw); err == nil || !strings.Contains(err.Error(), "not installed") {
		t.Errorf("no hostapd: %v", err)
	}
	s := &Stage{Runner: &fakeRunner{state: "stopped"}, Wireless: func(d string) error { return errors.New(d + " is not a Wi-Fi device") }}
	if err := s.Check(ctx, raw); err == nil || !strings.Contains(err.Error(), "not a Wi-Fi device") {
		t.Errorf("not wireless: %v", err)
	}
	empty, _ := json.Marshal(Result{})
	if err := (&Stage{}).Check(ctx, empty); err != nil {
		t.Errorf("nothing to run needs no privileges: %v", err)
	}
}

// TestRenderSeveralNetworks: the home network on the radio's device and a
// guest network on a bridge, as hostapd sends both from one card (W10).
func TestRenderSeveralNetworks(t *testing.T) {
	f := newFixture(t)
	r := f.radio(&model.WiFiRadio{Enabled: true, Device: "wlp7s0", Band: "2.4ghz", Channel: 6, Country: "DE"})
	br := f.create(&model.Bridge{Meta: model.Meta{Name: "guest"}, Enabled: true, Device: "br-guest"}).GetMeta().ID
	f.network(r, &model.WiFiNetwork{Meta: model.Meta{Name: "a-guest"}, Enabled: true, SSID: "Guests", Security: "open", Isolate: true,
		Bridge: model.Ref[model.Bridge]{ID: br}})
	f.network(r, &model.WiFiNetwork{Meta: model.Meta{Name: "home"}, Enabled: true, SSID: "Home", Security: "wpa2-wpa3"})

	mac := func(string) string { return "7c:b7:33:f2:34:29" }
	res, err := Render(f.state(), Options{NodeID: f.node, CtrlDir: "/run/x", MAC: mac})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Radios) != 1 || strings.Join(res.Radios[0].SSIDs, ",") != "Home,Guests" {
		t.Fatalf("radios: %+v", res.Radios)
	}
	conf := res.Radios[0].Conf
	home, guest, ok := strings.Cut(conf, "\nbss=wlp7s0_1\n")
	if !ok {
		t.Fatalf("no second network:\n%s", conf)
	}
	for _, want := range []string{"interface=wlp7s0", "bssid=7e:b7:33:f2:34:28", "ssid2=" + hexOf("Home"), "wpa_key_mgmt=WPA-PSK SAE"} {
		if !strings.Contains(home, want+"\n") {
			t.Errorf("home lacks %q:\n%s", want, home)
		}
	}
	for _, want := range []string{"ctrl_interface=/run/x", "bssid=7e:b7:33:f2:34:29", "bridge=br-guest", "ssid2=" + hexOf("Guests"), "ap_isolate=1"} {
		if !strings.Contains(guest, want+"\n") {
			t.Errorf("guest lacks %q:\n%s", want, guest)
		}
	}
	if strings.Contains(guest, "wpa=") || strings.Contains(home, "bridge=") {
		t.Errorf("settings leaked between the networks:\n%s", conf)
	}

	// Without the card's address there is no block of addresses.
	if _, err := Render(f.state(), Options{NodeID: f.node}); err == nil || !strings.Contains(err.Error(), "cannot read the address") {
		t.Fatalf("no address: %v", err)
	}
}

func hexOf(s string) string { return fmt.Sprintf("%x", s) }

func TestBSSIDOf(t *testing.T) {
	base, _ := net.ParseMAC("7e:b7:33:f2:34:2f")
	for i, want := range []string{"7e:b7:33:f2:34:28", "7e:b7:33:f2:34:29", "7e:b7:33:f2:34:2f"} {
		n := []int{0, 1, 7}[i]
		if got := bssidOf(base, n); got != want {
			t.Errorf("bssidOf(%d) = %s, want %s", n, got, want)
		}
	}
	multicast, _ := net.ParseMAC("01:00:00:00:00:00")
	if got := bssidOf(multicast, 0); got != "02:00:00:00:00:00" {
		t.Errorf("group bit kept: %s", got)
	}
}
