---
type: Data Model Kind
title: "Access settings (access_settings)"
description: "AccessSettings are how privileged access works everywhere: the pools the virtual addresses of resources come from; the kind's fields, validation, references and permissions."
tags: [model, configuration, access-settings]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/access_settings"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Access settings

AccessSettings are how privileged access works everywhere: the pools the virtual addresses of resources come from. There is at most one, global; it is made with the defaults when the first resource needs a virtual address.

| | |
| --- | --- |
| Kind | `access_settings` |
| API | [`/api/v1/access-settings`](../api/access-settings.md) |
| Console | `access/settings` |
| Scopes | global |
| Permission | [`access.access_settings`](../permissions/access.access_settings.md) |
| AI | read+propose, risk high |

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
| `virtual_pool_v4` | string | omitempty,cidr | none | general | read | The IPv4 network the virtual addresses of resources come from; empty is 100.70.0.0/16. It must not overlap an interface, a tunnel's addresses, a site's networks or a resource's target; clients need it in their tunnel's routes. Changing it gives every resource outside the new pool a new address. |
| `virtual_pool_v6` | string | omitempty,cidr | none | general | read | A unique local IPv6 network (in fc00::/7, /48 to /120) the virtual addresses of resources come from. One /64 with a random global ID (RFC 4193) is generated when the settings are made; empty gives resources no IPv6 virtual address. |

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
