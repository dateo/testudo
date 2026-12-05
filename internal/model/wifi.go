package model

import (
	"fmt"
	"strings"
)

// Wi-Fi access points (docs/decisions/0037-wifi-access-point.md): a radio of
// a node and the networks it sends. internal/wifistage runs hostapd for
// them.

const (
	KindWiFiRadio   Kind = "wifi_radio"
	KindWiFiNetwork Kind = "wifi_network"
)

func init() {
	register("wifi-radios", "Wi-Fi radio", "interfaces/wifi-radios", nodeOnly, func() Entity { return &WiFiRadio{} })
	register("wifi-networks", "Wi-Fi network", "interfaces/wifi-networks", nodeOnly, func() Entity { return &WiFiNetwork{} })
}

// WiFiRadio is a node's Wi-Fi card as an access point.
type WiFiRadio struct {
	_        KindDesc `kind:"name=wifi_radio,label=Wi-Fi radio,group=interfaces,perm=interfaces.wifi_radio,ai=read+propose,risk=low" doc:"WiFiRadio is a node's Wi-Fi card run as an access point: its device, band, channel, width and country."`
	Meta     `yaml:",inline"`
	Enabled  bool   `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled radio sends no network."`
	Device   string `json:"device" yaml:"device" validate:"required,ifname" ui:"label=Device,order=10,help=The Wi-Fi device such as wlan0 or wlp7s0" doc:"The Wi-Fi device such as wlan0 or wlp7s0." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Band     string `json:"band" yaml:"band" validate:"required,oneof=2.4ghz 5ghz" ui:"label=Band,widget=select,order=20,help=2.4 GHz reaches further; 5 GHz is faster and needs a card that may send there" doc:"2.4 GHz reaches further; 5 GHz is faster and needs a card that may send there." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Channel  int    `json:"channel" yaml:"channel" validate:"required,min=1,max=177" ui:"label=Channel,order=30,help=1 or 6 or 11 on 2.4 GHz; 36 to 48 on 5 GHz need no radar detection" doc:"The channel: 1, 6 or 11 on 2.4 GHz; 36 to 48 on 5 GHz need no radar detection." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none"`
	Width    int    `json:"width,omitempty" yaml:"width,omitempty" validate:"omitempty,oneof=20 40 80" ui:"label=Channel width,widget=select,order=40,help=MHz; empty is 20. 80 only on 5 GHz with 802.11ac" doc:"The channel width in MHz; empty is 20. 80 only on 5 GHz with 802.11ac." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"MHz"`
	Standard string `json:"standard,omitempty" yaml:"standard,omitempty" validate:"omitempty,oneof=n ac ax" ui:"label=Standard,widget=select,order=50,help=The newest 802.11 standard the radio uses; empty is n" doc:"The newest 802.11 standard the radio uses (n, ac or ax); empty is n." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Country  string `json:"country" yaml:"country" validate:"required,country" ui:"label=Country,order=60,help=Where the box is such as DE: it decides the channels and the power allowed" doc:"Where the box is (ISO 3166-1 such as DE): it decides the channels and the power allowed." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
}

func (WiFiRadio) Kind() Kind { return KindWiFiRadio }

// WiFi24Channels and WiFi5Channels are the 20 MHz channels a radio may
// name; the country narrows them further when hostapd starts.
var (
	WiFi24Channels = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14}
	WiFi5Channels  = []int{36, 40, 44, 48, 52, 56, 60, 64, 100, 104, 108, 112, 116, 120, 124, 128, 132, 136, 140, 144, 149, 153, 157, 161, 165, 169, 173, 177}
)

// Rules checks the channel and the width against the band.
func (r *WiFiRadio) Rules() []FieldError {
	var out []FieldError
	switch r.Band {
	case "2.4ghz":
		if r.Channel != 0 && !containsInt(WiFi24Channels, r.Channel) {
			out = append(out, FieldError{Field: "channel", Rule: "wifi_channel", Message: "a 2.4 GHz channel is 1 to 14"})
		}
		if r.Width == 80 {
			out = append(out, FieldError{Field: "width", Rule: "wifi_width", Message: "80 MHz needs the 5 GHz band"})
		}
		if r.Standard == "ac" {
			out = append(out, FieldError{Field: "standard", Rule: "wifi_standard", Message: "802.11ac is a 5 GHz standard; use n or ax"})
		}
	case "5ghz":
		if r.Channel != 0 && !containsInt(WiFi5Channels, r.Channel) {
			out = append(out, FieldError{Field: "channel", Rule: "wifi_channel", Message: "not a 5 GHz channel (36, 40, 44, 48, 52 … 177)"})
		}
		if r.Width == 80 && r.Standard != "ac" && r.Standard != "ax" {
			out = append(out, FieldError{Field: "width", Rule: "wifi_width", Message: "80 MHz needs 802.11ac or ax"})
		}
		if r.Width == 80 && (r.Channel == 165 || r.Channel > 165) {
			out = append(out, FieldError{Field: "width", Rule: "wifi_width", Message: "channels 165 and up have no 80 MHz block"})
		}
	}
	return out
}

