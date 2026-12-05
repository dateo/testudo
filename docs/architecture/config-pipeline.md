---
type: Architecture
title: "The configuration pipeline"
description: "What happens between saving an object and the kernel running it: validate, render, dry run, commit, apply by stages, health check, and confirm or roll back."
status: draft
tags: [configuration, apply, commit-confirm]
sources:
  - id: confapply
    resource: "https://github.com/dateo/testudo/blob/main/internal/confapply/engine.go"
    title: "Package confapply"
  - id: confcore
    resource: "https://github.com/dateo/testudo/blob/main/internal/engine/confcore.go"
    title: "The engine's stages"
  - id: adr17
    resource: "../decisions/0017-commit-confirm-by-impact.md"
    title: "ADR 0017: confirmation by what a commit changes"
timestamp: "2026-12-05T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T12:00:00Z }
---

# The configuration pipeline

Everything Testudo runs is rendered from one **configuration model**. No
daemon configuration, nftables table or route is changed behind it.[^confapply]
A change goes through these steps:

```mermaid
flowchart LR
  V[Validate<br/>schema and model checks] --> R[Render<br/>each stage, pure]
  R --> D[Dry run<br/>nft -c, FRR, Kea, Unbound, chrony]
  D --> C[Commit<br/>to the store's log]
  C --> A[Apply<br/>stage by stage]
  A --> H[Health check]
  H --> W{Changes what runs?}
  W -- no --> K[Kept]
  W -- yes --> P[Pending<br/>60 s to confirm]
  P -- confirmed --> K
  P -- timeout or failure --> B[Roll back<br/>the previous state]
```

**In words:**

1. **Validate.** The change is checked against the schema (struct tags)
   and the model's checks (references, overlaps, conflicts).
2. **Render.** Each stage renders it into its artifacts, without side
   effects. Rendering is pure: the same state gives the same bytes, which
   golden-file tests pin down.
3. **Dry run.** Every stage's artifacts pass their dry run.
4. **Commit.** Only then is the change committed.
5. **Apply.** The stages apply in a fixed order, each atomically, and
   report whether they are healthy.
6. **Confirm or roll back.** A change that alters what runs waits 60
   seconds for confirmation, and the pending state is on disk before the
   first stage applies. Without confirmation, after a failure, or after a
   crash inside the window, the previous state is applied again. A change
   that alters nothing running (a host no rule uses, a merge of two
   devices) applies directly.[^adr17]

# Stages

The stages run in this order, each over the same state:[^confcore]

| Stage | Renders | Applies through |
| --- | --- | --- |
| interfaces (`ifstage`) | addresses, VLANs, bonds, bridges, PPPoE, DHCPv6 clients | netlink, the helper |
| wifi (`wifistage`) | Wi-Fi access points: hostapd per radio ([ADR 0037](../decisions/0037-wifi-access-point.md)) | the helper, `testudo-hostapd@` |
| wireguard (`wgstage`) | tunnels and peers | wgctrl (generic netlink) |
| xdp (`xdpstage`) | early-drop sets | eBPF maps |
| ips (`ipsstage`) | Suricata's rules and policies | Suricata reload |
| packet-filter (`fwstage`) | one nftables table `inet testudo` | `nft -c`, then `nft -f` |
| ipsec (`ipsecstage`) | strongSwan connections | swanctl over VICI |
| routing (`frrstage`) | FRR: static, BGP, OSPF, policy routes | FRR reload |
| ha (`hastage`) | keepalived and conntrackd | their reload |
| services (`svcstage`) | Kea DHCPv4/v6, Unbound, chrony, radvd | each daemon's check, then reload |
| nac (`radstage`) | FreeRADIUS | its check, then reload |
| load-balancer (`lbstage`) | Traefik's dynamic configuration | file provider |

Stages that render secrets get them from the secret store at render time.
The model holds only the name of a credential. See
[security model](security-model.md).

# In a cluster

A change is committed once, by the leader. Every member applies it
itself, first the **canary** (the leader, or the member the rollout
policy names), then the others once it is healthy. A canary that fails
takes the change back for everyone. See [cluster and HA](cluster-and-ha.md).

# Citations

- `confapply`: [Package confapply](https://github.com/dateo/testudo/blob/main/internal/confapply/engine.go)
- `confcore`: [The engine's stages](https://github.com/dateo/testudo/blob/main/internal/engine/confcore.go)
- `adr17`: [ADR 0017: confirmation by what a commit changes](../decisions/0017-commit-confirm-by-impact.md)

[^confapply]: Package confapply
[^confcore]: The engine's stages
[^adr17]: ADR 0017: confirmation by what a commit changes
