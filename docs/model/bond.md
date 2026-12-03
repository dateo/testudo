---
type: Data Model Kind
title: "Bond (bond)"
description: "Bond joins network devices of a node into one link: LACP (802.3ad) with a switch, or active-backup without one; the kind's fields, validation, references and permissions."
tags: [model, configuration, bond]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/bond"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Bond

Bond joins network devices of a node into one link: LACP (802.3ad) with a switch, or active-backup without one. Testudo creates the device and enslaves the members; an interface of the model gives it addresses.

| | |
| --- | --- |
| Kind | `bond` |
| API | [`/api/v1/bonds`](../api/bonds.md) |
| Console | `interfaces/bonds` |
| Scopes | node |
| Permission | [`interfaces.bond`](../permissions/interfaces.bond.md) |
| AI | read+propose, risk low |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `device` | string | required,ifname | none | general | read | Name of the bond such as bond0. |
| `enabled` | bool | - | none | general | read | A disabled bond is kept but not configured. |
| `hash_policy` | string | omitempty,oneof=layer2 layer2+3 layer3+4 encap2+3 encap3+4 | none | general | read | How traffic is spread over the members; empty takes the kernel's default (layer2). |
| `lacp_rate` | string | omitempty,oneof=slow fast | none | general | read | How often LACP partners exchange messages in 802.3ad mode; empty is slow (every 30 s). |
| `members` | []Ref[Interface] | required,min=1,max=16 | none | general | read | Devices joined into the bond. |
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
| `miimon` | int, count | min=0,max=10000 | none | general | read | Empty is 100. |
| `mode` | string | required,oneof=802.3ad active-backup balance-rr balance-xor broadcast balance-tlb balance-alb | none | general | read | 802.3ad is LACP with a switch. |
| `primary` | Ref[Interface] | - | none | general | read | For active-backup and the balance-tlb and balance-alb modes. |

# References

- `members` (built_on: is built on)
- `primary` (uses: uses)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
