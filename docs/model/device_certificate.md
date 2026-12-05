---
type: Data Model Kind
title: "Device certificate (device_certificate)"
description: "DeviceCertificate is a certificate Testudo's authority issued to one person's device when it was set up at a captive portal for an Enterprise Wi-Fi network; the kind's fields, validation, references and permissions."
tags: [model, configuration, device-certificate]
status: stable
timestamp: "2026-12-05T17:13:37Z"
resource: "testudo:model/device_certificate"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-05T17:13:37Z }
---

# Device certificate

DeviceCertificate is a certificate Testudo's authority issued to one person's device when it was set up at a captive portal for an Enterprise Wi-Fi network. Deleting it revokes the certificate; so does disabling or deleting the user. The private key went to the device once and is kept nowhere.

| | |
| --- | --- |
| Kind | `device_certificate` |
| API | [`/api/v1/device-certificates`](../api/device-certificates.md) |
| Console | `nac/device-certificates` |
| Scopes | global |
| Permission | [`nac.device_certificate`](../permissions/nac.device_certificate.md) |
| AI | read, risk low |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `device` | string | max=64 | none | general | read | What the device said it is when it was set up, such as iPhone or Android. |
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
| `network` | Ref[WiFiNetwork] | required | none | general | read | The Enterprise Wi-Fi network the device was set up for. |
| `not_after` | *time.Time | - | none | general | read | When the certificate expires; set by the server. |
| `portal` | Ref[CaptivePortal] | - | none | general | read | The captive portal the device was set up at. |
| `serial` | string | required,max=64,hexadecimal | none | general | read | The certificate's serial number in hexadecimal; set by the server. |
| `user` | Ref[User] | required | personal | general | read | The person the certificate names; it signs them in on the network. |

# References

- `network` (uses: uses)
- `portal` (uses: uses)
- `user` (issued_for: was issued for)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
