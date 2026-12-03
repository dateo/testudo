---
type: Architecture Decision
title: "ADR: network device views (prompt 9, step 2)"
description: "How Testudo reads switches, access points and routers over SNMP with gosnmp, and which network device views the console shows from what they report."
status: stable
tags: [decisions, architecture-decision]
timestamp: "2026-11-24T13:25:16Z"
generated: { by: docs-agent/1, at: 2026-11-24T13:25:16Z }
---

# ADR: network device views (prompt 9, step 2)

Status: **approved 2026-11-24** (all of N1–N10; fixtures recorded from
the owner's lab devices where reachable; UniFi first; the active scan's
`public` probe stays as an explicit opt-in, see N2). Context: [audit.md](../references/audits/network-devices-audit.md)
and the artboards beside it. These decisions build on
[ADR 0018](0018-infrastructure-discovery.md) (infrastructure
discovery over SNMP), which stays; where one of them changes 0018 it
says so. Testudo **reads** network devices and never writes to them: no
SNMP set, no pushed configuration. Nothing is built until these are
approved.

## N1. SNMP client: keep gosnmp

**Decision.** Keep `github.com/gosnmp/gosnmp` (BSD-2-Clause, pure Go,
already in `go.mod` since ADR 0018) rather than extending the
hand-rolled client: it already does BulkWalk, GETNEXT for v1-only
gear, and USM with SHA-1 to SHA-512 and AES-128/192/256, including the
Cisco key-extension variants (`AES192C`, `AES256C`), which the
`snmp_profile` gains as "AES-192 (Cisco)" and "AES-256 (Cisco)". MD5
and DES stay refused.

The hand-rolled `internal/discovery/snmp.go` probe moves onto gosnmp,
so there is one SNMP code path; the active scan uses it only when its
opt-in is on (N2).

Tests run every parser against **recorded walks** through the existing
`Walker` interface (a replay walker reads a fixture file). A recorder,
`testudo infra record <address> --profile <name> [--out file]`, walks
the tables of N4 and writes the fixture **anonymised** (MACs, addresses,
system names, serials, contacts and locations replaced consistently, so
tables still join); fixtures say whether they were recorded or written
from documentation (audit §5).

**Costs / rules out.** We depend on gosnmp's USM for v3 correctness
(covered by the real-agent test, `agent_linux_test.go`).

## N2. Credentials and `public`

**Decision.** Credentials stay in `snmp_profile` with its secrets as
credentials (ADR 0007), and a discovery says which profiles to try in
which networks (as in 0018). New rules:

- **No implicit community anywhere.** `config.SNMPCommunity` loses its
  `"public"` default. The active scan's SNMPv2c probe stays as an
  **explicit opt-in** (decided at approval): off by default, turned on
  per scan with the community given, and the scan's form and results
  carry a visible warning. Polling goes only to addresses inside a
  discovery's networks or to adopted devices (N6).
- **v2c is an opt-in per discovery**: `allow_v2c` (default off). A v2c
  profile in a discovery without it is never used, and the discovery's
  form shows a warning ("SNMPv2c sends the community in clear text").
- **"Is `public` open?" is a check, not a default**: a discovery may
  turn on `check_public` (needs `allow_v2c`); then each device in its
  networks is asked once a day for sysObjectID.0 with community
  `public`, audited per device. An answer is a finding (N8); without
  the opt-in the Configuration page says "not checked".
- Every poll is audited per credential (who, which device, which
  profile, when), rate-limited (N3); a secret is never shown again after
  saving (as every credential).

**Costs / rules out.** An existing scan that relied on the implicit
`public` stops reading system names until its opt-in is turned on; the
upgrade note says so.

## N3. Collection scheduler and limits

**Decision.** A long-running scheduler replaces "one job polls
everything every ≥ 5 min". Each known device has its own state and is
read by **section**, each on its interval:

