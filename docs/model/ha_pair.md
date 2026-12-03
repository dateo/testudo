---
type: Data Model Kind
title: "HA pair (ha_pair)"
description: "HAPair makes two nodes of a site one router: VRRP moves the virtual addresses to whichever node is up, and conntrackd keeps the standby's connection table in step over a dedicated link, so connections survive the move; the kind's fields, validation, references and permissions."
tags: [model, configuration, ha-pair]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/ha_pair"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# HA pair

HAPair makes two nodes of a site one router: VRRP moves the virtual addresses to whichever node is up, and conntrackd keeps the standby's connection table in step over a dedicated link, so connections survive the move.

| | |
| --- | --- |
| Kind | `ha_pair` |
| API | [`/api/v1/ha-pairs`](../api/ha-pairs.md) |
| Console | `cluster/ha` |
| Scopes | site |
| Permission | [`cluster.ha_pair`](../permissions/cluster.ha_pair.md) |
| AI | read, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `advert_ms` | int, ms | omitempty,min=100,max=40000 | none | general | read | Default 1000; the standby takes over after about three intervals. |
| `enabled` | bool | - | none | general | read | A disabled pair moves no addresses between its nodes. |
| `fence_on_cluster` | bool | - | none | fencing | read | A node that has lost contact with the cluster's majority gives the virtual addresses up. |
| `instances` | []VRRPInstance | required,min=1,max=16,dive | none | general | read | The virtual addresses the pair keeps on whichever node is active. |
| `instances.interface` | Ref[Interface] | required | none | general | read | The interface the virtual address lives on. |
| `instances.virtual_ips` | []string | required,min=1,max=16,dive,cidr | none | general | read | One address family per instance. |
| `instances.vrid` | int, count | required,min=1,max=255 | none | general | read | Unique on the network segment. |
| `meta.created_at` | time.Time | - | none | meta | read | When the object was created; set by the server. |
| `meta.created_by` | string | - | none | meta | read | The person or process that created the object; set by the server. |
| `meta.description` | string | max=512 | none | general | read | Free text for people: what the object is for. Empty says nothing. |
| `meta.id` | string | required,uuid4 | none | meta | read | The object's identifier (a UUID), stable for its whole life; references and kernel rules name it. |
| `meta.labels` | map[string]string | max=32,dive,keys,objname,endkeys,max=128 | none | meta | read | Key and value pairs for grouping and filtering objects; Testudo itself reads none of them. |
| `meta.made_with` | *OwnerRef | omitempty | none | meta | read | MadeWith is the object this one was made with: the main object of a wizard's result (its NAT rule owns the filter rule that lets the traffic in), or what generated it. Empty for what people made. |
| `meta.made_with.id` | string | required,uuid4 | none | general | read | The identifier of the object named. |
| `meta.made_with.kind` | Kind | required,max=64 | none | general | read | The kind of the object named, such as nat_rule. |
| `meta.name` | string | required,objname | none | general | read | Unique per type; letters digits dot dash underscore. |
| `meta.overrides` | []Override | dive | none | scope | read | Values that replace the object's own fields at one site or node; empty means the same everywhere. |
| `meta.overrides.scope` | Scope | required,scope,ne=global | none | general | read | The site or node where the values apply. |
| `meta.overrides.values` | map[string]interface {} | required,min=1 | none | general | read | The fields replaced there and their values, by JSON name. |
| `meta.scope` | Scope | required,scope | none | scope | read | Global or one site or one node. |
| `meta.updated_at` | time.Time | - | none | meta | read | When the object last changed; set by the server. |
| `meta.updated_by` | string | - | none | meta | read | The person or process that last changed the object; set by the server. |
| `meta.version` | int64 | min=0 | none | meta | read | Counts the object's changes; a write must name the version it read (If-Match). |
| `nodes` | []Ref[ClusterNode] | required,min=2,max=2 | none | general | read | The first one is preferred unless the nodes set their own VRRP priority. |
| `preempt` | bool | - | none | general | read | The preferred node takes the addresses back when it returns; off leaves them where they are. |
| `stonith` | bool | - | none | fencing | read | A node that takes the virtual addresses over from a partner it cannot reach powers that partner off through its fence device. |
| `sync_interface` | Ref[Interface] | required | none | general | read | A link between the two nodes that carries nothing else. |
| `witnesses` | []string | max=8,dive,ip | none | fencing | read | Fencing: a node that is cut off gives the virtual addresses up, so two halves of a split network never both answer for them. |

# References

- `instances.interface` (runs_on: runs on)
- `nodes` (includes: includes)
- `sync_interface` (syncs_over: syncs over)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
