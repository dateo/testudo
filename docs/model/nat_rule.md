---
type: Data Model Kind
title: "NAT rule (nat_rule)"
description: "NATRule is a destination, source, masquerade or one-to-one translation; the kind's fields, validation, references and permissions."
tags: [model, configuration, nat-rule]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/nat_rule"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# NAT rule

NATRule is a destination, source, masquerade or one-to-one translation.

| | |
| --- | --- |
| Kind | `nat_rule` |
| API | [`/api/v1/nat-rules`](../api/nat-rules.md) |
| Console | `firewall/nat` |
| Scopes | global, site, node |
| Permission | [`firewall.nat_rule`](../permissions/firewall.nat_rule.md) |
| AI | read, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `destination` | string | omitempty,cidr_or_ip | none | match | read | The original destination matched; empty matches any. |
| `enabled` | bool | - | none | enable | read | A disabled rule is kept but not rendered. |
| `interface` | Ref[Interface] | - | none | match | read | The interface the translation happens on; empty takes the zone's. |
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
| `port` | string | omitempty,portrange | none | match | read | The original destination port matched; empty matches any. |
| `protocol` | string | required,oneof=any tcp udp | none | match | read | The protocol matched: any, tcp or udp. |
| `reflection` | bool | - | none | translation | read | Make the forward reachable from inside. |
| `sequence` | int | min=0,max=1000000 | none | order | read | Where the rule stands; the lowest number is checked first. |
| `source_nets` | []string | max=64,dive,cidr_or_ip | none | match | read | The source networks matched; empty matches any. |
| `translate_host` | Ref[Host] | - | none | translation | read | Instead of an address: the host's address and it follows the host. |
| `translate_port` | string | omitempty,portrange | none | translation | read | The port the destination is changed to; empty keeps it. |
| `translate_to` | string | omitempty,cidr_or_ip | none | translation | read | The address the traffic is translated to; empty for masquerade or with a host. |
| `type` | string | required,oneof=dnat snat masquerade one_to_one | none | translation | read | The translation: dnat, snat, masquerade or one_to_one. |
| `zone` | Ref[Zone] | - | none | match | read | The zone whose interfaces the translation happens on. |

# References

- `interface` (translates_on: translates on)
- `translate_host` (forwards_to: forwards to)
- `zone` (translates_on: translates on)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
