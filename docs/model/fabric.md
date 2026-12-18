---
type: Data Model Kind
title: "Fabric (fabric)"
description: "Fabric is the network between the sites: a WireGuard tunnel for every pair of nodes at different sites (or between every spoke and every hub) and every color they share, with BGP over the tunnels; the kind's fields, validation, references and permissions."
tags: [model, configuration, fabric]
status: stable
timestamp: "2026-12-18T11:11:30Z"
resource: "testudo:model/fabric"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-18T11:11:30Z }
---

# Fabric

Fabric is the network between the sites: a WireGuard tunnel for every pair of nodes at different sites (or between every spoke and every hub) and every color they share, with BGP over the tunnels. There is one.

| | |
| --- | --- |
| Kind | `fabric` |
| API | [`/api/v1/fabrics`](../api/fabrics.md) |
| Console | `cluster/fabric` |
| Scopes | global |
| Permission | [`cluster.fabric`](../permissions/cluster.fabric.md) |
| AI | read, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `asn` | uint32 | required,min=1 | none | general | read | For sites without their own. |
| `bfd` | bool | - | none | general | read | Notice a dead tunnel in about a second instead of a minute and a half. |
| `colors` | []string | required,min=1,max=4,dive,objname | none | general | read | Kinds of uplink such as internet or mpls; at most 4. |
| `enabled` | bool | - | none | general | read | A disabled fabric builds no tunnels between the sites. |
| `hold_seconds` | int, s | omitempty,min=1,max=3600 | none | general | read | How long a path has to be better before traffic moves; default 15. |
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
| `no_transit` | bool | - | none | general | read | Never route between two sites through a third one; their traffic then needs a direct tunnel. Without it, a full mesh routes two sites that have no working tunnel of their own through a site that reaches both, which decrypts and encrypts the traffic again. |
| `pool` | string | required,cidr | none | general | read | An IPv4 /16 for tunnel and loopback addresses and nothing else. |
| `port_base` | int | required,min=1024,max=65023 | none | general | read | Tunnels listen on this port and the 511 after it. |
| `switch_margin_ms` | int, ms | omitempty,min=1,max=10000 | none | general | read | Path selection: a color is preferred over another when it is better by SwitchMargin milliseconds (and by a fifth) for HoldSeconds. |
| `topology` | string | required,oneof=full_mesh hub_spoke | none | general | read | How the sites are joined: every site with every other (full_mesh) or through hubs (hub_spoke). |
| `zone` | Ref[Zone] | required | none | general | read | The zone the fabric's tunnels are in, which the filter rules name. |

# References

- `zone` (in_zone: is in)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