| Section | Tables | Every |
| --- | --- | --- |
| state | ifTable/ifXTable states and 64-bit counters, errors, discards, EtherLike duplex and FCS, STP port states, PoE port status | 60 s |
| addresses | dot1q/dot1d FDB, ARP | 5 min (a core switch's FDB is large) |
| configuration | port alias, admin state, VLANs, PVID, egress/untagged, STP configuration, PoE configuration, LAG, LLDP local and remote | 15 min |
| inventory | system, ENTITY-MIB | 1 h |

- One session per device at a time; at most 8 devices in flight (as
  today, a setting); at most 20 requests per second per device;
  max-repetitions 25; timeout 2 s, 1 retry (profile overrides).
- Back-off: a device that does not answer is retried at 1, 2, 4 … up to
  30 minutes, and shown "unreachable since …" after three misses; the
  first answer resets it.
- Each section keeps when it was read and by which method; a section
  older than three intervals is **stale** and every page shows it so
  (DataSourceChip), never an old value as current.
- The discovery's `every` becomes the **crawl** interval only (finding
  new devices through seeds and neighbours); known devices follow the
  table above. "Read now" (`POST /api/v1/infra-devices/{id}/read`) reads
  one device's sections at once; "Discover devices" runs a crawl (still a
  job, ADR 0012).
- The node that polls is still the one the discovery's scope applies
  to; adopted devices are polled by the node of their site.

**Costs / rules out.** More SNMP traffic than today on a 40-switch site
(about 1 kB/s on average); a switch with a slow agent may need its
intervals raised (a per-device setting on adoption, N6).

## N4. What is read, and vendor adapters

**Decision.** In addition to ADR 0018's tables:

| MIB | Tables | Gives |
| --- | --- | --- |
| IF-MIB | ifHCIn/OutOctets, ifIn/OutErrors, ifIn/OutDiscards, ifHighSpeed (already walked, now parsed) | traffic, errors, discards |
| EtherLike-MIB | dot3StatsDuplexStatus, dot3StatsFCSErrors | duplex, CRC errors |
| BRIDGE-MIB, RSTP-MIB | dot1dStp (root, priority), dot1dStpPortTable (state), RSTP port role where present | spanning tree |
| POWER-ETHERNET-MIB | pethMainPseTable (budget, consumption), pethPsePortTable (class, status) | PoE |
| IEEE8023-LAG-MIB, IF-MIB ifStackTable | aggregator membership | LAGs |
| ENTITY-MIB | full entPhysicalTable (modules, stack members, entPhysicalParentRelPos) | stack and front-panel order |

Per-port traffic goes into the metrics store of ADR O1 as its own
namespace with its own cap (in and out per port, 5-minute points for 7
days and hourly for 90 days; audit §6), so the port page draws 24 h and
7 days.

**Vendor adapters** live in `internal/infra/vendor/`, chosen by the
sysObjectID's enterprise, each small and tested against its fixtures:

- **Cisco IOS / IOS-XE**: BRIDGE-MIB per VLAN through the SNMPv3
  context `vlan-<id>` (or the community `<community>@<vlan>` on v2c), the
  VLAN list from CISCO-VTP-MIB, stack member numbering, voice VLAN and
  PortFast/BPDU guard from CISCO-VLAN-MEMBERSHIP-MIB and
  CISCO-STP-EXTENSIONS-MIB.
- **Aruba / HPE (ArubaOS-Switch, AOS-CX)**: port naming, the bridge-port
  mapping where it differs from ifIndex.
- **Generic** (smart switches that implement Q-BRIDGE/LLDP): the
  standard path; anything missing is "not reported".

**Costs / rules out.** Settings outside these MIBs (port security,
storm control, ACLs) stay "not reported over SNMP" until a read-only
SSH/API ADR.

## N5. Observed data, snapshots and history

**Decision.** Observed state is discovery data, never model objects:

- **Newest record** per device and section in SQLite (`infra_devices`
  grows a row per section with `read_at` and `method`).
- **Configuration snapshots**: the configuration and inventory sections
  as canonical JSON, gzip, under `<storage>/netdev/<device>/`, taken when
  their hash changes and once a day; kept 90 days (a node setting).
- A **diff** service compares two snapshots and answers ConfigDiffRows:
  setting path (`Gi1/0/14 · access VLAN`), before, after, when it was
  first seen, and its **effect** where one is known (the host behind
  the port, the Testudo interface for the VLAN).
