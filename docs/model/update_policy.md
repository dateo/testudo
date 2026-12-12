---
type: Data Model Kind
title: "Update policy (update_policy)"
description: "UpdatePolicy says where a node finds signed releases of Testudo (a channel or a pinned version at a source), how often it checks, and when it may install them and reboot: in its maintenance window, by itself only with auto_install; the kind's fields, validation, references and permissions."
tags: [model, configuration, update-policy]
status: stable
timestamp: "2026-12-12T17:36:45Z"
resource: "testudo:model/update_policy"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-12T17:36:45Z }
---

# Update policy

UpdatePolicy says where a node finds signed releases of Testudo (a channel or a pinned version at a source), how often it checks, and when it may install them and reboot: in its maintenance window, by itself only with auto_install. The narrowest policy that applies to a node is the node's; without one a node checks nothing.

| | |
| --- | --- |
| Kind | `update_policy` |
| API | [`/api/v1/update-policies`](../api/update-policies.md) |
| Console | `system/updates` |
| Scopes | global, site, node |
| Permission | [`system.update_policy`](../permissions/system.update_policy.md) |
| AI | read, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `auto_install` | bool | - | none | general | read | The node installs a new release by itself in its window. Off, it only says that one is there, and someone installs it. |
| `channel` | string | required,max=32 | none | general | read | stable or beta, or a release version to pin: the node then installs that version and nothing newer. |
| `check_interval` | string | omitempty,duration | none | general | read | How often the node looks for a new release; empty is every 24 hours. |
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
| `reboot` | string | omitempty,oneof=in_window manual | none | general | read | After an image is installed into the other slot: in_window reboots into it in the maintenance window, manual waits until someone reboots. Empty is in_window. |
| `source` | string | required,max=512 | none | general | read | Where the releases are: an https:// URL, or file:/// and a directory for a local source (a stick, a mirror on the node). Every release is checked against the signing keys the node trusts. |
| `window_days` | []string | max=7,dive,oneof=mon tue wed thu fri sat sun | none | general | read | The days of the maintenance window; empty is every day. |
| `window_from` | string | omitempty,max=5 | none | general | read | The window's start, HH:MM in its time zone. A window that ends before it starts runs over midnight. |
| `window_to` | string | omitempty,max=5 | none | general | read | The window's end, HH:MM in its time zone. |
| `window_tz` | string | omitempty,max=64 | none | general | read | The window's time zone, such as Europe/Berlin; empty is UTC. |

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
