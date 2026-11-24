package discovery

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"strings"
	"time"

	"github.com/gosnmp/gosnmp"
)

// SNMP in the active scan: one SNMPv2c GET of the system group to every
// host the scan found, through gosnmp (the client the infrastructure
// discovery uses; docs/design/network-devices/adr-network-devices.md, N1).
//
// An explicit opt-in (N2): there is no default community. The scan asks
// only when a community is set (the node settings' scan community, or
// `testudo discover --snmp-community`), and SNMPv2c sends it in clear
// text to every host, which the setting says. Switches and other
// infrastructure are read with SNMPv3 profiles by the infrastructure
// discovery, not here.

// The system group of SNMPv2-MIB and ifNumber of IF-MIB.
const (
	oidSysDescr    = "1.3.6.1.2.1.1.1.0"
	oidSysObjectID = "1.3.6.1.2.1.1.2.0"
	oidSysUptime   = "1.3.6.1.2.1.1.3.0"
	oidSysContact  = "1.3.6.1.2.1.1.4.0"
	oidSysName     = "1.3.6.1.2.1.1.5.0"
	oidSysLocation = "1.3.6.1.2.1.1.6.0"
	oidIfNumber    = "1.3.6.1.2.1.2.1.0"
)

// snmpProbeAll runs SNMPGet against every host with UDP/161 open. Bounded
// concurrency keeps the burst small; per-host timeout keeps overall
// wall-clock predictable. Results land in the inventory under Source="snmp".
func (s *Scanner) snmpProbeAll(ctx context.Context, community string, timeout time.Duration) {
	if s == nil || s.Inventory == nil || community == "" {
		return
	}
	if timeout <= 0 {
		timeout = time.Second
	}
	devs := s.Inventory.Snapshot()
	type job struct{ ip string }
	jobs := make(chan job, 8)
	doneCh := make(chan struct{})
	const workers = 16
	for i := 0; i < workers; i++ {
		go func() {
			for j := range jobs {
				if ctx.Err() != nil {
					continue
				}
				if d, err := SNMPGet(ctx, j.ip, community, timeout); err == nil {
					d.IP = j.ip
					d.Source = "snmp"
					if d.Hostname == "" {
						d.Hostname = d.SysName
					}
					if cls := classifyFromSNMP(d); cls != "" {
						d.DeviceType = cls
					}
					s.Inventory.Observe(d)
				}
			}
			doneCh <- struct{}{}
		}()
	}
	for _, d := range devs {
		// Only bother for hosts whose UDP/161 looked open. The earlier
		// UDPProbe records that; a host with no open-port info gets
		// queried optimistically once per slow tick.
		eligible := false
		for _, p := range d.OpenPorts {
			if p == 161 {
				eligible = true
				break
			}
		}
		if !eligible && len(d.OpenPorts) > 0 {
			continue
		}
		jobs <- job{ip: d.IP}
	}
	close(jobs)
	for i := 0; i < workers; i++ {
		<-doneCh
	}
}

// SNMPGet asks one host for its system group and interface count over
// SNMPv2c. An error when the host does not answer or answers nothing.
func SNMPGet(ctx context.Context, ip, community string, timeout time.Duration) (Device, error) {
	var d Device
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return d, err
	}
	if community == "" {
		return d, errors.New("snmp: no community")
	}
	g := &gosnmp.GoSNMP{Target: addr.String(), Port: 161, Version: gosnmp.Version2c, Community: community,
		Timeout: timeout, Retries: 0, Context: ctx, MaxOids: gosnmp.MaxOids}
	if err := g.Connect(); err != nil {
		return d, err
	}
	defer g.Conn.Close()
	res, err := g.Get([]string{oidSysDescr, oidSysObjectID, oidSysUptime, oidSysContact, oidSysName, oidSysLocation, oidIfNumber})
	if err != nil {
		return d, err
	}
	if res.Error != gosnmp.NoError {
		return d, fmt.Errorf("snmp: %v", res.Error)
	}
	for _, v := range res.Variables {
		str := func() string {
			b, _ := v.Value.([]byte)
			return strings.TrimSpace(string(b))
		}
		switch strings.TrimPrefix(v.Name, ".") {
		case oidSysDescr:
			d.SysDescr = str()
		case oidSysObjectID:
			s, _ := v.Value.(string)
			d.SysObjectID = strings.TrimPrefix(s, ".")
		case oidSysUptime:
			if n := gosnmp.ToBigInt(v.Value); n != nil {
				d.SysUptime = formatTicks(n.Uint64())
			}
		case oidSysContact:
			d.SysContact = str()
		case oidSysName:
			d.SysName = str()
		case oidSysLocation:
			d.SysLocation = str()
		case oidIfNumber:
			if n := gosnmp.ToBigInt(v.Value); n != nil {
				d.IfCount = int(n.Int64())
			}
		}
	}
	if d.SysName == "" && d.SysDescr == "" {
		return d, errors.New("snmp: empty response")
	}
	return d, nil
}

// classifyFromSNMP infers a coarse DeviceType from sysDescr and the
// interface count. Cheap heuristics, never authoritative - meant to give
// the UI a column to colourise. Real classification would key off
// sysObjectID against a vendor MIB index.
func classifyFromSNMP(d Device) string {
	desc := strings.ToLower(d.SysDescr)
	switch {
	case strings.Contains(desc, "router"), strings.Contains(desc, "mikrotik"), strings.Contains(desc, "ios"):
		return "router"
	case strings.Contains(desc, "switch"), strings.Contains(desc, "catalyst"), strings.Contains(desc, "procurve"):
		return "switch"
	case strings.Contains(desc, "access point"), strings.Contains(desc, "aironet"), strings.Contains(desc, "unifi"):
		return "ap"
	case strings.Contains(desc, "printer"), strings.Contains(desc, "jetdirect"):
		return "printer"
	case strings.Contains(desc, "linux"), strings.Contains(desc, "ubuntu"), strings.Contains(desc, "debian"):
		if d.IfCount > 4 {
			return "server"
		}
		return "workstation"
	case strings.Contains(desc, "windows"):
		return "workstation"
	case strings.Contains(desc, "esxi"), strings.Contains(desc, "vmware"):
		return "hypervisor"
	}
	return ""
}

// formatTicks renders a TimeTicks value (hundredths of a second since
// agent boot) as a duration string like "12d 4h 3m". A close-enough
// approximation - SNMP TimeTicks wrap every ~497 days.
func formatTicks(ticks uint64) string {
	secs := ticks / 100
	d := secs / 86400
	h := (secs % 86400) / 3600
	m := (secs % 3600) / 60
	if d > 0 {
		return fmt.Sprintf("%dd %dh %dm", d, h, m)
	}
	if h > 0 {
		return fmt.Sprintf("%dh %dm", h, m)
	}
	return fmt.Sprintf("%ds", secs)
}
