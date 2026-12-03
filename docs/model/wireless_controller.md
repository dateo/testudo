---
type: Data Model Kind
title: "Wireless controller (wireless_controller)"
description: "WirelessController is a controller the access point views read (network devices ADR N9), read only, with a read-only local account; the kind's fields, validation, references and permissions."
tags: [model, configuration, wireless-controller]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/wireless_controller"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Wireless controller

WirelessController is a controller the access point views read (network devices ADR N9), read only, with a read-only local account.

| | |
| --- | --- |
| Kind | `wireless_controller` |
| API | [`/api/v1/wireless-controllers`](../api/wireless-controllers.md) |
| Console | `discovery/wireless-controllers` |
| Scopes | global, site, node |
| Permission | [`discovery.wireless_controller`](../permissions/discovery.wireless_controller.md) |
| AI | read+propose, risk low |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `enabled` | bool | - | none | general | read | A disabled controller is not polled. |
| `every` | string | omitempty,duration | none | general | read | Default 1m. |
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
| `password_credential` | Ref[Credential] | required | none | general | read | The credential with the controller account's password. |
| `site` | string | max=64 | none | general | read | The controller's short site name; empty is default. |
| `tls_fingerprint` | string | omitempty,min=64,max=64,hexadecimal | none | general | read | TLSFingerprint pins the controller's certificate (SHA-256 of its DER, hex); empty trusts the system's CAs. |
| `type` | string | required,oneof=unifi | none | general | read | UniFi Network (a controller or a UniFi OS console). |
| `url` | string | required,url,startswith=https://,max=512 | none | general | read | Such as https://unifi.example.org:8443. |
| `username` | string | required,max=128 | none | general | read | A local account with read-only rights. |

# References

- `password_credential` (authenticates_with: authenticates with)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
