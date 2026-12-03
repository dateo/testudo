---
type: Data Model Kind
title: "Access role (nac_role)"
description: "NACRole is what a session gets: a zone (its VLAN is resolved per site and switch), timeouts and an optional filter; the kind's fields, validation, references and permissions."
tags: [model, configuration, nac-role]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/nac_role"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Access role

NACRole is what a session gets: a zone (its VLAN is resolved per site and switch), timeouts and an optional filter.

| | |
| --- | --- |
| Kind | `nac_role` |
| API | [`/api/v1/nac-roles`](../api/nac-roles.md) |
| Console | `nac/roles` |
| Scopes | global |
| Permission | [`nac.nac_role`](../permissions/nac.nac_role.md) |
| AI | read+propose, risk low |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `builtin` | string | omitempty,oneof=registration quarantine | none | general | read | Builtin marks Registration and Quarantine: they cannot be deleted. |
| `filter` | string | max=64 | none | general | read | An ACL or role name the switch knows (Filter-Id and the vendor's own attribute). |
| `identity` | bool | - | none | general | read | Identity: the session's user is put into the identity map, so user and group rules apply to it. |
| `idle_timeout` | string | omitempty,duration | none | general | read | How long a session may be idle before it ends, such as 30m; empty takes the switch's default. |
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
| `session_timeout` | string | omitempty,duration | none | general | read | Re-authentication after this; empty: the site's setting. |
| `vlans` | []NACVLANChoice | max=64,dive | none | general | read | Only where the zone has several VLANs on a switch. |
| `vlans.client` | Ref[RADIUSClient] | - | none | general | read | Empty: every one at the site. |
| `vlans.site` | Ref[Site] | - | none | general | read | The site this VLAN choice applies to. |
| `vlans.vid` | int | required,min=1,max=4094 | none | general | read | The VLAN given at that site. |
| `zone` | Ref[Zone] | required | none | general | read | Sessions arrive in this zone; Testudo resolves its VLAN per site and switch. |

# References

- `vlans.client` (applies_to: sets network access for)
- `vlans.site` (belongs_to: belongs to)
- `zone` (assigns_zone: puts sessions into)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
