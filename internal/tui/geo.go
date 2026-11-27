package tui

import (
	"strings"

	"github.com/noahzmr/testudo/internal/discovery"
	"github.com/noahzmr/testudo/internal/engine"
	"github.com/noahzmr/testudo/internal/flows"
)

// geoCellForFlow renders the "GEO/THREAT" cell for one flow: what the
// external data says of the remote end (B first, then A), or "-". The
// lookups are in memory and take microseconds: the render loop never waits.
func geoCellForFlow(eng *engine.Engine, f flows.FlowStats) string {
	for _, ip := range []string{f.Key.B.IP, f.Key.A.IP} {
		if g, ok := eng.GeoOf(ip); ok {
			return renderGeoCell(g)
		}
	}
	return dimStyle.Render("-")
}

// geoCellForDevice renders the same cell for a device row.
func geoCellForDevice(d discovery.Device) string {
	if d.CountryISO == "" && d.ASN == 0 && d.ThreatLevel == "" {
		return dimStyle.Render("-")
	}
	return renderGeoCell(discovery.GeoAnnotation{CountryISO: d.CountryISO, ASN: d.ASN, ASOrg: d.ASOrg, ThreatLevel: d.ThreatLevel,
		IsTor: d.IsTor, IsAnonymous: d.IsAnonymous, IsHosting: d.IsHosting})
}

// renderGeoCell formats an annotation into the table cell: "CC AS12345 ⚠tor".
// The threat tag is colour-tinted so high-risk flows stand out at a glance.
func renderGeoCell(r discovery.GeoAnnotation) string {
	parts := []string{}
	if r.CountryISO != "" {
		parts = append(parts, r.CountryISO)
	}
	if r.ASN != 0 {
		parts = append(parts, asNumberString(r.ASN))
	}
	if tag := threatTag(r); tag != "" {
		parts = append(parts, tag)
	}
	if len(parts) == 0 {
		return dimStyle.Render("-")
	}
	return strings.Join(parts, " ")
}

func asNumberString(asn uint) string {
	return "AS" + uintToString(asn)
}

func uintToString(v uint) string {
	if v == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
}

// threatTag returns a colourised badge for the most concerning anonymity
// flag set on r. Empty when r carries no anonymity signal.
func threatTag(r discovery.GeoAnnotation) string {
	switch {
	case r.IsTor:
		return errStyle.Render("⚠tor")
	case r.IsResidProxy:
		return errStyle.Render("⚠proxy")
	case r.IsVPN:
		return warnStyle.Render("⚠vpn")
	case r.IsPublicProxy:
		return warnStyle.Render("⚠proxy")
	case r.IsAnonymous:
		return warnStyle.Render("⚠anon")
	case r.IsHosting:
		return dimStyle.Render("host")
	}
	return ""
}
