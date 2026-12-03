---
type: Reference
title: "Flow byte and packet counters: audit"
description: "Reported defect: byte and packet counters of flows are wrong or missing."
status: deprecated
tags: [moved]
timestamp: "2026-11-26T14:17:52Z"
generated: { by: docs-agent/1, at: 2026-11-26T14:17:52Z }
---

# Flow byte and packet counters: audit

Reported defect: byte and packet counters of flows are wrong or missing.
This audit checks six likely causes against the code, reproduces every
confirmed one with a test that fails today, and maps every traffic view to
its source, its direction definition and its unit. Nothing is fixed here.

Branch `feat/r14-audit`, 2026-11-26. File references are `path:line` on that
branch.

## How to run the failing tests

Unit tests (no privileges):

```sh
GOMAXPROCS=2 go test -p 2 -count=1 -run 'TestFlowCounters' \
  ./internal/netops ./internal/flows ./internal/ipfix ./internal/pam \
  ./internal/capture ./internal/fwrender ./internal/web
```

Real-kernel tests (they skip under plain `go test` on a host without
unprivileged user namespaces). Both names are in `pattern=` of
`scripts/netns-tests.sh`; to run only them:

```sh
t=$(mktemp -d)
CGO_ENABLED=0 go test -c -o $t/netops.test ./internal/netops
CGO_ENABLED=0 go test -c -o $t/fwstage.test ./internal/fwstage
for b in netops fwstage; do
  docker run --rm --privileged --network none -e TESTUDO_REQUIRE_NETNS=1 \
    -v $t:/t:ro testudo-netns:12 /t/$b.test -test.v -test.count=1 \
    -test.run '^(TestFlowCountersConntrackExactOnARealKernel|TestFlowCountersOffloadedFlowKeepsCountingOnARealKernel)$'
done
rm -rf $t
```

| Test | Package | Cause |
|---|---|---|
| TestFlowCountersAccountingSysctlAllowed | netops | 1 |
| TestFlowCountersAccountingMissingIsNotZero | netops | 1 |
| TestFlowCountersConntrackExactOnARealKernel (netns) | netops | 1, 3 |
| TestFlowCountersOffloadFlowtableCounts | fwrender | 2 |
| TestFlowCountersOffloadStatusExposed | netops | 2 |
| TestFlowCountersOffloadedFlowKeepsCountingOnARealKernel (netns) | fwstage | 2 |
| TestFlowCountersDirectionConntrackKeepsOrigAndReply | netops | 3 |
| TestFlowCountersDirectionSummarizeIsLocalSide | flows | 3 |
| TestFlowCountersDirectionIPFIXSourceIsInitiator | ipfix | 3 |
| TestFlowCountersDeltaIPFIXExportsDeltas | ipfix | 4 |
| TestFlowCountersDeltaDeviceBandwidthSurvivesFlowChurn | flows | 4 |
| TestFlowCountersDeltaGrantObservedBytesAccumulates | pam | 4 |
| TestFlowCountersForwardedFlowCountedOnce | flows | 4 |
| TestFlowCountersSourceLabelled | web | 5 |
| TestFlowCountersUnitsSameBytesOnL2AndL3 | capture | 5, 6 |
| TestFlowCountersUnitsOverviewMatchesTables | web | 6 |
| TestFlowCountersConfirmedIsNotNAT | netops | other |

All 17 fail on this branch; their output is quoted under each cause.

## Two independent counter pipelines

Testudo has two sources of per-flow counts, and the views mix them:

1. **Packet capture** (`internal/capture`, AF_PACKET on every up interface
   with an address, `capture.go:285`). Each frame goes into
   `flows.Aggregator.Update` (`capture.go:238`) with the captured frame
   length (`capture.go:264`). Flows are keyed per interface with endpoints
   in lexicographic order, A < B (`flows/flow.go:288-299`), and carry
   `Packets`, `Bytes`, `BytesAtoB`, `BytesBtoA`, cumulative since the flow
   entered the table. The table holds at most 4096 flows and evicts the
   least recently seen (`flows/flow.go:198`). It is empty while the capture
   is off. Flows created only by TCP telemetry (`ApplyTCPStats`,
   `flows/flow.go:234`) have no byte counts at all.
