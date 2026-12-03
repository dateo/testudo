---
type: Data Model Kind
title: "RADIUS accounting (radius_accounting)"
description: "RADIUSAccounting takes RADIUS accounting from switches and access points that authenticate users (802.1X) and from VPN concentrators: who is behind which address; the kind's fields, validation, references and permissions."
tags: [model, configuration, radius-accounting]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/radius_accounting"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# RADIUS accounting

RADIUSAccounting takes RADIUS accounting from switches and access points that authenticate users (802.1X) and from VPN concentrators: who is behind which address. Identity aliases turn that into addresses for the packet filter.

| | |
| --- | --- |
| Kind | `radius_accounting` |
| API | [`/api/v1/radius-accounting`](../api/radius-accounting.md) |
| Console | `system/lanid` |
| Scopes | global, site, node |
| Permission | [`iam.radius_accounting`](../permissions/iam.radius_accounting.md) |
| AI | read+propose, risk low |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `clients` | []string | required,min=1,max=64,dive,cidr | none | general | read | Networks of the switches and access points that report. |
| `credential` | Ref[Credential] | - | none | general | read | The credential with the shared secret of the accounting server. |
| `directory` | Ref[LDAPDirectory] | - | none | general | read | A directory that finds the groups of users whose report carries none. |
| `enabled` | bool | - | none | general | read | A disabled accounting target is sent nothing. |
| `group_attribute` | string | omitempty,oneof=Class Filter-Id | none | general | read | Where a report carries the user's groups. |
| `listen` | string | omitempty,hostport | none | general | read | Empty is :1813. |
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
| `secret` | string | max=128 | secret | general | none | Kept in a credential now; see Shared secret. Deprecated: use credential. |
| `session_timeout` | string | omitempty,duration | none | general | read | How long a session lives without an update; empty is 12h. |

# References

- `credential` (authenticates_with: authenticates with)
- `directory` (looks_up: looks up groups in)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
