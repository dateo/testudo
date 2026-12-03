---
type: Technology
title: "iptables"
description: "The legacy packet filter: Testudo only reads it, to show rules other software still loads through it."
tech: run:iptables
status: draft
tags: [firewall, legacy]
sources:
  - id: ipt
    resource: "https://github.com/dateo/testudo/blob/main/internal/netops/firewall_iptables.go"
    title: "The read-only iptables view"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# iptables

iptables is the packet filter command that came before nftables. On current systems it is usually `iptables-nft`, a front end that writes nftables rules in iptables' format.

## Why Testudo uses it

Docker, libvirt, fail2ban and older tools still load their rules through iptables. Those rules decide packets next to Testudo's table, so an operator has to see them.

## How Testudo uses it

When the binary is present, Testudo lists each table with `iptables -t <table> -L -v -n -x` and shows the result read-only. It never writes through iptables.[^ipt]

## Debugging

- `iptables-save` shows everything loaded through iptables; `nft list ruleset` shows the same rules as nftables sees them.
- A packet that Testudo's table accepts can still be dropped by another table's hook: read both.

## Upstream

- [netfilter project](https://netfilter.org/projects/iptables/)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `iptables` | the host's | the distribution package's | `internal/netops/firewall_iptables.go` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `ipt`: [The read-only iptables view](https://github.com/dateo/testudo/blob/main/internal/netops/firewall_iptables.go)

[^ipt]: The read-only iptables view
