---
type: Data Model Kind
title: "Network device (network_device)"
description: "NetworkDevice adopts a device a discovery found: it gets a name, a site, a role and a profile, and is read even outside the discoveries' networks, by the node of its site; the kind's fields, validation, references and permissions."
tags: [model, configuration, network-device]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/network_device"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Network device

NetworkDevice adopts a device a discovery found: it gets a name, a site, a role and a profile, and is read even outside the discoveries' networks, by the node of its site. What the device reports stays discovery data and attaches to it by the match.

| | |
| --- | --- |
| Kind | `network_device` |
| API | [`/api/v1/network-devices`](../api/network-devices.md) |
| Console | `discovery/network-devices` |
| Scopes | global |
| Permission | [`discovery.network_device`](../permissions/discovery.network_device.md) |
| AI | read+propose, risk low |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `adapter` | string | omitempty,oneof=generic cisco aruba-cx | none | general | read | Empty: chosen by what the device reports. |
| `address` | string | required,ip | none | general | read | The address the device is managed and polled at. |
| `allow_v2c` | bool | - | none | general | read | AllowV2C is needed for a v2c profile, as on a discovery (N2). |
| `building` | string | max=64 | none | general | read | Where the device is (ADR T6 in docs/development/design-system/topology): the topology groups switches by building and floor, from these when they are set, else from the device's sysLocation. |
| `config_every` | string | omitempty,duration | none | intervals | read | Default 15m. |
| `floor` | string | max=64 | none | general | read | Empty: from its sysLocation. |
| `match` | string | required,max=128 | none | general | read | Its LLDP chassis id (a MAC) or its management address. |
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
| `profile` | Ref[SNMPProfile] | required | none | general | read | The SNMP profile the device is polled with. |
| `role` | string | omitempty,oneof=core distribution access access-point router firewall other | none | general | read | What it is for; the checks use it. |
| `site` | Ref[Site] | - | none | general | read | The node of this site reads it; empty is any node that has a discovery for it. |
| `state_every` | string | omitempty,duration | none | intervals | read | Interval overrides (N3): a slow agent may need longer. |

# References

- `profile` (authenticates_with: authenticates with)
- `site` (belongs_to: belongs to)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
