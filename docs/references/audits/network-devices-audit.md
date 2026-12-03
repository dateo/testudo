---
type: Reference
title: "Audit: network device views (prompt 9, step 1)"
description: "The brief describes only internal/discovery/snmp.go and passive LLDP."
status: deprecated
tags: [moved]
timestamp: "2026-12-03T14:15:21Z"
generated: { by: docs-agent/1, at: 2026-11-24T13:25:16Z }
---

# Audit: network device views (prompt 9, step 1)

No code. The drafts (canvas "Testudo Overview Dashboard Concepts",
artboards 29 to 38) are copied here: ten artboards as `*.dc.html`, the
part of the canvas index that holds them (`canvas.json`), and one
screenshot each under `screenshots/` (rendered from the copied files, so
the logo is missing; every value in them is sample data). Decisions are
in [adr-network-devices.md](../../decisions/0022-network-devices.md), waiting for
approval.

| Artboard | Screen |
| --- | --- |
| `Area-Infrastructure` | Network devices: overview (tabs Overview, All devices, Physical topology, Firmware, Credentials) |
| `Device-Ports` | Switch: FrontPanel with "Colour by", port table, selected port beside it |
| `Device-Config` | Switch: reported configuration by section with source and age, snapshots, diff, checks against Testudo |
| `Physical-Topology` | LLDP topology (Layers, Ring) and "Where is it plugged in?" |
| `Port-Access` | Access port: mismatch, position, traffic as % of link speed, connected device, path, settings with previous values, errors and events |
| `Port-Trunk` | Trunk to the firewall: both ends of the link, VLANs on the link against Testudo, traffic per VLAN, copyable switch command |
| `Device-VLANs` | VLAN × port matrix (untagged, tagged, missing), the Testudo interface per VLAN, findings |
| `Device-Addresses` | MAC table joined with ARP and hosts (filters Unknown, Moved, Several on one access port), neighbours |
| `Device-AP` | Access point: radios, wireless networks to Testudo zones, uplink, clients over the day |
| `NetDevice-Components` | PortTile, FrontPanel, LinkBadge, PoeMeter, VlanChip and VLAN cell, DataSourceChip, NeighbourRow, PathHop, ConfigDiffRow, MismatchCallout, device-kind icons |

## 1. The brief's "current state" is out of date

The brief describes only `internal/discovery/snmp.go` and passive LLDP.
Since ADR 0018 (2026-11-23) the repository has much more:

| Brief says | The repository has |
| --- | --- |
| Hand-rolled SNMPv2c GET, no walks, no v3 | `internal/infra/snmp.go`: `github.com/gosnmp/gosnmp` v1.47.0 (BSD-2-Clause, in `go.mod`), BulkWalk, SNMPv3 USM with SHA to SHA-512 and AES to AES-256 (MD5 and DES refused), v2c. The hand-rolled probe still exists for the active scan. |
| Credentials: none | `snmp_profile` (`internal/model/infra.go:13`): v3 user, levels, protocols, passwords and v2c community as credentials (ADR 0007), port, timeout, retries. |
| Only directly connected neighbours | `infra_discovery` (`internal/model/infra.go:56`): seeds, "Only within" networks, profiles, every (≥ 5 min), follow neighbours (a crawl over the LLDP/CDP management addresses), max devices. |
| No ports, VLANs, MAC tables | One BulkWalk per table (`internal/infra/poll.go:35-72`): system, ifTable, ifXTable, ipAddrTable, ipNetToMedia/PhysicalTable, entPhysicalTable, dot1dBasePortTable, dot1dTpFdbTable, dot1qTpFdbTable, dot1qVlanCurrent/StaticTable, dot1qPortVlanTable, lldpLocal, lldpRemTable, lldpRemManAddrTable, cdpCacheTable. Bridge port ↔ ifIndex mapping; PVID, tagged and untagged from the bitmaps. |
| No history | SQLite `infra_devices` (newest record per device as JSON) and `infra_changes` (port up/down, VLAN added/removed, neighbour new/gone, MAC on another port; 30 days) in `internal/storage/infra.go`; `infra.Diff` (`internal/infra/diff.go`). |
| No topology | `infra.BuildWith` (`internal/infra/graph.go`): links from LLDP/CDP matched by chassis id, name or management address; hosts on the edge port (a port with an LLDP neighbour places none; fewest MACs wins); Testudo itself is a node. `infra.Classify` and the `device_class` kind. |
| No UI | Devices › Infrastructure (`internal/web/assets/infra.js`, 448 lines): the map and a device sheet with its port table; `GET /api/v1/infra`, `/infra-devices/{id}`, `/infra-changes`, `POST /infra-poll` (a job, ADR 0012). |