2. **Connection tracking** (`internal/netops/conntrack.go`, CTNETLINK dump
   through the privileged helper). `Packets` and `Bytes` are the sum of the
   original and reply counters (`conntrack.go:211-214`), in IP bytes,
   cumulative for the life of the kernel entry.

Rule counters (nftables `counter` per rule, keyed by the rule's object ID,
`fwstage/stage.go:495-512`), interface counters (netlink link stats,
`engine/engine.go:399-409`) and XDP drop counters (`xdp/xdp.go:431-433`)
are separate again.

## Cause 1: kernel accounting off

**Verified: yes.**

The kernel fills `CTA_COUNTERS_ORIG/REPLY` only when
`net.netfilter.nf_conntrack_acct=1`. A fresh network namespace on the test
image starts at 0 (the module default, as on stock Ubuntu and Debian); the
real-kernel test logs `nf_conntrack_acct in a fresh namespace: 0`.

Evidence:

* Nothing sets it. The privileged side changes only sysctls on an allow
  list, which holds `nf_conntrack_tcp_loose` alone (`netops/sysctl.go:22-24`);
  a request for `nf_conntrack_acct` is refused (`sysctl.go:27`). No other
  code writes `/proc/sys/net/netfilter` (only `nf_conntrack_count/max` are
  read, `collectors/l3.go:205-206`, `analyzers/netops.go:364-365`).
* Nothing reports it. Neither `internal/health` nor `internal/doctor`
  mentions conntrack accounting (no check reads the sysctl).
* A missing counter reads as zero. `ConntrackFlow.Packets/Bytes` are plain
  `uint64` without `omitempty` (`conntrack.go:34-35`); the comment at
  `conntrack.go:20-21` admits "0 when nf_conntrack_acct is off". Views print
  "0 B". Entries created while accounting was off never get counters, even
  after it is switched on.
* The Sankey, when it falls back to the connection table and every weight
  is 0, switches to counting sessions and says "by sessions: byte counts
  need the capture" (`web/assets/app.js:820-827`). The actual reason is the
  sysctl.

Tests and output:

```
--- FAIL: TestFlowCountersAccountingSysctlAllowed
    the privileged side refuses to enable conntrack accounting: sysctl:
    net/netfilter/nf_conntrack_acct=1 is not a setting Testudo changes
--- FAIL: TestFlowCountersAccountingMissingIsNotZero
    an uncounted connection is reported as 0 bytes with no 'not counted' marker:
    {"bytes":0,...,"packets":0,"proto":"tcp",...}
--- FAIL: TestFlowCountersConntrackExactOnARealKernel   (netns)
    nf_conntrack_acct in a fresh namespace: 0
    with nf_conntrack_acct=0 a connection of 1296 bytes reads as 0 bytes,
      not as 'not counted': {"bytes":0,...,"orig_dport":6001,...,"packets":0,...}
    Testudo cannot enable conntrack accounting: sysctl:
      net/netfilter/nf_conntrack_acct=1 is not a setting Testudo changes
```

Affected views: Sessions (`#/live/sessions`, Bytes column), Flows Sankey
without capture, PAM grant "Seen" (`app.js:1320`), TUI NAT/conntrack table
(`tui/tabs.go:1180`). The capture-based views are not affected.

## Cause 2: flow offload

**Verified: yes.**

`fwrender` renders a flowtable when the firewall policy sets `flow_offload`
(`fwrender/render.go:1916-1956`): `hook ingress priority filter`, the
devices, `flags offload` for hardware offload, and no `counter`. Established
TCP/UDP connections are added with `flow add @fastpath`
(`render.go:1955`). Once on the flowtable, packets skip the forward chain
and conntrack's slow path; the kernel updates the connection's counters
from the fast path only for a flowtable declared with `counter`
(`NF_FLOWTABLE_COUNTER`). Hardware-offloaded flows do not reach software
counters at all.

