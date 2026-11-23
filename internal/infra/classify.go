package infra

import (
	"regexp"
	"slices"
	"strings"
)

// The device classes of the map. An operator's own classification
// (model kind device_class) wins over what Classify derives.
var Classes = []string{"router", "switch", "firewall", "access-point", "wireless-controller", "load-balancer",
	"server", "workstation", "printer", "phone", "camera", "iot", "console-server", "storage", "hypervisor", "host", "other"}

// enterprise numbers (sysObjectID 1.3.6.1.4.1.<n>) that name the class
// outright.
var byEnterprise = map[string]string{
	"12356": "firewall",       // Fortinet
	"25461": "firewall",       // Palo Alto Networks
	"2620":  "firewall",       // Check Point
	"8741":  "firewall",       // SonicWall
	"3097":  "firewall",       // WatchGuard
	"3375":  "load-balancer",  // F5
	"5951":  "load-balancer",  // Citrix NetScaler
	"14823": "access-point",   // Aruba (instant APs; controllers by sysDescr)
	"41112": "access-point",   // Ubiquiti
	"25049": "console-server", // Opengear
	"14988": "router",         // MikroTik
	"7244":  "router",         // DrayTek
	"11":    "printer",        // HP (printers; HPE switches use 25506/47196)
	"1248":  "printer",        // Epson
	"2435":  "printer",        // Brother
	"1602":  "printer",        // Canon
	"6876":  "hypervisor",     // VMware
	"789":   "storage",        // NetApp
	"6574":  "storage",        // Synology
	"24681": "storage",        // QNAP
	"29671": "access-point",   // Cisco Meraki (APs; switches by sysDescr)
	"9":     "",               // Cisco: by sysDescr below
}

// sysDescr patterns, first match wins.
var byDescr = []struct {
	re    *regexp.Regexp
	class string
}{
	{regexp.MustCompile(`(?i)testudo|opnsense|pfsense|adaptive security appliance|\basa\b|firepower|\bsrx\d|fortigate|fortios|pan-os|sonicwall|sonicos|usg ?flex|zywall|check ?point|gaia|sophos|watchguard|xgs\d`), "firewall"},
	{regexp.MustCompile(`(?i)wireless lan controller|\bwlc\b|aireos|mobility controller|arubaos.*controller`), "wireless-controller"},
	{regexp.MustCompile(`(?i)access point|\buap\b|\biap\b|instant ap|meraki mr|unifi ap|airos`), "access-point"},
	{regexp.MustCompile(`(?i)big-ip|netscaler|citrix adc|loadbalancer|load balancer|haproxy`), "load-balancer"},
	{regexp.MustCompile(`(?i)console server|opengear|cm81\d\d|\bim7\d\d`), "console-server"},
	{regexp.MustCompile(`(?i)\basr\d|\bisr\d|ios-xr|ios xr|junos.*\bmx\d|vigor|openwrt|routeros|router|edgerouter|\bvyos`), "router"},
	{regexp.MustCompile(`(?i)catalyst|nx-os|nexus|\beos\b|arista|procurve|aruba.*switch|comware|hpe .*switch|\bex\d{4}|dell.*os10|ironware|edgeswitch|ers ?\d{4}|extremexos|\bexos\b|voss|fabric engine|huawei.*s\d{4}|vrp|switch|\bcrs\d|meraki ms`), "switch"},
	{regexp.MustCompile(`(?i)printer|jetdirect|laserjet|officejet|imagerunner|bizhub|kyocera|xerox`), "printer"},
	{regexp.MustCompile(`(?i)ip phone|voip|\bsip\b|polycom|yealink|snom|grandstream`), "phone"},
	{regexp.MustCompile(`(?i)camera|axis|hikvision|dahua|onvif|\bnvr\b`), "camera"},
	{regexp.MustCompile(`(?i)vmware esxi|proxmox|hyper-v|xcp-ng`), "hypervisor"},
	{regexp.MustCompile(`(?i)synology|qnap|netapp|truenas|storage`), "storage"},
	{regexp.MustCompile(`(?i)windows server|server|ubuntu|debian|red hat|rhel|centos|freebsd|openbsd|linux`), "server"},
}

// Classify says what a device is from what it reports: its sysDescr,
// its sysObjectID's enterprise, and the LLDP capabilities others saw.
func Classify(descr, objectID string, caps []string, ports int) string {
	for _, d := range byDescr {
		if d.re.MatchString(descr) {
			// A Linux box with a bridge is the lab's netnode switch, not a server.
			if d.class == "server" && slices.Contains(caps, "bridge") && !slices.Contains(caps, "router") {
				return "switch"
			}
			if d.class == "server" && slices.Contains(caps, "router") {
				return "router"
			}
			return d.class
		}
	}
	if rest, ok := strings.CutPrefix(objectID, "1.3.6.1.4.1."); ok {
		ent, _, _ := strings.Cut(rest, ".")
		if c := byEnterprise[ent]; c != "" {
			return c
		}
	}
	switch {
	case slices.Contains(caps, "wlan-ap"):
		return "access-point"
	case slices.Contains(caps, "telephone"):
		return "phone"
	case slices.Contains(caps, "router"):
		return "router"
	case slices.Contains(caps, "bridge"):
		return "switch"
	case ports >= 8:
		return "switch"
	case slices.Contains(caps, "station"):
		return "host"
	}
	return "other"
}
