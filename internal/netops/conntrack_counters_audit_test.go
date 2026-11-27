package netops

import (
	"encoding/json"
	"strings"
	"testing"
)

// Flow counter audit (docs/references/audits/flow-counters-audit.md). These tests
// describe what the conntrack read must provide for byte and packet counters
// to be right; they failed on the code as audited and guard the fixes (ADR flow counters).

// ctMsg builds one CTNETLINK message body for a TCP connection
// 192.168.1.50:51000 -> 93.184.216.34:443 with the given status word and,
// when counters is true, 10 packets / 1000 bytes in the original direction
// and 8 packets / 6400 bytes in the reply direction.
func ctMsg(status uint32, counters bool) []byte {
	orig := append(ctIPv4Tuple("192.168.1.50", "93.184.216.34"), ctProtoTuple(6, 51000, 443)...)
	reply := append(ctIPv4Tuple("93.184.216.34", "192.168.1.50"), ctProtoTuple(6, 443, 51000)...)
	var msg []byte
	msg = append(msg, encodeAttr(ctaTupleOrig|nlaFNested, orig)...)
	msg = append(msg, encodeAttr(ctaTupleReply|nlaFNested, reply)...)
	msg = append(msg, encodeAttr(ctaStatus, be32(status))...)
	msg = append(msg, encodeAttr(ctaTimeout, be32(300))...)
	if counters {
		msg = append(msg, encodeAttr(ctaCountersOrig|nlaFNested, ctCounters(10, 1000))...)
		msg = append(msg, encodeAttr(ctaCountersReply|nlaFNested, ctCounters(8, 6400))...)
	}
	return msg
}

func ctJSON(t *testing.T, f ConntrackFlow) map[string]any {
	t.Helper()
	b, err := json.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// TestFlowCountersAccountingSysctlAllowed (cause 1): the kernel counts bytes
// and packets per connection only with net.netfilter.nf_conntrack_acct=1,
// which is 0 on stock Debian and Ubuntu. The privileged side changes only the
// sysctls on its allow list, so nothing in Testudo can switch accounting on.
func TestFlowCountersAccountingSysctlAllowed(t *testing.T) {
	r := SysctlRequest{Key: "net/netfilter/nf_conntrack_acct", Value: "1"}
	if err := r.validate(); err != nil {
		t.Errorf("the privileged side refuses to enable conntrack accounting: %v", err)
	}
}

// TestFlowCountersAccountingMissingIsNotZero (cause 1): a connection the
// kernel did not count (no CTA_COUNTERS_* attributes: accounting off, or the
// entry was created before it was switched on) must not read as a connection
// that carried 0 bytes. The JSON the views get has to say "not counted".
func TestFlowCountersAccountingMissingIsNotZero(t *testing.T) {
	f, ok := parseCtAttrs(ctMsg(ipsSeenReply|ipsAssured, false))
	if !ok {
		t.Fatal("parse failed")
	}
	m := ctJSON(t, f)
	v, has := m["bytes"]
	if !has || v == nil {
		return // absent or null: "not counted" is distinguishable
	}
	for k, x := range m {
		if (strings.Contains(k, "count") || strings.Contains(k, "acct")) && x == false {
			return // an explicit "not counted" flag
		}
	}
	t.Errorf("an uncounted connection is reported as %v bytes with no 'not counted' marker: %s", v, mustJSON(m))
}

// TestFlowCountersDirectionConntrackKeepsOrigAndReply (cause 3): the kernel
// reports the original (client to server) and the reply (server to client)
// direction separately. The read must keep them apart; today it adds them up
// into one number, so no view can show upload against download.
func TestFlowCountersDirectionConntrackKeepsOrigAndReply(t *testing.T) {
	f, ok := parseCtAttrs(ctMsg(ipsSeenReply|ipsAssured, true))
	if !ok {
		t.Fatal("parse failed")
	}
	if f.Bytes != 7400 || f.Packets != 18 {
		t.Errorf("totals = %d bytes / %d packets, want 7400 / 18", f.Bytes, f.Packets)
	}
	m := ctJSON(t, f)
	want := map[string]float64{"orig_bytes": 1000, "orig_packets": 10, "reply_bytes": 6400, "reply_packets": 8}
	for k, v := range want {
		if got, ok := m[k].(float64); !ok || got != v {
			t.Errorf("%s = %v, want %v (directional counters are lost): %s", k, m[k], v, mustJSON(m))
		}
	}
}

// TestFlowCountersOffloadStatusExposed (cause 2): an entry on a flowtable
// carries IPS_OFFLOAD (bit 14) or IPS_HW_OFFLOAD (bit 15). Unless the
// flowtable counts, its counters stop at the moment of offload; the views
// must at least know the entry is offloaded so they can say the figure is
// approximate.
func TestFlowCountersOffloadStatusExposed(t *testing.T) {
	const ipsOffload = 1 << 14
	f, ok := parseCtAttrs(ctMsg(ipsSeenReply|ipsAssured|ipsOffload, true))
	if !ok {
		t.Fatal("parse failed")
	}
	m := ctJSON(t, f)
	for k, v := range m {
		if strings.Contains(k, "offload") && v == true {
			return
		}
	}
	if strings.Contains(strings.ToLower(f.State), "offload") {
		return
	}
	t.Errorf("an offloaded entry is indistinguishable from a slow-path one: state %q, %s", f.State, mustJSON(m))
}

// TestFlowCountersConfirmedIsNotNAT (found during the audit): the IPS_*
// constants are off by one bit. IPS_SRC_NAT is bit 4 (0x10) and IPS_DST_NAT
// bit 5 (0x20) in linux/netfilter/nf_conntrack_common.h; the code uses 0x08
// (IPS_CONFIRMED) and 0x10. Every confirmed connection reads as translated
// ("natted": true), so the NAT-only conntrack query used for flow
// attribution returns the whole table and the Sessions view's "Translated
// to" column is filled for untranslated connections.
func TestFlowCountersConfirmedIsNotNAT(t *testing.T) {
	const ipsConfirmed = 1 << 3
	f, ok := parseCtAttrs(ctMsg(ipsSeenReply|ipsAssured|ipsConfirmed, true))
	if !ok {
		t.Fatal("parse failed")
	}
	if f.NATed {
		t.Errorf("a confirmed, untranslated connection reads as NATed")
	}
	const ipsDstNAT = 1 << 5
	g, _ := parseCtAttrs(ctMsg(ipsSeenReply|ipsAssured|ipsConfirmed|ipsDstNAT, true))
	if !g.NATed {
		t.Errorf("a destination-translated connection (IPS_DST_NAT, bit 5) does not read as NATed")
	}
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
