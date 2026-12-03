---
type: Technology
title: "eBPF (cilium/ebpf)"
description: "XDP early drop: a program in the network driver drops packets from listed hostile networks before the kernel spends anything on them."
tech: go:github.com/cilium/ebpf
status: draft
tags: [ebpf, xdp]
sources:
  - id: xdp
    resource: "https://github.com/dateo/testudo/blob/main/internal/xdp/xdp.go"
    title: "XDP early drop"
timestamp: "2026-11-27T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T12:00:00Z }
---

# eBPF (cilium/ebpf)

eBPF runs verified programs inside the kernel; XDP attaches one to a network driver's receive path. cilium/ebpf loads programs and maps from Go.

## Why Testudo uses it

A flood from known-bad networks is cheapest to drop before a socket buffer exists. Testudo assembles the program itself, so there is no compiler and no cgo.

## How Testudo uses it

The program is assembled in Go; its lists are longest-prefix-match maps filled from the packet filter's aliases; it is attached through a BPF link, so it goes away with the process.[^xdp] Each listed network carries its list's number, and a per-CPU array (`testudo_dlists`, up to 256 lists) counts the drops per list; the engine adds their growth to the matches of the list's data object every minute. A network on several lists counts for the first.

## Debugging

- `bpftool prog show` and `bpftool net` show attached programs; `bpftool map dump` the lists.
- `ip link show <iface>` shows `xdp` with the program ID while it is attached.

## Upstream

- [cilium/ebpf](https://github.com/cilium/ebpf)
- [ebpf.io](https://ebpf.io/)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `github.com/cilium/ebpf` | v0.22.0 | MIT | `go.mod` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `xdp`: [XDP early drop](https://github.com/dateo/testudo/blob/main/internal/xdp/xdp.go)

[^xdp]: XDP early drop
