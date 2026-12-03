---
type: Technology
title: "fence-agents"
description: "Fencing for HA pairs: the agents that power off a failed member through its management controller before the standby takes over."
tech: deb:fence-agents
status: draft
tags: [ha, fencing, redfish]
sources:
  - id: fence
    resource: "https://github.com/dateo/testudo/blob/main/internal/fence/fence.go"
    title: "Fencing"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# fence-agents

fence-agents are the ClusterLabs scripts that switch a machine off or reset it through IPMI, Redfish, a PDU or a hypervisor.

## Why Testudo uses it

Two members that both believe they are active (split brain) break every connection. Fencing makes sure the other member is really off before taking over.

## How Testudo uses it

A fencing device of the model names an agent (`fence_ipmilan`, `fence_redfish`, `fence_apc_snmp` ...) and its target; Testudo runs the agent when the pair's failover needs it.[^fence] The credentials stay in the secret store.

## Debugging

- `fence_redfish --ip=<bmc> --username=<user> --password-script=... --action=status` checks the agent and the controller by hand.
- See [cluster and HA](../../architecture/cluster-and-ha.md) for when fencing runs.

## Upstream

- [fence-agents](https://github.com/ClusterLabs/fence-agents)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `fence-agents` | the distribution's | the package's (Debian copyright file) | `packaging/debian/control.in (Suggests)` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `fence`: [Fencing](https://github.com/dateo/testudo/blob/main/internal/fence/fence.go)

[^fence]: Fencing