- **MAC history**: `infra_macs` (device, MAC, VLAN, port, first seen,
  last seen), updated with each address read; rows unseen for 30 days
  go. A MAC that appears on another edge port is a **move**.
- **Events** (link up/down, speed/duplex, VLAN change, MAC move, PoE
  change, firmware change, neighbour new/gone) go to the log store in a
  new category **netdev** ("Network devices" in Logs), with the log
  store's retention; `infra_changes` stays as the device's own list
  (0018) and keeps 90 days instead of 30.

**Costs / rules out.** About 400 MB on a 40-switch site (audit §6).

## N6. Adoption, and "Mark as intended"

**Decision.** A new global kind **`network_device`** adopts a
discovered device: match (chassis id, else management address), name,
site, management address, profile, expected role (core, distribution,
access, access point, router, firewall, other), interval overrides, and
the vendor adapter when the guess is wrong. Observed data attaches to it
by the match; an adopted device is polled even outside a discovery's
networks, by the node of its site. Unadopted devices found by a crawl
keep showing, marked "not adopted".

`device_class` stays for what is not polled (hosts and other devices on
ports); for a polled device the `network_device`'s role wins.

A second kind, **`check_exception`**, records "Mark as intended": the
check, its subject (device, port, VLAN or MAC), the reason, who, and an
optional end. A finding with an exception is shown as intended, not
raised. Both kinds change nothing running, so they apply directly (ADR
0017).

**Costs / rules out.** Two new kinds, a schema version step (no
migration of existing data).

## N7. Physical topology and "Where is it plugged in?"

**Decision.** The graph is built from every device's LLDP and CDP
tables plus Testudo's passive LLDP on its own ports (which names the
switch port the firewall is plugged into). Each port gets a **role**:

- **uplink**: an LLDP/CDP neighbour that is a bridge, router or
  firewall; **AP port**: a neighbour that is an access point;
- **LAG member** (grouped into its aggregator), **STP-blocked** (drawn
  dotted, never part of a path);
- **edge**: everything else.

**Resolution** of a MAC, address, host or device name: find the MAC
(from ARP, the host object or the inventory), then every port that
learned it; drop uplinks, trunks with an LLDP neighbour, LAG members
(use the aggregator) and STP-blocked ports; of what remains the port
with the fewest MACs wins; behind an AP port the answer is "behind
<AP>" (and the radio, with a controller, N9). Then the **path**: the
shortest path over unblocked links from that port to a Testudo node,
ending at the Testudo interface whose VLAN carries the MAC's VLAN, and
that interface's zone. An ambiguous answer says so and lists the
candidates.

Layouts: **Layers** (Testudo and WAN on top, then switches by distance,
edge groups below) and **Ring**; width = speed, dashed = down, dotted =
STP-blocked; edge devices are grouped per switch and kind beyond four.

## N8. Checks against Testudo

