---
type: Data Model Kind
title: "SNMP user (snmp_user)"
description: "SNMPUser is an SNMPv3 user of the node's SNMP agent: authenticated with SHA-256 and encrypted with AES, read-only; the kind's fields, validation, references and permissions."
tags: [model, configuration, snmp-user]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/snmp_user"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# SNMP user

SNMPUser is an SNMPv3 user of the node's SNMP agent: authenticated with SHA-256 and encrypted with AES, read-only. Community strings (SNMPv1 and v2c) are not offered.

| | |
| --- | --- |
| Kind | `snmp_user` |
| API | [`/api/v1/snmp-users`](../api/snmp-users.md) |
| Console | `services/snmp-users` |
| Scopes | global, site, node |
| Permission | [`services.snmp_user`](../permissions/services.snmp_user.md) |
| AI | read+propose, risk low |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `auth_credential` | Ref[Credential] | - | none | general | read | The credential with the user's authentication password. |
| `auth_password` | string | max=128 | secret | general | none | Kept in a credential now; see Authentication password. Deprecated: use auth_credential. |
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
| `priv_credential` | Ref[Credential] | - | none | general | read | The credential with the user's privacy password. |
| `priv_password` | string | max=128 | secret | general | none | Kept in a credential now; see Privacy password. Deprecated: use priv_credential. |
| `username` | string | required,objname,max=32 | none | general | read | The SNMPv3 user name. |

# References

- `auth_credential` (authenticates_with: authenticates with)
- `priv_credential` (authenticates_with: authenticates with)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
