---
type: Data Model Kind
title: "LDAP directory (ldap_directory)"
description: "LDAPDirectory proves console logins against an LDAP directory or Active Directory; the groups it reports map to the model's groups by their claim value (the group's common name or its DN); the kind's fields, validation, references and permissions."
tags: [model, configuration, ldap-directory]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/ldap_directory"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# LDAP directory

LDAPDirectory proves console logins against an LDAP directory or Active Directory; the groups it reports map to the model's groups by their claim value (the group's common name or its DN). Directories are tried in the order of their Order, after the local users.

| | |
| --- | --- |
| Kind | `ldap_directory` |
| API | [`/api/v1/ldap-directories`](../api/ldap-directories.md) |
| Console | `system/ldap` |
| Scopes | global |
| Permission | [`iam.ldap_directory`](../permissions/iam.ldap_directory.md) |
| AI | read, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `bind_dn` | string | required,max=512 | none | general | read | The distinguished name of the service account that searches the directory. |
| `bind_password` | string | max=256 | secret | general | none | Kept in a credential now; see Service account password. Deprecated: use credential. |
| `ca` | string | max=16384 | none | general | read | Empty uses the system's. |
| `credential` | Ref[Credential] | - | none | general | read | The credential with the service account's password. |
| `enabled` | bool | - | none | general | read | A disabled directory signs nobody in. |
| `group_attribute` | string | omitempty,max=64 | none | general | read | Empty is memberOf. |
| `group_base` | string | max=512 | none | general | read | For nested groups; empty is the user base. |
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
| `nested_groups` | bool | - | none | general | read | Resolves group membership through nested groups, as Active Directory needs. |
| `order` | int | min=0,max=1000 | none | general | read | Lower is asked first. |
| `start_tls` | bool | - | none | general | read | For an ldap:// URL. |
| `url` | string | required,url,max=512 | none | general | read | Ldaps://dc1.example.com or ldap://... with StartTLS. |
| `user_base` | string | required,max=512 | none | general | read | Where in the directory users are looked up. |
| `user_filter` | string | max=512 | none | general | read | With {user} for the name; empty is the Active Directory filter on sAMAccountName. |

# References

- `credential` (authenticates_with: authenticates with)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
