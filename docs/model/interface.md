---
type: Data Model Kind
title: "Interface (interface)"
description: "Interface binds a kernel network device on one node to a zone and says how it is configured: addresses, a DHCP client, the MTU, the link state; the kind's fields, validation, references and permissions."
tags: [model, configuration, interface]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/interface"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Interface

Interface binds a kernel network device on one node to a zone and says how it is configured: addresses, a DHCP client, the MTU, the link state. What is not set is left as the node has it; a disabled interface is not configured by Testudo at all.

| | |
| --- | --- |
| Kind | `interface` |
| API | [`/api/v1/interfaces`](../api/interfaces.md) |
| Console | `interfaces/assignments` |
| Scopes | global, site, node |
| Permission | [`interfaces.interface`](../permissions/interfaces.interface.md) |
| AI | read, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `addresses` | []string | max=64,dive,cidr | none | general | read | IPv4 or IPv6 in CIDR form. |
| `device` | string | required,ifname | none | general | read | Kernel device name such as eth0. |
| `dhcp` | bool | - | none | general | read | Gets an IPv4 address and routes from the network. |
| `down` | bool | - | none | general | read | Takes the link down. |
| `enabled` | bool | - | none | general | read | A disabled interface is not configured by Testudo at all. |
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
| `mtu` | int, bytes | omitempty,min=576,max=65535 | none | general | read | The largest packet the interface sends; empty leaves the device's own. |
| `vrf` | Ref[VRF] | - | none | general | read | The VRF the interface belongs to; empty is the main routing table. |
| `zone` | Ref[Zone] | - | none | general | read | The zone the interface is in, which the filter rules name; empty is no zone. |

# References

- `vrf` (in_vrf: routes in)
- `zone` (in_zone: is in)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
