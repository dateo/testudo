---
type: Data Model Kind
title: "Policy set (policy_set)"
description: "PolicySet is the rules, in order; the kind's fields, validation, references and permissions."
tags: [model, configuration, policy-set]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/policy_set"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Policy set

PolicySet is the rules, in order.

| | |
| --- | --- |
| Kind | `policy_set` |
| API | [`/api/v1/policy-sets`](../api/policy-sets.md) |
| Console | `firewall/policy-sets` |
| Scopes | global, site, node |
| Permission | [`firewall.policy_set`](../permissions/firewall.policy_set.md) |
| AI | read+propose, risk medium |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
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
| `rules` | []PolicySetRule | required,min=1,max=64,dive | none | general | read | The rules of the set, in order. |
| `rules.action` | string | required,oneof=accept drop reject | none | general | read | What the rule does with a match: accept, drop or reject. |
| `rules.destination` | []ObjRef | max=64 | none | general | read | Empty: the instance's destinations. |
| `rules.log` | bool | - | none | general | read | Logs every packet the rule matches. |
| `rules.name` | string | required,objname | none | general | read | The rule's name within the set; placements name their rules after it. |
| `rules.ports` | []string | max=64,dive,portrange | none | general | read | Destination ports matched; empty matches any. |
| `rules.protocol` | string | required,oneof=any tcp udp icmp icmpv6 | none | general | read | The protocol matched: any, tcp, udp, icmp or icmpv6. |
| `rules.services` | []ObjRef | max=16 | none | general | read | Services matched besides the ports. |
| `rules.source` | []ObjRef | max=64 | none | general | read | Empty: the instance's sources. |
| `tags` | []string | max=16,dive,objname | none | general | read | Words for grouping and filtering policy sets. |

# References

- `rules.destination` (matches_to: matches traffic to)
- `rules.services` (matches_ports: matches the ports of)
- `rules.source` (matches_from: matches traffic from)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
