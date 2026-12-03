---
type: Data Model Kind
title: "Sign-in settings (sign_in_settings)"
description: "SignInSettings are how the console's sign-in works everywhere: whether everyone needs a second factor, and for which identity sources Testudo asks for its own one-time code; the kind's fields, validation, references and permissions."
tags: [model, configuration, sign-in-settings]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/sign_in_settings"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Sign-in settings

SignInSettings are how the console's sign-in works everywhere: whether everyone needs a second factor, and for which identity sources Testudo asks for its own one-time code. There is at most one, global. A role can require a second factor of its members as well.

| | |
| --- | --- |
| Kind | `sign_in_settings` |
| API | [`/api/v1/sign-in-settings`](../api/sign-in-settings.md) |
| Console | `system/settings` |
| Scopes | global |
| Permission | [`iam.sign_in_settings`](../permissions/iam.sign_in_settings.md) |
| AI | read+propose, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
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
| `mfa_sources` | []string | max=7,dive,oneof=local host ldap radius tacacs oidc saml | none | general | read | The identity sources whose users Testudo asks for its own one-time code when the switch or one of their roles requires a second factor; empty is local users only. A source that is left out is trusted to ask for a second factor itself, such as an identity provider with MFA. |
| `require_mfa` | bool | - | none | general | read | Every user of the sources in MFA sources signs in with a one-time code from an authenticator app, whatever their roles; a role can require it of its members alone. Who has none yet gets a session that can only set one up. Sessions that are open keep going; it applies from the next sign-in. |

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