How offloaded flows are shown: not at all differently. The status parser
knows no `IPS_OFFLOAD` (bit 14) or `IPS_HW_OFFLOAD` (bit 15)
(`conntrack.go:79-84`), so an offloaded entry shows its frozen counters as
if they were current. The capture is not affected for software offload
(AF_PACKET taps sit before the ingress hook) but misses hardware-offloaded
traffic entirely. Rule counters behind `ct state established` never saw
these packets anyway (see "Other findings").

Tests and output:

```
--- FAIL: TestFlowCountersOffloadFlowtableCounts
    the flowtable does not count, so offloaded connections freeze their conntrack counters:
    flowtable fastpath {
        hook ingress priority filter
        devices = { "lan0", "lan1", "wan0", "wg0" }
    }
--- FAIL: TestFlowCountersOffloadStatusExposed
    an offloaded entry is indistinguishable from a slow-path one: state "ASSURED", {...}
--- FAIL: TestFlowCountersOffloadedFlowKeepsCountingOnARealKernel   (netns)
    an offloaded connection counted 0 bytes for 524288 bytes of payload
    (before 172, after 172): the flowtable has no counter
```

The real-kernel test switches accounting on itself, offloads a forwarded
TCP connection through Testudo's own rendered ruleset, echoes 256 KiB each
way and reads conntrack through `ListConntrackQuery`: the counters stay at
172 bytes.

Affected views: Sessions, PAM grant "Seen", Sankey without capture, any
future conntrack-based talker or rate. With hardware offload also the
capture-based Flows, Talkers, Sankey and overview panels.

## Cause 3: direction mix-up

**Verified: yes.** There is no single direction definition; four are in use
and none is "client perspective" consistently.

| Place | Definition used | file:line |
|---|---|---|
| Conntrack read | original + reply summed into one `Bytes`/`Packets`; direction lost | `netops/conntrack.go:211-214` |
| Capture flow key | A = lexicographically smaller "ip" string, then port; `BytesAtoB`/`BytesBtoA` | `flows/flow.go:288-299`, `flow.go:220-225` |
| `FlowSummary` (persisted flows, flow snapshots) | `BytesOut` = A to B, documented as "relative to the local endpoint" | `flows/flow.go:150-186`; used by `engine/engine.go:982-991`, `engine/quality.go:212-219` |
| IPFIX/NetFlow export | source = A, both directions' octets in one unidirectional record | `ipfix/manager.go:179-195` |
| Per-device bandwidth (rx/tx) | relative to each LAN endpoint; correct per flow | `flows/devicebw.go:58-72` |
| Topology edges | A to B and B to A separately | `topology/topology.go:80-101` |
| TUI Flows | "A => B" and "BYTE A=>B" (A to B only) | `tui/tabs.go:434`, `tabs.go:522` |
| Web Flows table | "End A" / "End B", total bytes only, no direction | `web/snapshot.go:253-264`, `app.js:703-725` |
| Web Sankey | "destination" = end with the lower port (`serverEnd`) or `orig_dst` | `app.js:784-791` |
| Overview "biggest sessions" | "From" = A, "To" = B | `web/overview_areas.go:985-995` |
| Sessions "Translated to" | `reply_src -> reply_dst`, the reverse of the translated forward tuple | `app.js:1554` |
| Talkers by host | remote end by RFC 1918 test; bytes both directions | `flows/rollup.go:44-90`, `rollup.go:148-163` |
| PAM grant | original source must be the peer; bytes both directions | `pam/pam.go:544-560` |

A is the client only when the client's address string sorts first. The
capture baseline relies on that: "The client address sorts below the
server address in both families" (`capture/baseline_linux_test.go:54-56`).
192.168.1.20 talking to 172.217.16.142 swaps: upload is filed as download
in the persisted flows and the flow snapshots, IPFIX names the server as
source, and the overview panel lists the server under "From".

