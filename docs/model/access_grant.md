---
type: Data Model Kind
title: "Access grant (access_grant)"
description: "AccessGrant is access to a resource that one user has for a limited time: what an approved request, a policy without approval or a break-glass becomes; the kind's fields, validation, references and permissions."
tags: [model, configuration, access-grant]
status: stable
timestamp: "2026-12-08T18:25:23Z"
resource: "testudo:model/access_grant"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-08T18:25:23Z }
---

# Access grant

AccessGrant is access to a resource that one user has for a limited time: what an approved request, a policy without approval or a break-glass becomes. The packet filter lets the user's WireGuard peers reach the resource while the grant exists; the grant is removed when it ends, and the connections…

| | |
| --- | --- |
| Kind | `access_grant` |
| API | [`/api/v1/access-grants`](../api/access-grants.md) |
| Console | `access/grants` |
| Scopes | global, site, node |
| Permission | [`access.access_grant`](../permissions/access.access_grant.md) |
| Actions | `session.kill` |
| AI | read, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `approved_by` | string | max=128 | none | general | read | The person who approved the request this grant came from; empty for a break-glass grant. |
| `break_glass` | bool | - | none | general | read | Set when the grant was taken as break-glass access without an approval (admins only, at most 4 hours). |
| `duration` | string | omitempty,duration | none | general | read | How long the grant lasts once in force, such as 1h; its end is set when it comes into force. |
| `ends` | *time.Time | required_without=Duration | none | general | read | When the grant ends: its firewall rules are removed and its open connections are cut. Empty while it waits to come into force. |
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
| `policy` | Ref[AccessPolicy] | - | none | general | read | The access policy the grant was given under; empty for a break-glass grant. |
| `reason` | string | max=512 | none | general | read | Why the access was asked for, as the requester wrote it. |
| `request` | string | max=64 | none | general | read | The request in the access log. |
| `resource` | Ref[AccessResource] | required | none | general | read | The resource the grant opens. |
| `started` | *time.Time | - | none | general | read | When the grant came into force; empty while it waits. |
| `user` | Ref[User] | required | none | general | read | The person the grant is for; their VPN peers get the access. |

# References

- `policy` (granted_under: was granted under)
- `resource` (gives_access: gives access to)
- `user` (granted_to: is granted to)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
