---
type: Technology
title: "kmod (modprobe)"
description: "The kernel's module loader: Testudo loads br_netfilter with it when a bridge's ports are filtered, and nothing else."
tech: run:modprobe
status: draft
tags: [interfaces, bridge, firewall]
sources:
  - id: links
    resource: "https://github.com/dateo/testudo/blob/main/internal/netops/links_linux.go"
    title: "Bridges and their filter"
  - id: adr
    resource: "https://github.com/dateo/testudo/blob/main/docs/decisions/0041-access-from-zones-and-many-targets.md"
    title: "ADR: access from zones, many targets, filtered bridges"
timestamp: "2026-12-05T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T00:00:00Z }
---

# kmod (modprobe)

kmod is Linux's tool for loading kernel modules. `modprobe` finds a module by name, together with its path, compression and dependencies.

## Why Testudo uses it

Filtering the traffic between a bridge's ports needs the `br_netfilter` module.[^adr] A host that has no container runtime does not load it, so Testudo loads it when a bridge is marked **Filter between ports**.

## How Testudo uses it

When a bridge is marked, the helper runs the one command `modprobe br_netfilter`, with fixed arguments, and only if the module is not loaded yet.[^links] The module switches filtering on for every bridge of the host, so the helper switches those global settings (`net.bridge.bridge-nf-call-*`) off again. It then turns filtering on for the marked bridges only, through rtnetlink (`IFLA_BR_NF_CALL_IPTABLES`, `_IP6TABLES`).

If something else loaded the module first, for example a container runtime, its global settings stay as they are.

## Debugging

- `lsmod | grep br_netfilter` shows whether the module is loaded.
- `sysctl net.bridge` shows the global settings.
- `ip -d link show <bridge>` shows a bridge's `nf_call_iptables` and `nf_call_ip6tables`.

## Upstream

- [kmod](https://git.kernel.org/pub/scm/utils/kernel/kmod/kmod.git)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `modprobe` | the host's | the distribution package's | `internal/netops/links_linux.go` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `links`: [Bridges and their filter](https://github.com/dateo/testudo/blob/main/internal/netops/links_linux.go)
- `adr`: [ADR: access from zones, many targets, filtered bridges](https://github.com/dateo/testudo/blob/main/docs/decisions/0041-access-from-zones-and-many-targets.md)

[^links]: Bridges and their filter
[^adr]: ADR: access from zones, many targets, filtered bridges