Tests and output:

```
--- FAIL: TestFlowCountersDirectionConntrackKeepsOrigAndReply
    orig_bytes = <nil>, want 1000 (directional counters are lost)
    orig_packets = <nil>, want 10 / reply_bytes = <nil>, want 6400 / reply_packets = <nil>, want 8
--- FAIL: TestFlowCountersDirectionSummarizeIsLocalSide
    summary relative to 172.217.16.142: out=4500 in=100; want relative to the
      local host 192.168.1.20: out=100 in=4500
    endpoint A (shown as 'From') is 172.217.16.142:443, the server; the client is 192.168.1.20:50000
--- FAIL: TestFlowCountersDirectionIPFIXSourceIsInitiator
    client->server record: <nil>; want source 192.168.1.20:50000 with 100 octets;
      got records [{src:172.217.16.142 dst:192.168.1.20 sport:443 dport:50000 pkts:2 octets:4100}]
    server->client record carries 4100 octets, want 4000 (both directions folded into one record)
--- FAIL: TestFlowCountersConntrackExactOnARealKernel   (netns, accounting on)
    orig_bytes = <nil>, want 640 ; reply_bytes = <nil>, want 656
    orig_packets = <nil>, want 5 ; reply_packets = <nil>, want 2
```

With accounting on, the kernel total is exact: 1296 bytes, 7 packets for
5 x 100-byte requests and 2 x 300-byte replies (IP bytes); the split is lost.

The "Translated to" column (`app.js:1554`) has no test: the code lives in
the page closure. For a DNAT entry the reply tuple is backend to client;
the column prints that, the reverse of where the connection was sent. The
TUI prints the same pair under "REPLY (NAT)" (`tui/tabs.go:1192`), which is
accurate there.

Affected views: Sessions, Sankey (without capture), overview "biggest
sessions", persisted flows and replay (`tui/replay.go:240-241`), flow
snapshots ("what was talking at 02:00"), IPFIX/NetFlow collectors, PAM
grant. No view offers upload against download per connection.

## Cause 4: cumulative against delta

**Verified: yes**, in four places; the series store itself handles resets
correctly.

Correct handling (no test needed):

* Prometheus-to-series recorder: a counter that went down is a reset and
  that round is skipped; rates only from two rounds (`engine/metricsdb.go:75-84`).
* Interface bandwidth: negative deltas clamp to 0 (`metrics/bandwidth.go:78-92`).
  The bytes after a reset in that one interval are lost, never negative.
* Drops series: skipped when the sum went down (`web/series.go:72-75`).

Wrong:

1. **IPFIX/NetFlow export sends totals as deltas.** The template declares
   `packetDeltaCount` and `octetDeltaCount` (`ipfix/exporter.go:243-244`,
   `exporter.go:353`), but `toFlowRecs` copies the cumulative `f.Bytes` and
   `f.Packets` (`ipfix/manager.go:192-193`) of every flow in the table
   (`manager.go:150`) on every interval. A collector adds deltas, so a flow
   that lives for k intervals is counted about k times; idle flows are sent
   again until evicted.
2. **Per-device bandwidth differences the sum of cumulative counters**
   (`flows/devicebw.go:55-97`). When a flow leaves the table and another one
   carries traffic in the same bucket, the sum drops and the bucket records
   0 (`devicebw.go:88-93`).
3. **PAM grant "Seen" is a high-water mark of the live sum**
   (`pam/pam.go:561-562`): ended connections vanish from conntrack, so the
   figure is the largest instantaneous sum, not the traffic, and
   `ObservedFlows` is the largest number of concurrent connections.
