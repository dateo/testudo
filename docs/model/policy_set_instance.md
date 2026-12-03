---
type: Data Model Kind
title: "Policy set instance (policy_set_instance)"
description: "PolicySetInstance places a set: the From and To zones of its rules, the sources and destinations its rules leave open, and where in the order its rules start; the kind's fields, validation, references and permissions."
tags: [model, configuration, policy-set-instance]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/policy_set_instance"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Policy set instance

PolicySetInstance places a set: the From and To zones of its rules, the sources and destinations its rules leave open, and where in the order its rules start.

| | |
| --- | --- |
| Kind | `policy_set_instance` |
| API | [`/api/v1/policy-set-instances`](../api/policy-set-instances.md) |
| Console | `firewall/policy-set-instances` |
| Scopes | global, site, node |
| Permission | [`firewall.policy_set_instance`](../permissions/firewall.policy_set_instance.md) |
| AI | read+propose, risk medium |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `destination` | []ObjRef | max=64 | none | general | read | The destinations the set's rules are placed for. |
| `enabled` | bool | - | none | general | read | A disabled placement makes no rules. |
| `from_zones` | []Ref[Zone] | max=32 | none | general | read | Empty is any zone; This firewall for traffic the firewall sends. |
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
| `sequence` | int | min=0,max=1000000 | none | general | read | Where its rules start among the filter rules; they take this and the next numbers. |
| `set` | Ref[PolicySet] | required | none | general | read | The policy set placed. |
| `source` | []ObjRef | max=64 | none | general | read | The sources the set's rules are placed for. |
| `to_zones` | []Ref[Zone] | max=32 | none | general | read | Empty is any zone; This firewall for traffic addressed to the firewall. |

# References

- `destination` (matches_to: matches traffic to)
- `from_zones` (matches_from: matches traffic from)
- `set` (uses: uses)
- `source` (matches_from: matches traffic from)
- `to_zones` (matches_to: matches traffic to)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