Tests: `poll_test.go` and `crawl_test.go` use **hand-written fake
devices** (a `Walker` answering from a list of variables);
`agent_linux_test.go` polls a real net-snmp agent in a network namespace
(SNMPv3 SHA-256/AES). **There is no recorded walk from a real switch.**

## 2. What is missing, against the brief and the drafts

Source per item: **E** exists, **P** partly, **N** new.

**Collection (1.1)**

| Item | State |
| --- | --- |
| Walks, v3, credentials as credentials | E |
| No implicit `public` | **N, and a finding**: `config.go:411` defaults `SNMPCommunity` to `"public"`, and the active scan (`internal/discovery/scan.go:181`) sends an SNMPv2c GET with it to every host it finds. A v2c profile needs no opt-in either. |
| Intervals by kind (state 60 s, configuration 15 min, inventory hourly) | N: today one poll of everything per discovery, every ≥ 5 min, as one job |
| Per-device concurrency 1, global limit, back-off | P: 8 devices at once, 2 s timeout, 1 retry; no back-off, no per-device state |
| 64-bit counters, errors, discards | P: ifTable and ifXTable are walked, but only name, alias, type, MTU, speed, MAC, states and last change are parsed |
| Duplex, CRC errors | N: EtherLike-MIB (dot3StatsDuplexStatus, dot3StatsFCSErrors), not in the brief's table but needed for the half-duplex check and the port's errors |
| Spanning tree | N: BRIDGE-MIB dot1dStp*, RSTP-MIB (ADR 0018 deferred it) |
| PoE | N: POWER-ETHERNET-MIB |
| LAG | N: IEEE8023-LAG-MIB (deferred in ADR 0018); ifStackTable as fallback |
| ENTITY-MIB modules, stack members, front-panel position | P: only the first chassis row |
| Vendor adapters | N: none; no fixtures to build them against |
| Switches' LLDP tables (1.2) | E |
| Controllers, read-only SSH (1.3) | N |

**Data model (2)**: device identity, ports, VLANs, MAC entries and
neighbours exist as observed data (E). Missing: freshness per section,
MAC first/last seen, STP/PoE/LAG fields, **adoption** as a model object,
**configuration snapshots** with a diff and 90 days, events in Logs (the
log store has the categories traffic, threat, alert, system, audit;
"Network devices" is new).

**Derived views (3)**: physical topology P (no STP-blocked links, no
LAGs, one layout); edge-port resolution P (fewest MACs, uplinks by LLDP;
no STP roles, LAGs, access points or path to the zone); **checks
against Testudo N** (none exists).

**Screens (4)**: none of the components exists; the device sheet is one
port table.

## 3. What each artboard needs, and where it comes from

| Artboard | Needs | Source |
| --- | --- | --- |
| Area-Infrastructure | attention (uplink down, port changes, `public` open), KPIs (devices by kind, reachable, firmware current, ports in use), device table worst first, by kind, "how Testudo sees them" (SNMPv3, v2c, LLDP only, ARP only), changed since yesterday, firmware | E devices, reachability; P changes; N firmware status, method per device, checks |
| Device-Ports | FrontPanel in physical order, Colour by status, VLAN, PoE, speed, traffic; port table with description, state, speed, VLAN, PoE, connected device, in/out | E ports, VLANs, neighbours, MACs; N PoE, per-port traffic (64-bit counters into a series), physical order |
| Device-Config | sections system, VLANs, spanning tree, PoE, management (with "v2c public also open"), each with its MIB and age; snapshots; diff with effect; checks | P system and VLANs; N STP, PoE, snapshots, diff, checks, the `public` probe |
| Physical-Topology | WAN and firewall nodes, switches, grouped edge devices, port labels, width = speed, down, STP-blocked; Layers and Ring; path to the zone | P links; N STP, LAG, grouping, the path's zone |
| Port-Access | mismatch with the host object, position, traffic % of speed with change markers, connected device and host, path, settings with previous values (voice VLAN, PortFast, BPDU guard, port security), errors and events | E MAC, host; N traffic, errors, history per setting; **voice VLAN, PortFast/BPDU guard and port security are not in standard MIBs** (the draft says "vendor-specific settings need read-only SSH") |
| Port-Trunk | both ends (switch port, Testudo interface), native and allowed VLANs vs Testudo's VLAN interfaces, traffic per VLAN, copyable command | E switch side, Testudo side; N comparison; **traffic per VLAN cannot come from the switch** (SNMP has no per-VLAN counters on a trunk): it comes from Testudo's VLAN sub-interfaces |
| Device-VLANs | VLAN × port matrix, Testudo interface per VLAN, findings | E membership; N matrix, findings |
| Device-Addresses | MAC, address, host, vendor, port, VLAN, first/last seen, flags (unknown, moved, several on an access port), Save as host | E MAC, ARP, hosts, vendor (OUI); N first/last seen, flags |
| Device-AP | radios (channel, width, power, utilisation, clients), wireless networks with VLAN and the Testudo zone it arrives in, uplink with PoE, clients over the day | E uplink (LLDP, MAC); **N everything radio and client: a controller API only** |
| NetDevice-Components | ten components and the device-kind icons | N in the guide first |

