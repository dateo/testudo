---
type: Architecture Decision
title: "ADR: Wi-Fi roaming and HA across two appliances"
description: "How two nodes send one Wi-Fi network clients roam across: a site-scoped roaming group over the nodes' own networks, one layer-2 segment with the HA pair's virtual gateway, 802.11r with keys from the secret store, 802.11k/v neighbour reports, both radios up on failover, and revocation that reaches every member."
status: stable
tags: [wifi, hostapd, roaming, ha, appliance]
timestamp: "2026-12-05T21:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T21:00:00Z }
---

# ADR: Wi-Fi roaming and HA across two appliances

Status: **accepted 2026-12-05** for milestone M5 (issue #81). It builds
on [ADR 0037](0037-wifi-access-point.md) (W1–W14) and the HA pairs of
the cluster. Built: R1, R2 (the group's checks), R3, R4 (the hostapd
settings), R6, R7 (revocation through each member's hostapd) and R8's
channel advice. Not built yet: R4's `SET_NEIGHBOR` (each member telling
its hostapd the others' BSSIDs), and R8's roam counting and the warning
for a member's radio that is down, which need the members' station
lists. The decisions marked *to verify* wait on a test with two FW6D
boxes.

## Why

A site with two appliances wants one Wi-Fi network across the building,
with clients that move from one box's radio to the other's without
dropping calls or sessions. With two boxes, this is mainly a roaming
problem, not a failover problem: both radios can send at the same time,
and a client picks the stronger one. Three things make roaming work:

1. **The same network on both radios**: same SSID, security and
   credentials.
2. **The same layer-2 segment and gateway**, so a client keeps its
   address when it moves.
3. **Fast re-authentication**, so the move takes milliseconds, not a
   full 802.1X exchange.

Today a `wifi_network` is a node object that names its node's radio
(W1), and its further networks sit on node-local bridges (W10). Two
nodes can each send an SSID with the same name, but nothing ties them
together. A client then makes a full new association on each move, and
an Enterprise client runs the whole EAP exchange again.

## Decisions

**R1. A roaming group ties the nodes' networks together.** A new kind,
`wifi_roaming_group`, at site scope: a name, its member networks (one
`wifi_network` per node, up to 8), and switches for fast roaming (R3) and
neighbour reports (R4). The networks stay node objects as W1 has them,
so each keeps its node's radio, bridge and VLANs. The group's validation
refuses members that differ in SSID, security, passphrase credential,
Enterprise settings, zone or client isolation. It also refuses two
members on one node and members from different sites.

*Rejected:* a site-scoped `wifi_network` with per-node overrides of its
radio. A network refers to node-local objects (radio, bridge, VLANs).
Overriding references per node would make every one of them a scope
problem, and the console's forms could not show it plainly.

**R2. One segment, the pair's virtual gateway, one DHCP.** A client keeps
its address on a move only if both access points bridge into the same
segment. For a roaming group:

- the members' bridges carry the same VLAN over a wired link between
  the nodes (the HA pair's sync interface or a trunk port);
- the gateway is a VRRP virtual address of the HA pair on that bridge,
  not either node's own address;
- the DHCP scope runs as Kea's hot-standby pair, as the HA pair's other
  scopes do.

The group's validation refuses a group whose members are in different
zones. In an HA pair, it also refuses one whose bridge has no VRRP
instance. Two nodes that are not a pair can still form a group: one
routes, and the other is an access point that only bridges into the
first one's segment.

**R3. 802.11r (fast transition) with keys from the secret store.** With
fast roaming on, the stage writes these into each member's hostapd.conf:

- a mobility domain derived from the group's UUID (stable, 4 hex digits);
- FT over the air (`ft_over_ds=0`), which fewer drivers get wrong;
- `pmk_r1_push=1`.

Key handling depends on the network's security:

- **WPA2/WPA3-Personal** uses `ft_psk_generate_local=1`. Each access
  point derives the keys from the passphrase, so no keys travel between
  the nodes.
- **WPA-Enterprise** needs the R0/R1 key holders of every member
  (`r0kh`, `r1kh`), with one 256-bit key per group. That key lives in
  the replicated secret store, never in the model, logs or SQLite (the
  Secrets rule), like the passphrase (W4). hostapd.conf stays 0600, and
  `Redact` covers the `r0kh` and `r1kh` lines.

The AKMs are mixed (`WPA-PSK FT-PSK`, `SAE FT-SAE`, `WPA-EAP FT-EAP`),
so a client without FT still joins. Fast roaming is on by default for a
new group and can be turned off, because some old clients mishandle FT.
*To verify:* FT with ath9k (mac80211 does it in software) and with the
iPhone.

**R4. 802.11k/v neighbour reports, no steering.** With neighbour reports
on, the stage sets `rrm_neighbor_report=1`, `rrm_beacon_report=1` and
`bss_transition=1`. Each member reports its radio's BSSID in its node
status. The stage gives every member the others' BSSIDs, channels and
SSID through hostapd's control socket (`SET_NEIGHBOR`, through the
privileged side's runner), and again when a member's BSSID or channel
changes. Testudo does not steer clients (no forced BSS transition
requests) in M5.

**R5. Radio settings stay per node.** Channel, width and power are the
radios' own (W1). In 2.4 GHz, the members should use non-overlapping
channels (1, 6, 11). Health says so when they don't (R8). The members do
not need the same band plan, but a client roams only between bands it
supports.

**R6. On failover both radios stay up (active/active).** A radio's
state does not follow VRRP. When one node fails, its clients roam to the
other node's radio (R3 makes that quick), and the virtual gateway moves
with VRRP (R2).

*Rejected:* turning the standby's radio off. It halves the coverage the
whole time and gains nothing: the radio holds no state the master needs.

**R7. Revocation reaches every member.** Network access sessions are per
node (ADR 0026). With FT, a client that roams to the other node
authenticates there from the R0 key, without RADIUS, so that node has no
session for it. So:

- the session record keeps the station's MAC;
- revoking a device certificate or ending a session disconnects the
  station by MAC on every member, through each node's hostapd
  (`DEAUTHENTICATE`, plus `PMKSA_FLUSH` for that station) — as
  `dropDeviceSessions` does today on the node that holds the session;
- the R0 key lifetime is short (`r0_key_lifetime`, 1 hour), so a key
  that slips through still ends soon.

*To verify:* that hostapd drops the station's FT keys on deauthentication.

**R8. Health sees roaming.** The Wi-Fi health (W9) gains:

- a **roam**: a station seen on member A, then on member B, within 10 s.
  Counted per group; the station view shows its last moves.
- **WARN** when a member's radio is down while the group's other members
  are up.
- **INFO** when members use overlapping 2.4 GHz channels.

## Consequences

* A roaming group needs a wired link between the nodes that carries the
  Wi-Fi VLAN. The HA pair wizard and the docs say so.
* A change to a group restarts the hostapd of every member: clients
  reconnect once. Commit-confirm rolls the group back on all members.
* The appliance image needs nothing new: hostapd already supports FT and
  RRM.

## Not now

FT over the distribution system, band steering and load balancing
between radios, roaming across sites, more than one group per network,
and 5 GHz (it waits on another card, ADR 0037).

## Test plan

1. Two FW6D boxes in an HA pair, each with the AR9462 card, and a group
   over one WPA2-Personal network and one Enterprise network.
2. An iPhone walks between them while a call runs. hostapd's log shows FT
   (`FT authentication`), and the time from the last frame on A to the
   first on B stays under 100 ms.
3. Power one box off: its clients move to the other box, and the gateway
   still answers.
4. Revoke the phone's device certificate after a roam. The phone drops on
   both boxes and cannot rejoin.
