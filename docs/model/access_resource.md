---
type: Data Model Kind
title: "Access resource (access_resource)"
description: "AccessResource is something a just-in-time grant can open: a network target, optionally reached through a brokered ssh or rdp session. The kind's fields, validation, references and permissions."
resource: "testudo:model/access_resource"
sources:
  - id: model
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-11-27T06:24:59Z }
---

# Access resource

AccessResource is something a just-in-time grant can open: a network target, optionally reached through a brokered ssh or rdp session.

| | |
| --- | --- |
| Kind | `access_resource` |
| API | [`/api/v1/access-resources`](../api/access-resources.md) |
| Console | `access/resources` |
| Scopes | global, site, node |
| Permission | [`access.access_resource`](../permissions/access.access_resource.md) |
| AI | read, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `broker_ref` | string | max=128 | none | general | read | The broker holds the credentials; none are stored here. |
| `login` | string | max=64 | none | general | read | The account name a brokered session logs in with; empty asks the person at connection time. |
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
| `ports` | string | omitempty,portrange | none | general | read | The ports opened to the target, such as 22 or 8000-8100; empty means all ports of the protocol. |
| `protocol` | string | required,oneof=any tcp udp | none | general | read | The transport protocol opened to the target: any, tcp or udp. |
| `target` | string | required,cidr_or_ip | none | general | read | Address or network. |
| `type` | string | required,oneof=network ssh rdp | none | general | read | How the resource is reached: network (firewall rules only), ssh or rdp (a brokered session). |