func containsInt(list []int, v int) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// WiFiNetwork is a network (an SSID) a radio sends.
type WiFiNetwork struct {
	_          KindDesc `kind:"name=wifi_network,label=Wi-Fi network,group=interfaces,perm=interfaces.wifi_network,ai=read+propose,risk=high" doc:"WiFiNetwork is a network a Wi-Fi radio sends: its name (SSID), its security and the credential with its passphrase. The radio's device is put in a zone by an interface, as any other network."`
	Meta       `yaml:",inline"`
	Enabled    bool            `json:"enabled" yaml:"enabled" validate:"-" ui:"label=Enabled,order=5" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"A disabled network is not sent."`
	Radio      Ref[WiFiRadio]  `json:"radio" yaml:"radio" validate:"required" ui:"widget=ref-picker,ref=wifi_radio,role=built_on,label=Radio,order=10" ref:"role=built_on" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The radio that sends the network."`
	SSID       string          `json:"ssid" yaml:"ssid" validate:"required,min=1,max=32" ui:"label=Network name (SSID),order=20,help=What phones show; at most 32 bytes" doc:"The network's name (SSID) as clients show it; at most 32 bytes." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Security   string          `json:"security" yaml:"security" validate:"required,oneof=wpa2 wpa2-wpa3 wpa3 open" ui:"label=Security,widget=select,order=30,help=wpa2-wpa3 lets older devices in and newer ones use WPA3; open has no password" doc:"How clients join: wpa2, wpa3, wpa2-wpa3 (older devices with WPA2 and newer ones with WPA3) or open (no password)." sensitive:"none" perm:"field=security" audit:"diff" ai:"read"`
	Credential Ref[Credential] `json:"credential,omitzero" yaml:"credential,omitempty" validate:"-" ui:"label=Passphrase,widget=ref-picker,ref=credential,role=authenticates_with,order=40,help=A credential of type psk with 8 to 63 characters" ref:"role=authenticates_with" sensitive:"none" perm:"field=security" audit:"diff" ai:"read" doc:"The credential (type psk) with the passphrase, 8 to 63 characters; not for an open network."`
	Passphrase string          `json:"passphrase,omitempty" yaml:"passphrase,omitempty" validate:"max=64" ui:"label=Passphrase (filled in),widget=readonly,order=409,help=Filled in from the credential for this node's renderer; never stored" secret:"true" doc:"Filled in from the credential for this node's renderer; never stored." sensitive:"secret" perm:"field=security" audit:"redact" ai:"none" readonly:"true"`
	Hidden     bool            `json:"hidden,omitempty" yaml:"hidden,omitempty" validate:"-" ui:"label=Hidden,order=50,help=Not announced; clients must know the name. It hides little" doc:"The network is not announced and clients must know its name; it hides little." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Isolate    bool            `json:"isolate,omitempty" yaml:"isolate,omitempty" validate:"-" ui:"label=Client isolation,order=60,help=Clients of the network cannot reach each other directly" doc:"Clients of the network cannot reach each other directly, only through the firewall." sensitive:"none" perm:"field=general" audit:"diff" ai:"read"`
	Bridge     Ref[Bridge]     `json:"bridge,omitzero" yaml:"bridge,omitempty" validate:"-" ui:"label=Bridge,widget=ref-picker,ref=bridge,role=built_on,order=65,help=Where the network's clients arrive. A radio's further networks each need one; its zone and address are on an interface of the bridge" ref:"role=built_on" sensitive:"none" perm:"field=general" audit:"diff" ai:"read" doc:"The bridge the network's device joins: its zone, address and DHCP are on an interface of the bridge. A radio's first network may leave it empty and use the radio's device; every further network needs one (docs/decisions/0037-wifi-access-point.md, W10)."`
	MaxClients int             `json:"max_clients,omitempty" yaml:"max_clients,omitempty" validate:"omitempty,min=1,max=2007" ui:"label=Most clients,order=70,help=Empty takes the card's limit" doc:"How many clients may join at once; empty takes the card's limit." sensitive:"none" perm:"field=general" audit:"diff" ai:"read" unit:"none"`
}

func (WiFiNetwork) Kind() Kind { return KindWiFiNetwork }

// Rules checks the SSID and that a protected network has a passphrase.
func (n *WiFiNetwork) Rules() []FieldError {
	var out []FieldError
	if strings.ContainsAny(n.SSID, "\n\r\x00") {
		out = append(out, FieldError{Field: "ssid", Rule: "wifi_ssid", Message: "the network name is one line"})
	}
	switch {
	case n.Security == "open" && n.Credential.ID != "":
		out = append(out, FieldError{Field: "credential", Rule: "wifi_open", Message: "an open network has no passphrase"})
	case n.Security != "open" && n.Security != "" && n.Credential.ID == "":
		out = append(out, FieldError{Field: "credential", Rule: "required", Message: fmt.Sprintf("%s needs a credential with the passphrase", n.Security)})
	}
	return out
}
