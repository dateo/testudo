---
type: Data Model Kind
title: "Network access settings (nac_settings)"
description: "NACSettings is how network access works at a site (or everywhere); the kind's fields, validation, references and permissions."
tags: [model, configuration, nac-settings]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/nac_settings"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Network access settings

NACSettings is how network access works at a site (or everywhere).

| | |
| --- | --- |
| Kind | `nac_settings` |
| API | [`/api/v1/nac-settings`](../api/nac-settings.md) |
| Console | `nac/settings` |
| Scopes | global, site |
| Permission | [`nac.nac_settings`](../permissions/nac.nac_settings.md) |
| AI | read+propose, risk low |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `default_mode` | string | omitempty,oneof=off monitor enforce | none | general | read | Empty is off. |
| `eap_tls` | bool | - | none | methods | read | Certificates from a trusted authority; recommended. |
| `enabled` | bool | - | none | general | read | FreeRADIUS answers access requests here. |
| `fail_mode` | string | omitempty,oneof=defaults reject no_answer | none | general | read | Defaults: FreeRADIUS answers from its fallback table. reject: refuse. |
| `mab` | bool | - | none | methods | read | For printers and phones and IoT that cannot do 802.1X. |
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
| `peap` | bool | - | none | methods | read | Password logins against Active Directory through ntlm_auth. MSCHAPv2 can be cracked offline if a client trusts the wrong server. |
| `reauthenticate` | string | omitempty,duration | none | general | read | Sent as the session timeout when a role sets none; empty is 8h. |
| `server_certificate` | Ref[Certificate] | - | none | certificates | read | The certificate the RADIUS server presents in EAP. |
| `stale_groups` | string | omitempty,duration | none | general | read | How long a user's last known groups are used while the directory cannot be asked; empty is 24h. |
| `tls_min_version` | string | omitempty,oneof=1.2 1.3 | none | certificates | read | Empty is 1.2. |
| `trusted_cas` | []Ref[CertificateAuthority] | max=16 | none | certificates | read | The authorities whose client certificates are accepted. |
| `ttls` | bool | - | none | methods | read | Passwords checked against the directory inside a TLS tunnel. |

# References

- `server_certificate` (signs_with: uses certificate)
- `trusted_cas` (trusts: trusts certificates of)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
