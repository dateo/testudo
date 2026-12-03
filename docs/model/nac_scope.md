---
type: Data Model Kind
title: "Network access scope (nac_scope)"
description: "NACScope says where network access applies and how strictly: a site, a zone, a Wi-Fi network, a switch or a range of its ports; the kind's fields, validation, references and permissions."
tags: [model, configuration, nac-scope]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/nac_scope"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Network access scope

NACScope says where network access applies and how strictly: a site, a zone, a Wi-Fi network, a switch or a range of its ports.

| | |
| --- | --- |
| Kind | `nac_scope` |
| API | [`/api/v1/nac-scopes`](../api/nac-scopes.md) |
| Console | `nac/scopes` |
| Scopes | global, site, node |
| Permission | [`nac.nac_scope`](../permissions/nac.nac_scope.md) |
| AI | read+propose, risk low |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `applies` | string | required,oneof=site zone ssid switch ports | none | general | read | The most specific scope wins: ports then switch then Wi-Fi network then zone then site. |
| `client` | Ref[RADIUSClient] | - | none | general | read | The switch or access point the scope applies to; empty applies to all. |
| `default_role` | Ref[NACRole] | - | none | general | read | What Monitor hands out and what the fallback gives a valid certificate; empty keeps the port's own VLAN. |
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
| `mode` | string | required,oneof=off monitor enforce | none | general | read | Off: no checks. Monitor: allow and record what would happen. |
| `monitor_until` | *time.Time | - | none | general | read | The planned end of a Monitor rollout; a reminder; nothing switches by itself. |
| `note` | string | max=256 | none | general | read | Free text about the scope. |
| `ports` | string | max=256 | none | general | read | Port names or ranges such as Gi1/0/1-24 or 1:1-1:48. |
| `site` | Ref[Site] | - | none | general | read | The site the scope applies to; empty applies to all. |
| `ssid` | string | max=32 | none | general | read | The Wi-Fi network the scope applies to; empty applies to all. |
| `zone` | Ref[Zone] | - | none | general | read | The zone the scope applies to; empty applies to all. |

# References

- `client` (applies_to: sets network access for)
- `default_role` (assigns: gives the role)
- `site` (applies_to: sets network access for)
- `zone` (applies_to: sets network access for)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
