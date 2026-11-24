package netcheck

import (
	"fmt"
	"strings"

	"github.com/noahzmr/testudo/internal/infra"
)

// The commands a finding offers to copy, per vendor (N8). Testudo never
// sends them; a person runs them on the device. A vendor not known gets
// the change in words.

func vendorOf(d *infra.Device) string {
	switch {
	case d.Adapter == "cisco" || strings.HasPrefix(d.System.ObjectID, "1.3.6.1.4.1.9."):
		return "cisco"
	case d.Adapter == "aruba-cx" || strings.HasPrefix(d.System.ObjectID, "1.3.6.1.4.1.47196."):
		return "aruba-cx"
	case strings.HasPrefix(d.System.ObjectID, "1.3.6.1.4.1.11."):
		return "aruba-os-switch"
	}
	return ""
}

func allowVLANCommand(d *infra.Device, port string, vid int) string {
	switch vendorOf(d) {
	case "cisco":
		return fmt.Sprintf("interface %s\n switchport trunk allowed vlan add %d", port, vid)
	case "aruba-cx":
		return fmt.Sprintf("interface %s\n vlan trunk allowed %d", port, vid)
	case "aruba-os-switch":
		return fmt.Sprintf("vlan %d tagged %s", vid, port)
	}
	return fmt.Sprintf("On %s, allow VLAN %d (tagged) on port %s.", name(d), vid, port)
}

func autoNegCommand(d *infra.Device, port string) string {
	switch vendorOf(d) {
	case "cisco":
		return fmt.Sprintf("interface %s\n speed auto\n duplex auto", port)
	case "aruba-cx":
		return fmt.Sprintf("interface %s\n speed auto", port)
	case "aruba-os-switch":
		return fmt.Sprintf("interface %s speed-duplex auto", port)
	}
	return fmt.Sprintf("On %s, set port %s to negotiate speed and duplex, and the device on the other end too.", name(d), port)
}

func noPublicCommand(d *infra.Device) string {
	switch vendorOf(d) {
	case "cisco":
		return "no snmp-server community public"
	case "aruba-cx":
		return "no snmp-server community public"
	case "aruba-os-switch":
		return "no snmp-server community public"
	}
	return fmt.Sprintf("On %s, remove the SNMP community public (and read it with SNMPv3).", name(d))
}
