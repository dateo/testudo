---
type: Reference
title: "Phase 18: fast path, early drop and scale"
description: "A firewall that does everything right still has to keep up."
status: deprecated
tags: [moved]
timestamp: "2026-11-24T15:32:51Z"
generated: { by: docs-agent/1, at: 2026-11-24T15:32:51Z }
---

# Phase 18: fast path, early drop and scale

A firewall that does everything right still has to keep up. Phase 18 adds
the kernel's fast path for established connections, a drop in the driver
for hostile networks, and tests that load an enterprise's worth of rules
and lists.

## Flow offload

`flow_offload` on the firewall policy puts established TCP and UDP
connections on an nftables flowtable: from the next packet on they are
forwarded by the kernel's fast path and skip the rules (and connection
tracking's slow path). `hardware_offload` asks the network cards to do it
(`flags offload`); only with cards that support it, otherwise the ruleset
does not load and the change is rolled back.

* The flowtable lists the node's forwarding devices: the interfaces and
  tunnels of the zones that exist when the ruleset is built.
* A device that comes or goes later (a PPPoE session that comes up, a
  tunnel) joins or leaves the flowtable at once: the packet filter watches
  the kernel's devices and loads the ruleset again within a second (not
  while a change waits for its confirmation).
* Only connections the rules accepted get there: the line
  `meta l4proto { tcp, udp } ct state established flow add @fastpath`
  comes before the established accept, and a connection is established
  only after its first packets passed the rules.
* The IPS's zones stay out of the flowtable: their traffic has to reach the
  queue.
* Counters of rules stop counting a connection once it is offloaded, and
  rate limits apply to new connections, not to offloaded ones.

## Early drop (XDP)

`xdp_filter` (per node) drops packets whose source is in its aliases in the
interfaces' driver, before a socket buffer is built, before connection
tracking and the rules: the first line against a flood from networks
already known to be hostile. Any alias works: lists, URL tables and intel
selections (`category:attacker`, `source:spamhaus-drop-v4`), and the
filter follows their content as the packet filter does.

* The program is assembled in Go with cilium/ebpf (MIT); no compiler and
  no cgo. It reads one VLAN tag, IPv4 and IPv6, and looks the source up in
  two longest-prefix-match maps (up to 1M IPv4 and 256k IPv6 networks); it
  counts what it drops.
* The privileged helper holds it through a BPF link: when Testudo stops,
  the program goes and traffic passes again. A firewall that is gone
  should not keep dropping on its own.
* Mode `native` runs in the driver, `generic` after it on any device;
  without a mode native is tried first.
* The networks are resolved when the filter is applied, not when the
  change is rendered: a list of a million networks is not part of the
  configuration's history. A hash of the aliases' own entries is, so a
  change of a static list is a change of the filter.
* The service unit grants `CAP_BPF` for it, and `CAP_PERFMON`: the
  program steps over IPv6 extension headers of variable length, pointer
  arithmetic the kernel's verifier allows only to a loader that holds it
  (without, the kernel refuses the program: "pointer arithmetic with it
  prohibited for !root"). A test loads it with exactly the unit's
  capabilities.

## Lists into their sets alone

The content of run-time sets (URL tables, intelligence, users) now follows
the table in the same transaction (`add element`) instead of being part of
its definition, and is not part of the table's generation. When only that
content changed, the packet filter empties and fills just those sets in one
transaction instead of replacing the table: with 500,000 networks a new
version of the list loads in 3 s instead of 13 s, atomically, as before.

## Scale

The scale tests run in the real-kernel suite at a modest size and at an
enterprise's with `TESTUDO_SCALE=1` (`scripts/scale-tests.sh`, which also
prints the timings). On a developer workstation, in the test container:

| What | Size | Time |
| --- | --- | --- |
| Render the ruleset | 3,000 rules, 500,000 set elements (12 MB) | 0.18 s |
| Check and load it | same | 3.0 s each |
| Load a new version of the list | 500,000 elements, a tenth changed | 3.0 s (13.4 s replacing the table) |
| Build the intelligence index | 2,000,000 ranges | 0.3 s, 34 MiB (17 bytes a range) |
| Look an address up | same | 0.33 µs |
| Select a country's networks | 200,000 of them | 23 ms |
| Fill the early-drop lists | 1,000,000 networks | 1.7 s |
| Replace a tenth of them | 100,000 networks | 0.8 s |

## Tests

* Unit: the flowtable's devices (present ones only, the IPS's zones left
  out), hardware offload; the run-time sets outside the generation; the
  early-drop stage (aliases with run-time content, a static change, the
  release).
* Real kernel: an established connection is offloaded (conntrack marks it
  `OFFLOAD`) and keeps working; the early-drop program passes the verifier
  and drops a listed IPv4 and IPv6 source while others connect, a network
  taken off the list passes again and nothing is left when the filter is
  released; through the daemon, a filter of the model drops a listed
  network on an uplink and reports the drops. The scale tests above.

## Open

* Early drop by port and by a source's rate of connection attempts is in
  [phase 20](phase-20-ips-and-early-drop.md).
