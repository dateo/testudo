// Package wlc reads wireless controllers for the access point views (N9 of
// docs/design/network-devices/adr-network-devices.md): the access points,
// their radios (channel, width, power, utilisation, clients), the wireless
// networks they send and the VLAN each lands in. Read only: nothing is
// ever changed on a controller.
//
// The first controller is UniFi Network (its local API, as the controller
// and UniFi OS serve it). That API is not documented by its vendor and may
// change between releases; what is read here is kept small, and the tests
// run against responses written from its known shapes.
package wlc

import (
	"time"
)

// Snapshot is what a controller reported at one read.
type Snapshot struct {
	Controller string    `json:"controller"`
	ReadAt     time.Time `json:"read_at"`
	APs        []AP      `json:"aps"`
	Error      string    `json:"error,omitempty"`
}

// AP is an access point as its controller reports it.
type AP struct {
	MAC     string  `json:"mac"`
	Name    string  `json:"name"`
	Model   string  `json:"model,omitempty"`
	Version string  `json:"version,omitempty"`
	IP      string  `json:"ip,omitempty"`
	Online  bool    `json:"online"`
	Clients int     `json:"clients"`
	Radios  []Radio `json:"radios"`
	WLANs   []WLAN  `json:"wlans"`
	Uplink  Uplink  `json:"uplink"`
}

// Radio is one radio of an access point.
type Radio struct {
	Band        string `json:"band"` // 2.4 GHz, 5 GHz, 6 GHz
	Channel     int    `json:"channel"`
	WidthMHz    int    `json:"width_mhz,omitempty"`
	TxPowerDBm  int    `json:"tx_power_dbm,omitempty"`
	Utilisation int    `json:"utilisation_pct"` // the channel's use, all senders
	Clients     int    `json:"clients"`
}

// WLAN is a wireless network an access point sends, with the VLAN its
// clients land in (0: the access point's own, untagged).
type WLAN struct {
	SSID    string `json:"ssid"`
	VLAN    int    `json:"vlan"`
	Clients int    `json:"clients"`
	Band    string `json:"band,omitempty"`
}

// Uplink is the access point's wired side as its controller sees it.
type Uplink struct {
	SpeedMbps  int    `json:"speed_mbps,omitempty"`
	FullDuplex bool   `json:"full_duplex,omitempty"`
	SwitchMAC  string `json:"switch_mac,omitempty"`
	SwitchPort int    `json:"switch_port,omitempty"`
}

// Band names a radio code (UniFi: ng, na, 6e).
func Band(code string) string {
	switch code {
	case "ng":
		return "2.4 GHz"
	case "na":
		return "5 GHz"
	case "6e":
		return "6 GHz"
	}
	return code
}
