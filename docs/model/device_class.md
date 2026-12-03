---
type: Data Model Kind
title: "Device class (device_class)"
description: "DeviceClass is an operator's word on what a device or host of the infrastructure map is: its class, and a name to show for it; the kind's fields, validation, references and permissions."
tags: [model, configuration, device-class]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/device_class"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Device class

DeviceClass is an operator's word on what a device or host of the infrastructure map is: its class, and a name to show for it. It matches by MAC, chassis id, address or system name.

| | |
| --- | --- |
| Kind | `device_class` |
| API | [`/api/v1/device-classes`](../api/device-classes.md) |
| Console | `discovery/device-classes` |
| Scopes | global |
| Permission | [`discovery.device_class`](../permissions/discovery.device_class.md) |
| AI | read+propose, risk low |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `class` | string | required,oneof=router switch firewall access-point wireless-controller load-balancer server workstation printer phone camera iot console-server storage hypervisor host other | none | general | read | What kind of device the class stands for, such as switch or printer; it picks the icon and the checks that apply. |
| `display_name` | string | max=64 | none | general | read | Empty: what the device calls itself. |
| `match` | string | required,max=128 | none | general | read | Its MAC or chassis id or address or system name. |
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

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