4. **Double counting across interfaces.** The capture keys flows per
   interface, so a forwarded connection is one flow on the ingress and one
   on the egress interface (the baseline test expects 3 flows per
   interface for 3 conversations, `capture/baseline_linux_test.go:184-187`).
   `TopHosts`, `TopProcesses`, `TopServices` (`flows/rollup.go:44-155`),
   the overview protocol panel (`web/overview_areas.go:263-266`), the Sankey
   and `LANMatrix` add all of them. The same applies to a tunnel's inner
   flow and its carrier, a bridge and its port, and a load balancer's client
   and backend connections (linked by `Attrs.Conversation`, which no rollup
   reads).

Not verified: counters after HA failover. Conntrack entries replicated by
conntrackd start on the new active node with the counters the sync
carried; no Testudo view differences them, so there is no negative value,
but the figures of a failed-over connection were not checked against the
traffic.

Also cumulative without saying so: Flows, Talkers and the overview panels
show totals since the flow entered the table (capture start, last `Reset`,
or eviction), with no time window in the label, and the flow table carries
no per-flow rate.

Tests and output:

```
--- FAIL: TestFlowCountersDeltaIPFIXExportsDeltas
    second export: [{... pkts:2 octets:1300}]; want octetDeltaCount=300
      packetDeltaCount=1 (the growth since the first export)
    a collector summing the deltas sees 2300 octets, the flow carried 1300
--- FAIL: TestFlowCountersDeltaDeviceBandwidthSurvivesFlowChurn
    received in the last bucket = 0 bytes, want 4000 (the new flow's traffic)
--- FAIL: TestFlowCountersDeltaGrantObservedBytesAccumulates
    grant saw 1 flows / 100 bytes, want 2 flows / 150 bytes over its lifetime
--- FAIL: TestFlowCountersForwardedFlowCountedOnce
    host 10.77.2.2: 3000 bytes / 4 packets in 2 flows, want 1500 / 2 in 1 conversation
    service udp/5301: 3000 bytes, want 1500
```

Affected views: external IPFIX/NetFlow collectors, device detail bandwidth
chart, PAM grant "Seen", Talkers (hosts, processes, services), overview
traffic panels and "top app" KPI, Sankey, LAN matrix.

## Cause 5: sources disagree

**Verified: yes.**

Which source feeds which view is in the table below. Findings:

* **Two sources, no label.** A Flows row is capture data (L2 frame bytes,
  per interface) or a telemetry-only row with 0 bytes; the Sankey silently
  switches to conntrack (IP bytes, both directions, 0 without accounting)
  when the capture is off (`app.js:811-816`). `DataSourceChip`
  (`web/assets/netdev.js:189-190`) is used only by the network-device pages;
  no flow view uses it, and `flowView` / `conntrackFlowView` carry no source
  field (`web/snapshot.go:253-276`, `snapshot.go:510-523`).
* **Same conversation, different sizes.** Capture on Ethernet counts the
  frame including the 14-byte MAC header; capture on wg/tun/ppp, conntrack
  and nftables count the IP packet (see cause 6).
* **Truncated inputs.** The Flows table is the 100 most recent flows
  (`snapshot.go:808`), Talkers roll up the 500 most recent
  (`snapshot.go:1060`), the overview "biggest sessions" sorts the 100 most
  recent by bytes (`overview_areas.go:985-987`). A large flow that is not
  recent is absent from "biggest" and from the talkers. The Sessions page is
  the `ConntrackMaxRows` largest entries (`collectors/l3.go:200`). The
  overview "Sessions" panels count capture flows but link to the conntrack
  page (`overview_areas.go:974-995`).
* **IPFIX/NetFlow.** Testudo only exports; there is no collector, so no
  sampled data enters any view and no sampling factor needs scaling. The
  export is unsampled capture data and sends no `samplingInterval`, which is
  right for unsampled data. Its counter semantics are wrong (causes 3, 4).
* **XDP early drop.** Counts packets only, by reason, summed over CPUs
  (`xdp/xdp.go:431-433`, `xdp.go:643-656`). XDP drops before AF_PACKET and
  conntrack, so dropped traffic is in no flow view and not in the "drops"
  series, which sums the packets of blocking nftables rules only
  (`web/series.go:63-75`).
