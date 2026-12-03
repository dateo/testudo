---
type: Data Model Kind
title: "Early drop (xdp_filter)"
description: "XDPFilter drops packets from the networks of its aliases in the driver, before the packet filter and connection tracking see them: the first line against floods from hostile networks; the kind's fields, validation, references and permissions."
tags: [model, configuration, xdp-filter]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/xdp_filter"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Early drop

XDPFilter drops packets from the networks of its aliases in the driver, before the packet filter and connection tracking see them: the first line against floods from hostile networks. It lets everything through again when Testudo stops.

| | |
| --- | --- |
| Kind | `xdp_filter` |
| API | [`/api/v1/xdp-filters`](../api/xdp-filters.md) |
| Console | `firewall/xdp` |
| Scopes | global, site, node |
| Permission | [`firewall.xdp_filter`](../permissions/firewall.xdp_filter.md) |
| AI | read, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `aliases` | []ObjRef | max=32 | none | general | read | Aliases of addresses and networks: lists and intel selections and URL tables. |
| `enabled` | bool | - | none | general | read | A disabled filter drops nothing. |
| `interfaces` | []Ref[Interface] | required,min=1,max=16 | none | general | read | Usually the uplinks. |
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
| `mode` | string | omitempty,oneof=native generic | none | general | read | Native: in the driver; generic: after it on any device; empty tries native first. |
| `syn_rate` | int, count | min=0,max=1000000 | none | general | read | TCP connection attempts one source (an IPv4 address or an IPv6 /64) may make a second; more are dropped until the next second; empty is no limit. |
| `tcp_ports` | []string | max=64,dive,portrange | none | general | read | Packets to these destination ports are dropped; only ports nothing behind the interfaces uses. |
| `udp_ports` | []string | max=64,dive,portrange | none | general | read | Packets to these destination ports are dropped. |
| `udp_source_ports` | []string | max=64,dive,portrange | none | general | read | UDPSourcePorts are the services reflection floods come from. |

# References

- `aliases` (drops: drops)
- `interfaces` (runs_on: runs on)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
