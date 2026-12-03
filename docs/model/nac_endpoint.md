---
type: Data Model Kind
title: "Endpoint (nac_endpoint)"
description: "NACEndpoint is what is durable and decided about one device: who owns it, whether it is registered or quarantined, which certificate it uses; the kind's fields, validation, references and permissions."
tags: [model, configuration, nac-endpoint]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/nac_endpoint"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Endpoint

NACEndpoint is what is durable and decided about one device: who owns it, whether it is registered or quarantined, which certificate it uses. When it was seen and its sessions are run-time records, not stored here.

| | |
| --- | --- |
| Kind | `nac_endpoint` |
| API | [`/api/v1/nac-endpoints`](../api/nac-endpoints.md) |
| Console | `nac/endpoints` |
| Scopes | global |
| Permission | [`nac.nac_endpoint`](../permissions/nac.nac_endpoint.md) |
| AI | read+propose, risk low |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `cert_issuer` | Ref[CertificateAuthority] | - | none | certificate | read | Certificate binding: only this certificate (its issuing authority and serial) may authenticate as this endpoint. |
| `cert_serial` | string | omitempty,max=64,hexadecimal | none | certificate | read | Hexadecimal. |
| `device_kind` | Ref[DeviceClass] | - | none | general | read | The kind of device the endpoint is, which policies can match. |
| `host` | Ref[Host] | - | none | general | read | The host object the endpoint is, when there is one. |
| `mac` | string | required,mac | personal | general | read | The endpoint's hardware address; network access is decided by it for devices without 802.1X. |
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
| `note` | string | max=256 | none | general | read | Free text about the endpoint. |
| `owner` | Ref[User] | - | personal | general | read | The person the endpoint belongs to. |
| `quarantine_reason` | string | max=256 | none | quarantine | read | Why the endpoint is quarantined. |
| `quarantined` | bool | - | none | quarantine | read | Quarantine. |
| `quarantined_at` | *time.Time | - | none | quarantine | read | When the endpoint was quarantined; set by the server. |
| `quarantined_by` | string | max=128 | personal | quarantine | read | A person or what raised it such as an IPS alert. |
| `registered_at` | *time.Time | - | none | registration | read | When the endpoint was registered; set by the server. |
| `registered_by` | string | max=128 | personal | registration | read | Registration. |
| `registered_until` | *time.Time | - | none | registration | read | Empty: until removed. |

# References

- `cert_issuer` (trusts: trusts certificates of)
- `device_kind` (uses: uses)
- `host` (uses: uses)
- `owner` (belongs_to: belongs to)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