* **Load balancer proxy.** The client connection and the backend
  connection are two captured flows (and two conntrack entries); rollups
  count both (cause 4).
* **Rule counters** count only packets that reach the rule: behind
  `ct state established,related counter accept` (`fwrender/render.go:599`)
  that is the first packet(s) of each connection. The "Bytes" column of a
  rule (`app.js:1498`) is not the traffic the rule allowed.

Tests and output:

```
--- FAIL: TestFlowCountersSourceLabelled
    flowView has no source of its byte counters: {"proto":"",...,"packets":0,"bytes":0}
    conntrackFlowView has no source of its byte counters: {"proto":"",...,"packets":0,"bytes":0,"timeout_sec":0}
--- FAIL: TestFlowCountersUnitsSameBytesOnL2AndL3
    one 128-byte IP datagram counts 142 bytes on eth0 and 128 on wg0; conntrack counts 128
```

Affected views: all flow views; most visibly the Sankey (source changes
with the capture switch) and the overview panels against the live pages.

## Cause 6: units and formatting

**Verified: partly.** Bits against bytes is consistent; prefixes and the
byte definition are not; 64-bit handling is sound.

* **Bytes against bits.** Rates are bit/s with decimal prefixes everywhere
  (`web/series.go:52-53` multiplies by 8, `table.js:222`, `overview-page.js:51`,
  `engine/anomalies.go:84`). Counters are bytes. Consistent.
* **Binary against decimal prefixes.** Tables and the flows page use binary
  (1024, KiB/MiB: `table.js:221`, `app.js:362-368`); the overview panels
  use decimal (1000, KB/MB: `web/overview_areas.go:1406-1417`); the TUI uses
  binary with bare K/M/G (`tui/shared.go:165-176`). 1 MiB reads "1.0 MiB"
  in a table and "1.05 MB" on the overview.
* **What a byte is.** Capture: frame length, so Ethernet counts include the
  14-byte header and L3 interfaces do not (`capture/capture.go:262-265`).
  Conntrack and nftables: IP length. Link statistics: frame length.
  Packet counts from the capture are GRO/GSO super-packets, not wire
  packets. The privileged capture path reads frames into a 64 KiB buffer
  with plain `recvfrom` and reports `n` as the length
  (`capture/fdsource.go:34`, `fdsource.go:46-57`); a GRO packet larger than
  65536 bytes (BIG TCP, or 64 KiB plus the MAC header) is under-counted.
  `pcapgo` (the unprivileged path) uses `MSG_TRUNC` and the true length.
  Not covered by a test.
* **64-bit.** Every counter is `uint64` in Go (`flows/flow.go:39-46`,
  `conntrack.go:34-35`, `snapshot.go:262-263`); IPFIX uses 8-byte counters
  (`exporter.go:243-244`). No 32-bit truncation was found. Storage converts
  to `int64` (`engine/quality.go:218-219`, `storage/pam.go:303`), which only
  overflows past 2^63. JSON numbers become JavaScript doubles, exact to 2^53
  bytes (8 PiB), beyond any realistic flow, rule or interface counter. No
  failing test.

Tests and output:

```
--- FAIL: TestFlowCountersUnitsOverviewMatchesTables
    bytesWords(1048576) = "1.05 MB"; the tables print it in MiB
    bytesWords(1073741824) = "1.07 GB"; the tables print it in GiB
    bytesWords(1024) = "1.02 KB"; the tables print it in KiB
--- FAIL: TestFlowCountersUnitsSameBytesOnL2AndL3
    one 128-byte IP datagram counts 142 bytes on eth0 and 128 on wg0; conntrack counts 128
```

Affected views: overview panels and KPIs against every table; TUI; any
comparison of capture figures with Sessions, rule or link counters.

## View, source, direction, unit