**Decision.** `internal/netcheck`: pure functions over the observed data,
the model and the device inventory, run after each configuration or
address read. Each finding has a stable id (check + subject), severity,
**both sides named** ("Testudo: eth3.40 WLAN" / "sw-core-01: Te1/1/1
allows 10, 20, 30"), the consequence in one line, and actions:

| Check | Severity |
| --- | --- |
| VLAN of a Testudo VLAN interface not allowed on the trunk to the firewall | error |
| VLAN only on the switch, carried to no Testudo interface | info |
| Host object's zone or VLAN differs from its port's VLAN | warn |
| Wireless network mapped to a VLAN that never reaches the firewall (controller) | warn |
| Unknown MAC on an access port; several MACs on an access port; MAC moved | info / warn / info |
| Half duplex; speed below the port's capability; errors rising (> 0.1 % of frames over 15 min) | warn |
| PoE budget over 80 % | warn |
| SNMPv2c community `public` open (only with N2's opt-in) | error |
| Firmware below the baseline or past end of support | warn / error |

**Actions** fix only Testudo's side (update the host, create a VLAN
interface or segment, prefilled forms) or give the **switch command to
copy** from per-vendor templates (Cisco IOS/IOS-XE, Aruba OS-Switch and
AOS-CX; for others the change in words). "Mark as intended" writes a
`check_exception` (N6). Nothing is ever sent to the device.

**Firmware** needs data the console does not have offline: a global
kind **`firmware_baseline`** (vendor, model pattern, minimum version,
end of support) that the admin keeps; no lookup on the internet.

Findings feed the Network devices overview's attention line and the
Overview's "Needs you" (prompt 8), with the anomaly grouping.

## N9. Access points: one controller integration

**Decision.** Without a controller, an access point shows what LLDP,
ARP and the switch know (identity, uplink, PoE, VLANs) and its Radios
and Clients tabs say they need a controller. The first integration is
**UniFi Network** (local controller API, read only): a global kind
`wireless_controller` (type `unifi`, URL, site, credential for a
read-only local account, CA or pinned certificate), polled every 60 s
for APs, radios (channel, width, power, utilisation), client counts,
and each wireless network's VLAN. Omada and Aruba follow as adapters of
the same kind, each behind its own short ADR. Read-only SSH/API for full
running configurations is a later ADR.

**Costs / rules out.** One vendor's API first; its API is unofficial
and may change between controller releases (the adapter is tested
against recorded responses, anonymised like N1's fixtures).

## N10. Screens and components

**Decision.** The components of `NetDevice-Components` go into the
design guide first (README, preview, `index.d.ts`): PortTile, FrontPanel
(8; 24+4; 48+4 in two rows, odd on top; one panel per stack member;
order from N4, else the port name, else ifIndex, said so), LinkBadge,
VlanChip and VLAN cell (colour `chart-((id mod 8)+1)`, the number always
beside it), PoeMeter (amber over 80 %), DataSourceChip (method and age,
stale state), NeighbourRow, PathHop, ConfigDiffRow, MismatchCallout, and
the device-kind icons from the Lucide sprite.

**Network devices** becomes its own entry under Inventory (audit D1;
Devices › Infrastructure redirects), with the overview on the
OverviewPage template (a definition, prompt 8), All devices, Physical
topology, Firmware and Credentials. The **device page** has tabs
Overview, Ports, Neighbours, VLANs, Addresses, Configuration, History
(switches) and Overview, Radios, Clients, Neighbours, Configuration,
History (access points). The **port page** (full page and SideSheet)
serves switch ports and **Testudo's own interfaces** alike.

## Order of work (after approval)

1. N1/N2: profile options, the `public` removal, recorder and replay
   walker; fixtures.
2. N3/N4: scheduler, sections, the new tables, vendor adapters.
3. N5/N6: section store, snapshots, diff, MAC history, events;
   `network_device`, `check_exception`, `firmware_baseline`.
4. N7: port roles, topology, resolution.
5. N8: checks.
6. N10: components in the guide; Network devices overview; device tabs;
   port pages (access, trunk); physical topology.
7. N9: access point view with the UniFi integration.
8. Tests as the brief lists them; screenshots next to each artboard.

## Answers at approval (2026-11-24)

1. N1–N10 approved as written.
2. Lab devices exist: the recorder comes first, so walks from them can
   be added; vendors not reachable get documented fixtures.
3. UniFi is the first controller integration.
4. The active scan keeps its SNMPv2c probe as an explicit opt-in (N2).

## As built (2026-11-24)

N1 to N10 are built in the order above, UniFi included. Where the build
differs from the text, or stops short of it:

**N1.** gosnmp v1.47.0 as written. The privacy names now map as the
standards say: AES-192 and AES-256 are Blumenthal's key extension,
AES-192-C and AES-256-C Reeder's (Cisco's); before, AES-256 was sent as
Cisco's, which fails against a net-snmp or Aruba agent when the
authentication is SHA-1 to SHA-256 (`TestPrivacyVariantsOfARealAgent`
shows it against a real snmpd). `testudo infra record` writes a walk as
an `.snmprec` file, anonymised unless `--raw`: the OUI stays, addresses
are renumbered into 10/8, names, serials, locations and port
descriptions are replaced, interface names stay. Passwords come from
files or `TESTUDO_SNMP_*`, never the command line. The replay walker
serves those files to every reader test. **Not yet:** walks recorded
from the lab's switches and controller. Until they are added to
`internal/infra/testdata/`, the vendor tests run against walks written
from the MIBs (Cisco, Aruba CX, a standard switch) and a recorded walk
of a real net-snmp agent. The standard MIB modules the code reads (20
IETF, IANA and IEEE modules) are copied into `internal/infra/mibs/`, and
a test checks every OID the code uses against them. Vendor MIBs are not
shipped; their OIDs are written in the adapters with the module named.

**N2.** As written. A v2c profile is used only where its range or
discovery has "Allow SNMPv2c", and the daily check for `public` only
where "Check for community public" is set too. The active scan's probe
asks with the community in the node settings ("Network scan"), empty by
default, so no scan sends `public` unless someone enters it. Each use of
a credential is recorded on the credential; a failed read is logged
once per credential and error.

**N3.** As written: eight workers, one session per device, 20 requests
a second per device, sections every hour (inventory), 15 minutes
(configuration), 60 s (state) and 5 minutes (addresses), back-off 1, 2,
4 … up to 30 minutes, unreachable after three missed reads. Read now
reads every section at once.

**N4.** The adapters are Cisco (VTP and per-VLAN bridge contexts,
trunks, voice VLAN, STP extensions, PoE, stack) and Aruba CX (PoE in
mW). An adapter is chosen by the sysObjectID's enterprise, or forced on
an adopted device. Other vendors are read through the standard MIBs.

**N5.** Port traffic is its own store under `<storage>/netdev/ports`
(5 minutes for 7 days, 1 hour for 90 days, at most 10,000 ports).
Snapshots are gzip JSON under `<storage>/netdev/snapshots`, written on a
change or daily, kept 90 days. MAC history is the `infra_macs` table
(first and last seen, moves). Events go to the log category `netdev`
(90 days, 256 MB).

**N6.** `network_device`, `check_exception` and `firmware_baseline` as
written, plus `wireless_controller` (N9). "Mark as intended" asks why,
writes a `check_exception` and confirms it (it changes nothing that
runs); the finding stays visible, marked as intended.

**N7.** As written. The search "Where is it plugged in?" takes an
address, a MAC or a name and answers the edge port, a client behind an
access point, or several candidates when it cannot decide (said so),
with the path to Testudo and the interface and zone it arrives at.

**N8.** Fourteen checks in `internal/netcheck`. Each finding names both
sides, what follows from it and its actions (change Testudo, copy a
command for the device, mark as intended). The commands are given for
Cisco IOS, Aruba CX and ProCurve. A trunk's native VLAN towards Testudo
is not reported as missing, and a tagged VLAN without an interface on
Testudo is a warning ("arrives tagged and is dropped").

**N9.** UniFi as written: UniFi OS and classic controllers, read every
60 s by default (`every`, 30 s at the least). The certificate is pinned
by its SHA-256 or checked against the system's CAs. Clients per access
point are recorded as `ap_clients`. A controller's error is shown next
to its last good read. **Not yet:** recorded controller answers. The
tests use answers written from the API's known shapes.

**N10.** The ten components are in the guide and the gallery. Network
devices has Overview (a definition, `netdev`), All devices, Physical
topology (Layers and Ring, link styles for speed, down, blocked and
LAG, the locate panel), and the model's Credentials, Discovery,
Adopted, Firmware, Intended findings, Device classes and Controllers.
The device page and the port page (page and SideSheet) are built as
written, and an access point known only to its controller opens on the
controller's data. Testudo's own interfaces open on the same port page,
as the ports of the device Testudo (profile `local`). **Not yet:**
- Their traffic chart is empty, because the node's interface series
  are not in the port store.
- No link to the port page from Interfaces.
- No firmware page beyond the overview's Firmware panel and the
  baseline list.
- The screenshots beside the artboards are of sample data only.
- No Playwright walk in `scripts/` for these pages: they need seeded
  devices, which a console under test does not have.
