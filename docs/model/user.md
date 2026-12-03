---
type: Data Model Kind
title: "User (user)"
description: "User is an identity known to the appliance; the kind's fields, validation, references and permissions."
tags: [model, configuration, user]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/user"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# User

User is an identity known to the appliance. Credentials are not stored here: local accounts authenticate through the host, others through OIDC.

| | |
| --- | --- |
| Kind | `user` |
| API | [`/api/v1/users`](../api/users.md) |
| Console | `system/users` |
| Scopes | global |
| Permission | [`iam.user`](../permissions/iam.user.md) |
| AI | read, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `disabled` | bool | - | none | general | read | A disabled user cannot sign in; their sessions end. |
| `email` | string | omitempty,email | personal | general | read | The user's mail address, for notifications. |
| `groups` | []Ref[Group] | max=64 | none | general | read | The groups the user is a member of. |
| `last_sign_in` | *time.Time | - | personal | general | read | When the user last signed in; set by the server. |
| `mapped_at` | *time.Time | - | none | general | read | When the identity provider's groups were last mapped onto the user; set by the server. |
| `mapped_groups` | []Ref[Group] | max=128 | none | general | read | MappedGroups are the groups the user's last sign-in mapped from its claims (ADR I2), replaced at every sign-in; MappedAt is when. |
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
| `remote` | bool | - | none | general | read | Remote marks a user a single sign-on wrote at their first sign-in (ADR I1 in docs/development/design-system/identity): rules and access policies can name them before they are online; without a role they get no console. |
| `roles` | []Ref[Role] | max=16 | none | general | read | The roles the user has directly, besides those of their groups. |
| `source` | string | required,oneof=local host oidc ldap radius tacacs saml | none | general | read | Local: a password (and code) kept by Testudo on every member; host: the host's PAM stack; oidc and saml: the identity provider; ldap and radius and tacacs: a directory. |
| `subject` | string | max=255 | personal | general | read | The user's subject at the OIDC provider; set at the first sign-in. |
| `username` | string | required,objname | personal | general | read | The name the user signs in with. |

# References

- `groups` (member_of: is a member of)
- `mapped_groups` (member_of: is a member of)
- `roles` (has_role: has role)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