| View | Source | Direction definition | Unit |
|---|---|---|---|
| Flow table (Web `#/live/flows`, TUI Flows) | capture, per interface, 100 most recent (`snapshot.go:808`); telemetry-only rows have 0 | End A / End B = lexicographic order; Web shows the total only, TUI adds A to B (`tabs.go:522`) | frame bytes since the flow entered the table; KiB (Web), K/M/G binary (TUI) |
| Sessions (Web `#/live/sessions`, TUI NAT) | conntrack, largest `ConntrackMaxRows` entries | original tuple as Source/Destination; bytes = original + reply; "Translated to" shows the reply tuple | IP bytes since the entry was created; 0 when accounting is off or offloaded; KiB |
| Talkers (hosts, processes, services) | capture, 500 most recent flows (`snapshot.go:1060`) | remote end by RFC 1918 test; both directions summed; forwarded flows counted per interface | frame bytes, cumulative; KiB (tables), KB/MB (overview bars) |
| Sankey (Flows page, Traffic overview) | capture; conntrack when the capture table is empty | "destination" = end with the lower port, or `orig_dst`; total bytes | frame bytes or IP bytes depending on source; KiB |
| Overview KPIs and panels (traffic.top_app, talkers, services, protocols, sessions.*) | capture snapshot (top 100 / top 500 by recency) | "From"/"To" = A/B | cumulative frame bytes; decimal KB/MB |
| Per-rule counters (Firewall rules, NAT, Prometheus `testudo_firewall_rule_*_total`) | nftables rule counters by object ID (`fwstage/stage.go:495`) | packets that reached the rule (new connections only behind the established accept) | IP bytes since the last apply (the table is deleted and reloaded, `render.go:662`); KiB |
| Per-user counters (PAM grant "Seen") | conntrack, original source = the user's peers | both directions summed | largest instantaneous IP-byte sum, not cumulative; KiB |
| Per-interface counters (Interfaces, throughput charts, series) | netlink link stats (`engine/engine.go:399-409`) | rx/tx of the interface | frame bytes; rates in bit/s, decimal |
| Per-device bandwidth (device detail) | capture | rx/tx relative to the LAN host | frame bytes per 5 s bucket, from deltas of summed totals |
| IPFIX/NetFlow export | capture | source = A (lexicographic), both directions in one record | cumulative frame bytes sent as deltas |

## Other findings

* **NAT flag off by one bit.** `ipsSrcNAT = 0x8` and `ipsDstNAT = 0x10`
  (`netops/conntrack.go:82-83`); the kernel's `IPS_SRC_NAT` is bit 4 (0x10)
  and `IPS_DST_NAT` bit 5 (0x20); 0x8 is `IPS_CONFIRMED`. Every confirmed
  connection reads as translated: the real-kernel test shows `"natted":true`
  for plain local UDP. The NAT-only query for flow attribution
  (`engine/flowattr.go:68`) gets the whole table up to its 50,000 limit
  (flowattr then filters by tuple, `flowattr/flowattr.go:135-137`), and the
  Sessions "Translated to" column and its facet are filled for
  untranslated connections. The existing fixture uses the same wrong
  constant (`conntrack_test.go:42`).

  ```
  --- FAIL: TestFlowCountersConfirmedIsNotNAT
      a confirmed, untranslated connection reads as NATed
  ```
* **Rule counters reset on every apply.** Each load deletes and recreates
  `inet testudo` (`fwrender/render.go:662`), so rule counters restart at
  every model change and every drift reload. The Web UI does not say "since
  the last apply".
* **Conntrack sort by bytes is meaningless without accounting.** The dump
  is sorted by `Bytes` and cut at `Limit` (`conntrack.go:161-165`); with
  accounting off every entry is 0, so "the heaviest entries" are arbitrary
  ones.
* **Persisted flow snapshots rank by cumulative bytes.** "What was talking
  at 02:00" orders by `bytes_in + bytes_out` of the cumulative totals
  (`storage/rollup.go:166-170`), not by what moved in that bucket.
