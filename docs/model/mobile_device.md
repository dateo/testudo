---
type: Data Model Kind
title: "Mobile device (mobile_device)"
description: "MobileDevice is a phone paired with the console (ADR 0042): the Testudo app, whose key in the phone's Secure Enclave renews its short-lived tokens; the kind's fields, validation, references and permissions."
tags: [model, configuration, mobile-device]
status: stable
timestamp: "2026-12-06T10:19:25Z"
resource: "testudo:model/mobile_device"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-06T10:19:25Z }
---

# Mobile device

MobileDevice is a phone paired with the console (ADR 0042): the Testudo app, whose key in the phone's Secure Enclave renews its short-lived tokens. Disabling or deleting it signs the phone out.

| | |
| --- | --- |
| Kind | `mobile_device` |
| API | [`/api/v1/mobile-devices`](../api/mobile-devices.md) |
| Console | `system/mobile-devices` |
| Scopes | global |
| Permission | [`iam.mobile_device`](../permissions/iam.mobile_device.md) |
| AI | none, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `disabled` | bool | - | none | general | read | Signs the phone out until enabled again; deleting it signs it out for good. |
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
| `platform` | string | required,oneof=ios android | none | general | read | The phone's system: ios or android. |
| `public_key` | string | required,max=512 | none | general | read | The public half of the key in the phone's Secure Enclave (P-256, base64 of its SubjectPublicKeyInfo); it signs the renewal of the phone's tokens. The private half never leaves the phone. |
| `user` | Ref[User] | required | none | general | read | The person the phone was paired for; it acts as them. |

# References

- `user` (belongs_to: belongs to)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