## 4. Where the drafts and the guide differ

| # | Draft | Guide or code | Proposal |
| --- | --- | --- | --- |
| D1 | Sidebar Inventory: Devices, **Network devices**, Topology | Today Devices › Infrastructure is a tab | Network devices becomes its own entry under Inventory; the Infrastructure tab and its addresses redirect there |
| D2 | VLAN colours on stripes, chips, matrix cells, "the same as its zone in charts" | The guide has eight categorical colours (`chart-1`…`chart-8`) and "colour never alone" | A VLAN's colour is `chart-((id mod 8)+1)`; its number is always printed beside it; a zone keeps its own colour |
| D3 | FrontPanel "as printed": odd on top, even below; stacks per member | SNMP gives no layout | Order from ENTITY-MIB (entPhysicalParentRelPos, stack member) where present, else from the port name (`Gi1/0/14` → member 1, port 14); uplinks (SFP/10G, ifType and speed) to the right; unknown order falls back to ifIndex, said in the panel |
| D4 | Firmware "behind", "end of support" | No data source; the console runs offline | A small model kind of firmware baselines the admin keeps (vendor, model pattern, minimum version, end of support); no lookup on the internet (ADR N8) |
| D5 | Device-Config "Connect read-only SSH" | Brief 1.3: later, behind an ADR | The honest note stays; the button waits for that ADR |
| D6 | Port-Access voice VLAN, PortFast, BPDU guard, port security | Not in standard MIBs | Shown only where a vendor adapter reads it (Cisco MIBs), else "not reported over SNMP" |
| D7 | Device-AP radios, clients, utilisation | No AP data without a controller | Those tabs say "needs a controller integration" with the action to add one |
| D8 | Port-Trunk "Traffic per VLAN" | Not from the switch | From Testudo's VLAN sub-interfaces, labelled "as the firewall counts it" |
| D9 | Topology: WAN nodes, "6 APs floor 1", "58 clients" | The map today draws devices and, on request, hosts | WAN from Testudo's gateways; edge devices grouped per switch and kind when more than four |
| D10 | Config "v2c public also open" | Brief: `public` never without opt-in | Learned only by an opt-in check per discovery (ADR N2); without it the row says "not checked" |
| D11 | Area-Infrastructure tabs incl. Credentials | Credentials today are `snmp_profile` objects | The tab lists SNMP profiles and controllers, never a secret |

Every overview-like page keeps the OverviewPage template (four KPIs, at
most two panel rows) from prompt 8; Area-Infrastructure fits it.

## 5. Recorded walks: what can and cannot be done here

The brief asks for walks from at least three vendors and one wireless
controller as fixtures. None exists, and this machine reaches no
switch. Options:

1. **Record from real devices** with a small command (`testudo infra
   record <address> --profile …`) that walks the tables and writes a
   replayable file, **anonymised on the way** (MACs, addresses, names,
   serials, contacts and locations replaced consistently, so links and
   tables still line up). The owner runs it against the switches in reach
   (the scan lab or another network).
2. **Public recordings**: LibreNMS's test data is GPL-3.0 and cannot go
   into this MPL-2.0 repository (Apache-2.0 since 2026-12-03); snmpsim's
   sample data (BSD) has no modern switch. Not an option beyond reading
   them for reference.
3. **Synthetic fixtures** written from the vendors' MIB documentation
   (as today's fake devices, but per vendor and complete), for what no
   one can record. They prove the parser, not the vendor.

Proposal: 1 for every vendor the owner can reach, 3 for the rest, each
fixture saying which it is.

## 6. Storage estimate (16 GB appliance, 40 devices, 2,000 ports)

| Data | Size |
| --- | --- |
| Newest record per device and section (SQLite) | ~40 × 200 kB = 8 MB |
| Configuration snapshots, gzip JSON, on change and daily, 90 days | ~40 × 95 × 15 kB = 57 MB |
| MAC history (MAC, VLAN, port, first and last seen), 30 days | ~20,000 rows ≈ 4 MB |
| Port traffic: in and out per port, 5-minute points for 7 days and hourly for 90 days, 16-byte slots | 4,000 series × 67 kB ≈ 270 MB |
| Events in the log store, 90 days | < 50 MB |

About 400 MB in all: under 3 % of the 16 GB disk of the smallest
appliance (approved with the dashboards, prompt 8), beside the metrics
store's ~116 MB. Port traffic is the large part; its series cap and
retention are settings.
