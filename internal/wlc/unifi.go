package wlc

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"sort"
	"strconv"
	"strings"
	"time"
)

// UniFi reads a UniFi Network controller over its local API with a
// read-only local account. A UniFi OS console (UDM, Cloud Key Gen2+)
// logs in at /api/auth/login and serves the Network API under
// /proxy/network; a classic controller logs in at /api/login.
type UniFi struct {
	BaseURL  string // https://unifi.example:8443
	Site     string // the site's short name ("default")
	Username string
	Password string
	// HTTP is the client to use (its TLS settings: the controller's CA or
	// a pinned certificate); a cookie jar is added.
	HTTP *http.Client
}

// ErrLogin is a controller that refused the account.
var ErrLogin = errors.New("the controller refused the login")

type unifiEnvelope struct {
	Meta struct {
		RC  string `json:"rc"`
		Msg string `json:"msg"`
	} `json:"meta"`
	Data json.RawMessage `json:"data"`
}

// Read logs in, reads the access points, wireless networks and networks,
// and logs out.
func (u UniFi) Read(ctx context.Context) (Snapshot, error) {
	jar, _ := cookiejar.New(nil)
	hc := *u.httpClient()
	hc.Jar = jar
	base := strings.TrimRight(u.BaseURL, "/")
	site := u.Site
	if site == "" {
		site = "default"
	}
	snap := Snapshot{Controller: base, ReadAt: time.Now().UTC()}
	prefix, csrf, err := u.login(ctx, &hc, base)
	if err != nil {
		return snap, err
	}
	defer u.logout(&hc, base, prefix, csrf)
	get := func(path string, into any) error {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+prefix+"/api/s/"+site+path, nil)
		if err != nil {
			return err
		}
		if csrf != "" {
			req.Header.Set("X-CSRF-Token", csrf)
		}
		resp, err := hc.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
		if err != nil {
			return err
		}
		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("%s: %s", path, resp.Status)
		}
		var env unifiEnvelope
		if err := json.Unmarshal(body, &env); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if env.Meta.RC != "" && env.Meta.RC != "ok" {
			return fmt.Errorf("%s: %s", path, env.Meta.Msg)
		}
		return json.Unmarshal(env.Data, into)
	}
	var devs []unifiDevice
	if err := get("/stat/device", &devs); err != nil {
		return snap, err
	}
	var wlans []unifiWLAN
	if err := get("/rest/wlanconf", &wlans); err != nil {
		return snap, err
	}
	var nets []unifiNetwork
	if err := get("/rest/networkconf", &nets); err != nil {
		return snap, err
	}
	snap.APs = buildAPs(devs, wlans, nets)
	return snap, nil
}

func (u UniFi) httpClient() *http.Client {
	if u.HTTP != nil {
		return u.HTTP
	}
	return &http.Client{Timeout: 15 * time.Second}
}

// login tries UniFi OS, then the classic controller; it answers the path
// prefix of the Network API and the CSRF token UniFi OS wants back.
func (u UniFi) login(ctx context.Context, hc *http.Client, base string) (prefix, csrf string, err error) {
	body, _ := json.Marshal(map[string]string{"username": u.Username, "password": u.Password})
	for _, try := range []struct{ path, prefix string }{{"/api/auth/login", "/proxy/network"}, {"/api/login", ""}} {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+try.path, bytes.NewReader(body))
		if err != nil {
			return "", "", err
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := hc.Do(req)
		if err != nil {
			return "", "", err
		}
		io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
		resp.Body.Close()
		switch resp.StatusCode {
		case http.StatusOK:
			return try.prefix, resp.Header.Get("X-CSRF-Token"), nil
		case http.StatusUnauthorized, http.StatusForbidden, http.StatusBadRequest:
			if try.prefix == "" {
				return "", "", ErrLogin
			}
			// A classic controller answers UniFi OS's path with 4xx too:
			// try the classic login before calling it refused.
		}
	}
	return "", "", ErrLogin
}

func (u UniFi) logout(hc *http.Client, base, prefix, csrf string) {
	path := "/api/logout"
	if prefix != "" {
		path = "/api/auth/logout"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+path, nil)
	if err != nil {
		return
	}
	if csrf != "" {
		req.Header.Set("X-CSRF-Token", csrf)
	}
	if resp, err := hc.Do(req); err == nil {
		resp.Body.Close()
	}
}

