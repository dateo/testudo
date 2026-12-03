---
type: Technology
title: "nftables"
description: "The Linux kernel packet filter that enforces Testudo's firewall rules: the whole policy in one table, loaded in one transaction and loaded again on drift."
tech: deb:nftables, go:github.com/google/nftables
status: draft
tags: [firewall, netfilter]
sources:
  - id: fwrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go"
    title: "The firewall renderer"
  - id: fwstage
    resource: "https://github.com/dateo/testudo/blob/main/internal/fwstage/stage.go"
    title: "The firewall stage"
  - id: nftconn
    resource: "https://github.com/dateo/testudo/blob/main/internal/netops/nftconn.go"
    title: "Reading rules and counters over netlink"
timestamp: "2026-11-27T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T12:00:00Z }
---

# nftables

nftables is the packet classification framework of the Linux kernel and its `nft` command. It replaces iptables, ip6tables, arptables and ebtables with one rule language and one set of tables.

## Why Testudo uses it

Testudo is a firewall first, and nftables is the firewall of every current Debian and Ubuntu. One `inet` table covers IPv4 and IPv6 together. Sets and maps make aliases, GeoIP and threat lists cheap. A whole ruleset loads atomically, so the kernel never runs half a policy.

## How Testudo uses it

The firewall renderer turns the model (rules, zones, NAT, access grants, the policy object) into one table, `inet testudo`.[^fwrender] The network kinds a rule's location leaves out (hosting, cloud, access, business, education) are one shared set per kind and family, `nk4_<kind>` and `nk6_<kind>`, declared once and filled by the engine from the external data. The firewall stage checks the table with `nft -c`, loads it with `nft -f` through the privileged helper and loads it again when the kernel drifts from it, checked every 30 seconds.[^fwstage] Rule counters and the running ruleset are read back over netlink with the google/nftables library, keyed by the object ID each rule carries as its comment.[^nftconn] Nothing else writes to nftables: see [the firewall](../../architecture/firewall.md).

## Debugging

- `nft list table inet testudo` shows what the kernel runs; every rule's comment is the ID of the model object it came from.
- Drift shows up in Alerts and in System › Health. A rule added by hand to `inet testudo` is removed by the next drift check.
- `nft monitor trace` with a `meta nftrace set 1` rule in a scratch table shows which rule decides a packet.
- The console's firewall diagnosis decodes any ruleset, including other tables than Testudo's.

## Upstream

- [nftables wiki](https://wiki.nftables.org/)
- [netfilter project](https://netfilter.org/projects/nftables/)
- [google/nftables](https://github.com/google/nftables)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `nftables` | the distribution's | the package's (Debian copyright file) | `packaging/debian/control.in (Depends)` |
| `github.com/google/nftables` | v0.3.0 | Apache-2.0 | `go.mod` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `fwrender`: [The firewall renderer](https://github.com/dateo/testudo/blob/main/internal/fwrender/render.go)
- `fwstage`: [The firewall stage](https://github.com/dateo/testudo/blob/main/internal/fwstage/stage.go)
- `nftconn`: [Reading rules and counters over netlink](https://github.com/dateo/testudo/blob/main/internal/netops/nftconn.go)

[^fwrender]: The firewall renderer
[^fwstage]: The firewall stage
[^nftconn]: Reading rules and counters over netlink
