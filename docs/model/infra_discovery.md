---
type: Data Model Kind
title: "Infrastructure discovery (infra_discovery)"
description: "InfraDiscovery is what the node asks over SNMP, and how often: the devices at the seeds and, following their LLDP and CDP neighbours, the devices those name, within the networks given; the kind's fields, validation, references and permissions."
tags: [model, configuration, infra-discovery]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/infra_discovery"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Infrastructure discovery

InfraDiscovery is what the node asks over SNMP, and how often: the devices at the seeds and, following their LLDP and CDP neighbours, the devices those name, within the networks given.

| | |
| --- | --- |
| Kind | `infra_discovery` |
| API | [`/api/v1/infra-discoveries`](../api/infra-discoveries.md) |
| Console | `discovery/infrastructure` |
| Scopes | global, site, node |
| Permission | [`discovery.infra_discovery`](../permissions/discovery.infra_discovery.md) |
| AI | read+propose, risk low |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `allow_v2c` | bool | - | none | general | read | SNMPv2c sends its community in clear text; without this a v2c profile is never used here. |
| `check_public` | bool | - | none | general | read | Once a day each device found is asked with the community public; an answer is a finding. Needs Allow SNMPv2c. |
| `enabled` | bool | - | none | general | read | A disabled discovery polls no devices. |
| `every` | string | required,duration | none | general | read | Such as 15m; at least 5m. |
| `follow_neighbors` | bool | - | none | general | read | Also ask the management addresses LLDP and CDP name. |
| `max_devices` | int, count | min=0,max=4096 | none | general | read | Empty is 256. |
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
| `networks` | []string | max=64,dive,cidr | none | general | read | The networks a poll may go to; a neighbour elsewhere is drawn but not asked. Empty: the seeds. |
| `profiles` | []Ref[SNMPProfile] | required,min=1,max=8 | none | general | read | Tried in order; the first that answers is kept for the device. |
| `seeds` | []string | required,min=1,max=64,dive,cidr_or_ip | none | general | read | Addresses or networks of at most a /22 whose devices are asked first. |

# References

- `profiles` (authenticates_with: authenticates with)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
