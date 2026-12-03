---
type: Data Model Kind
title: "Intrusion prevention (ips_policy)"
description: "IPSPolicy runs Suricata on the node's forwarded traffic: inline, where what its rules drop is dropped, or on a copy, where it only reports; the kind's fields, validation, references and permissions."
tags: [model, configuration, ips-policy]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/ips_policy"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Intrusion prevention

IPSPolicy runs Suricata on the node's forwarded traffic: inline, where what its rules drop is dropped, or on a copy, where it only reports. Only traffic the packet filter lets through is inspected.

| | |
| --- | --- |
| Kind | `ips_policy` |
| API | [`/api/v1/ips-policies`](../api/ips-policies.md) |
| Console | `firewall/ips` |
| Scopes | global, site, node |
| Permission | [`firewall.ips_policy`](../permissions/firewall.ips_policy.md) |
| AI | read, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `disable` | []string | max=1024,dive,min=3,max=256 | none | general | read | Rules that do not run: sid:<n> or classtype:<name> or msg:<prefix>. |
| `drop` | []string | max=256,dive,min=3,max=256 | none | general | read | Rules that drop in ips mode: all or sid:<n> or classtype:<name> or msg:<prefix>; the others alert. |
| `enable` | []string | max=1024,dive,min=3,max=256 | none | general | read | Rules the source ships turned off that run here. |
| `enabled` | bool | - | none | general | read | A disabled policy inspects nothing. |
| `fail_closed` | bool | - | none | general | read | Without it traffic passes uninspected while Suricata is down or cannot keep up. |
| `home_nets` | []string | max=64,dive,cidr | none | general | read | Empty is the private ranges. |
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
| `mode` | string | required,oneof=ips ids | none | general | read | Ips: inline and what the rules drop is dropped; ids: a copy is inspected and nothing is dropped. |
| `queue` | int, count | min=0,max=65000 | none | general | read | The first NFQUEUE number; empty is 0. |
| `rule_sources` | []Ref[IPSRuleSource] | max=16 | none | general | read | The rule sources whose rules the policy inspects with; empty uses every enabled source. |
| `threads` | int, count | min=0,max=16 | none | general | read | Queues and workers for ips; empty is 1. |
| `threat_categories` | []string | max=16,dive,oneof=c2 malware phishing botnet attacker scanner spam tor anonymizer cryptomining ads tracking adult gambling other | none | general | read | Domains the intelligence sources list in these categories are looked for in DNS questions and TLS server names and HTTP hosts. |
| `zones` | []Ref[Zone] | required,min=1,max=32 | none | general | read | Forwarded traffic from or to these zones is inspected. |

# References

- `rule_sources` (uses: uses)
- `zones` (protects: protects)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
