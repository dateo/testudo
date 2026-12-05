---
type: Data Model Kind
title: "Access policy (access_policy)"
description: "AccessPolicy says who may request access to a resource and under which conditions; the kind's fields, validation, references and permissions."
tags: [model, configuration, access-policy]
status: stable
timestamp: "2026-12-05T22:59:22Z"
resource: "testudo:model/access_policy"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-05T22:59:22Z }
---

# Access policy

AccessPolicy says who may request access to a resource and under which conditions.

| | |
| --- | --- |
| Kind | `access_policy` |
| API | [`/api/v1/access-policies`](../api/access-policies.md) |
| Console | `access/policies` |
| Scopes | global, site, node |
| Permission | [`access.access_policy`](../permissions/access.access_policy.md) |
| AI | read, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `everyone` | bool | - | none | general | read | Lets every signed-in user ask for the resource, besides the users and groups named. |
| `from_zones` | []Ref[Zone] | max=32 | none | general | read | Where the access may be used from. Empty: only from the people's WireGuard peers, as before. With zones: from their devices in these zones that Testudo ties to them (802.1X or RADIUS accounting, the captive portal, a WireGuard peer); a device with no known user never matches. |
| `groups` | []Ref[Group] | max=64 | none | general | read | Groups whose members may ask for the resource. |
| `max_duration` | string | required,duration | none | general | read | For example 4h. |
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
| `requires_approval` | bool | - | none | general | read | A request needs an approver's yes; without it a request is granted at once. |
| `requires_mfa` | bool | - | none | general | read | A request needs a second factor at the time of asking. |
| `resource` | Ref[AccessResource] | required | none | general | read | The resource this policy lets people ask for. |
| `users` | []Ref[User] | max=256 | none | general | read | Users who may ask for the resource. |

# References

- `from_zones` (matches_from: matches traffic from)
- `groups` (lets_in: lets in)
- `resource` (gives_access: gives access to)
- `users` (lets_in: lets in)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
