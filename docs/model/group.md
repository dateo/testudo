---
type: Data Model Kind
title: "Group (group)"
description: "Group is a group of users: given by the model, mapped from an identity provider's group (a claim value), and nested in other groups (ADR I2 in docs/development/design-system/identity); the kind's fields, validation, references and permissions."
tags: [model, configuration, group]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/group"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Group

Group is a group of users: given by the model, mapped from an identity provider's group (a claim value), and nested in other groups (ADR I2 in docs/development/design-system/identity). Its roles apply to its members.

| | |
| --- | --- |
| Kind | `group` |
| API | [`/api/v1/groups`](../api/groups.md) |
| Console | `system/groups` |
| Scopes | global |
| Permission | [`iam.group`](../permissions/iam.group.md) |
| AI | read, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `mappings` | []GroupMapping | max=32,dive | none | general | read | The identity providers' groups whose members are in this group. |
| `mappings.label` | string | max=128 | none | general | read | What the value is called there (an Entra ID group's name). |
| `mappings.source` | string | omitempty,oneof=oidc saml ldap radius tacacs portal | none | general | read | Empty: any identity provider. |
| `mappings.value` | string | required,max=255 | none | general | read | As the provider reports it: a name or an object ID. |
| `member_of` | []Ref[Group] | max=32 | none | general | read | Groups this group is in: its members are theirs too. |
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
| `roles` | []Ref[Role] | max=16 | none | general | read | The roles every member of the group has. |

# References

- `member_of` (member_of: is a member of)
- `roles` (has_role: has role)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
