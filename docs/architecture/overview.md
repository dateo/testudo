---
type: Architecture
title: "Architecture overview"
description: "The main parts of Testudo and how data flows between them: one replicated configuration model rendered into the kernel and the daemons, and one engine that resolves what it observes against that model."
status: draft
tags: [architecture, overview]
sources:
  - id: readme
    resource: "https://github.com/dateo/testudo/blob/main/README.md"
    title: "Project overview"
  - id: confcore
    resource: "https://github.com/dateo/testudo/blob/main/internal/engine/confcore.go"
    title: "The engine's configuration core"
timestamp: "2026-11-27T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T12:00:00Z }
---

# Architecture overview

Testudo is one Go binary with two halves that share one model[^readme]: it
**decides** (the configuration pipeline[^confcore]) and it **sees** (collectors,
engine, storage).

```mermaid
flowchart LR
  subgraph People
    P[Admins, operators,<br/>approvers]
  end
  subgraph Testudo
    UI[Console, TUI, CLI, API] --> AZ[authz]
    AZ --> M[(Configuration model<br/>Raft-replicated)]
    M --> REN[Renderers] --> ST[Stages] --> H[Privileged helper]
    COL[Collectors] --> BUS[Event bus] --> ENG[Engine]
    ENG --> DB[(SQLite, log store,<br/>time series)]
    ENG --> UI
    M -.-> ENG
  end
  H --> K[Kernel: nftables, routes,<br/>links, WireGuard]
  H --> D[Daemons: Kea, Unbound, FRR,<br/>strongSwan, Suricata, FreeRADIUS, Traefik]
  K --> COL
  D --> COL
  N[Network: switches, devices,<br/>other sites] <--> K
```

An interactive version, with dark and light themes and export, is the
[runtime diagram](../diagrams/rendered/runtime.html) (its source:
[runtime.architecture.json](../diagrams/runtime.architecture.json)).

**In words:**

- **Who uses it.** People use the console, the terminal UI, the CLI or
  the API. Every request is decided by one permission function.
- **Deciding.** Changes go into the configuration model, which a cluster
  replicates with Raft. Renderers turn the model into the kernel's and
  the daemons' configuration, and stages apply it through the privileged
  helper.
- **Seeing.** Collectors read the kernel and the daemons (packets,
  conntrack, leases, dnstap, LLDP, SNMP) onto an event bus. The engine
  turns that into flows, devices, bindings, alerts and anomalies,
  resolved against the model. It stores them in SQLite, the log store
  and time series.
- **Showing.** The console and the TUI show what the engine knows.

# The concepts

| Area | Concept |
| --- | --- |
| Deciding | [The configuration pipeline](config-pipeline.md), [the managed daemons](daemons.md), [firewall](firewall.md) |
| Processes and privilege | [Processes and privilege separation](process-model.md), [the security model](security-model.md) |
| Many nodes | [Cluster and high availability](cluster-and-ha.md), [WireGuard](wireguard.md) |
| Seeing | [Observability](observability.md), [the event bus](event-bus.md), [discovery and the device inventory](discovery-and-inventory.md) |
| Access | [Identity and permissions](identity-and-permissions.md), [privileged access](privileged-access.md), [network access control](nac.md) |
| Console | [The live channel](live-channel.md) |
| Data | [Storage and retention](storage-and-retention.md) |

# Citations

- `readme`: [Project overview](https://github.com/dateo/testudo/blob/main/README.md)
- `confcore`: [The engine's configuration core](https://github.com/dateo/testudo/blob/main/internal/engine/confcore.go)

[^readme]: Project overview
[^confcore]: The engine's configuration core
