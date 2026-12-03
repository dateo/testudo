---
type: Architecture
title: "Processes and privilege separation"
description: "Testudo is one binary whose engine runs unprivileged and asks a small privileged helper for the few operations that need root or capabilities."
status: draft
tags: [security, privsep, processes]
sources:
  - id: privsep
    resource: "https://github.com/dateo/testudo/blob/main/internal/privsep/protocol.go"
    title: "Package privsep: the helper's protocol"
  - id: unit
    resource: "https://github.com/dateo/testudo/blob/main/packaging/systemd/testudo.service"
    title: "The systemd unit"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Processes and privilege separation

`testudo web` (the console) and `testudo live` (the terminal UI) start
the same **engine**. The engine does not keep the privileges it starts
with. A **privileged helper** process holds CAP_NET_RAW and CAP_NET_ADMIN,
and the engine asks it, over a local SOCK_SEQPACKET socket, for the
narrow set of operations that need them.[^privsep]

```mermaid
flowchart LR
  subgraph Unprivileged
    W[Web console] --> E[Engine]
    T[Terminal UI] --> E
    E --> S[(SQLite, logs,<br/>model store)]
  end
  E -- SEQPACKET request --> Hp[Privileged helper]
  Hp -- result, or a socket fd --> E
  Hp --> K[Kernel: netlink, nftables,<br/>raw sockets]
  Hp --> X[Managed daemons:<br/>check and reload]
```

**In words:**

- The console and the terminal UI talk to the engine.
- The engine keeps its data in SQLite, the log store and the model
  store.
- For anything privileged it sends one request to the helper and gets
  one answer back, or a socket's file descriptor.
- The helper alone changes the kernel (netlink, nftables, raw sockets)
  and checks and reloads the managed daemons.

# What the helper does

| Operation | What it is |
| --- | --- |
| `Mutate` | one change through netops: an address, a route, a link, an nftables load, a daemon reload |
| `OpenSocket` | a raw or packet socket, handed back as a file descriptor (SCM_RIGHTS), for capture, ARP and LLDP |
| `CaptureStart`, `CaptureStop`, `CaptureStatus` | a packet capture (tcpdump) as its own process group |
| `Query` | a read that needs privileges (conntrack, nft listings) |

The helper authenticates its peer with SO_PEERCRED. Writes are refused
unless the daemon started with `--allow-netops-write`, and every
mutation is written to the audit log. The packaged unit starts
`testudo web --allow-netops-write` with a bounded capability set.[^unit]

# Other processes

The managed daemons (Kea, Unbound, chrony, FRR, keepalived, conntrackd,
strongSwan, Suricata, FreeRADIUS, Traefik) run as their own units or
children, each with its own user and AppArmor profile where the package
has one. See [the daemons](daemons.md).

# Citations

- `privsep`: [Package privsep: the helper's protocol](https://github.com/dateo/testudo/blob/main/internal/privsep/protocol.go)
- `unit`: [The systemd unit](https://github.com/dateo/testudo/blob/main/packaging/systemd/testudo.service)

[^privsep]: Package privsep: the helper's protocol
[^unit]: The systemd unit