// The parts of the controller's answers that are read.
type unifiDevice struct {
	Type       string `json:"type"` // uap: an access point
	MAC        string `json:"mac"`
	Name       string `json:"name"`
	Model      string `json:"model"`
	Version    string `json:"version"`
	IP         string `json:"ip"`
	State      int    `json:"state"` // 1: connected
	NumSta     int    `json:"num_sta"`
	RadioTable []struct {
		Name    string `json:"name"`
		Radio   string `json:"radio"`
		Channel any    `json:"channel"`
		HT      any    `json:"ht"`
	} `json:"radio_table"`
	RadioStats []struct {
		Name    string `json:"name"`
		Radio   string `json:"radio"`
		Channel any    `json:"channel"`
		CUTotal int    `json:"cu_total"`
		NumSta  int    `json:"num_sta"`
		TxPower int    `json:"tx_power"`
	} `json:"radio_table_stats"`
	VAPs []struct {
		ESSID  string `json:"essid"`
		Radio  string `json:"radio"`
		NumSta int    `json:"num_sta"`
		WLANID string `json:"wlanconf_id"`
	} `json:"vap_table"`
	Uplink struct {
		Speed      int    `json:"speed"`
		FullDuplex bool   `json:"full_duplex"`
		RemoteMAC  string `json:"uplink_mac"`
		RemotePort int    `json:"uplink_remote_port"`
	} `json:"uplink"`
}

type unifiWLAN struct {
	ID          string `json:"_id"`
	Name        string `json:"name"`
	Enabled     bool   `json:"enabled"`
	NetworkID   string `json:"networkconf_id"`
	VLANEnabled bool   `json:"vlan_enabled"`
	VLAN        any    `json:"vlan"` // older controllers: the VLAN on the WLAN itself
}

type unifiNetwork struct {
	ID          string `json:"_id"`
	Name        string `json:"name"`
	VLANEnabled bool   `json:"vlan_enabled"`
	VLAN        any    `json:"vlan"`
}

// num reads a number the controller sends as a number or as text.
func num(v any) int {
	switch x := v.(type) {
	case float64:
		return int(x)
	case string:
		n, _ := strconv.Atoi(x)
		return n
	}
	return 0
}

func buildAPs(devs []unifiDevice, wlans []unifiWLAN, nets []unifiNetwork) []AP {
	netVLAN := map[string]int{}
	for _, n := range nets {
		if n.VLANEnabled || num(n.VLAN) > 0 {
			netVLAN[n.ID] = num(n.VLAN)
		}
	}
	wlanVLAN := map[string]int{} // by id and by name
	for _, w := range wlans {
		v := 0
		if w.VLANEnabled || num(w.VLAN) > 0 {
			v = num(w.VLAN)
		}
		if nv, ok := netVLAN[w.NetworkID]; ok && v == 0 {
			v = nv
		}
		wlanVLAN[w.ID], wlanVLAN["name:"+w.Name] = v, v
	}
	var out []AP
	for _, d := range devs {
		if d.Type != "uap" {
			continue
		}
		ap := AP{MAC: strings.ToLower(d.MAC), Name: d.Name, Model: d.Model, Version: d.Version, IP: d.IP, Online: d.State == 1,
			Clients: d.NumSta, Radios: []Radio{}, WLANs: []WLAN{},
			Uplink: Uplink{SpeedMbps: d.Uplink.Speed, FullDuplex: d.Uplink.FullDuplex, SwitchMAC: strings.ToLower(d.Uplink.RemoteMAC), SwitchPort: d.Uplink.RemotePort}}
		if ap.Name == "" {
			ap.Name = ap.MAC
		}
		width := map[string]int{}
		for _, r := range d.RadioTable {
			ht := strings.TrimPrefix(strings.TrimPrefix(fmt.Sprint(r.HT), "HT"), "VHT")
			width[r.Name] = num(ht)
		}
		for _, r := range d.RadioStats {
			ap.Radios = append(ap.Radios, Radio{Band: Band(r.Radio), Channel: num(r.Channel), WidthMHz: width[r.Name], TxPowerDBm: r.TxPower,
				Utilisation: r.CUTotal, Clients: r.NumSta})
		}
		sort.Slice(ap.Radios, func(i, j int) bool { return ap.Radios[i].Channel < ap.Radios[j].Channel })
		// One WLAN per SSID: its clients on every radio together.
		at := map[string]int{}
		for _, v := range d.VAPs {
			i, ok := at[v.ESSID]
			if !ok {
				vlan, known := wlanVLAN[v.WLANID]
				if !known {
					vlan = wlanVLAN["name:"+v.ESSID]
				}
				ap.WLANs = append(ap.WLANs, WLAN{SSID: v.ESSID, VLAN: vlan})
				i = len(ap.WLANs) - 1
				at[v.ESSID] = i
			}
			ap.WLANs[i].Clients += v.NumSta
		}
		sort.Slice(ap.WLANs, func(i, j int) bool { return ap.WLANs[i].SSID < ap.WLANs[j].SSID })
		out = append(out, ap)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
