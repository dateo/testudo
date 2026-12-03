---
type: Data Model Kind
title: "OIDC provider (oidc_provider)"
description: "OIDCProvider is the identity provider people log in through; the kind's fields, validation, references and permissions."
tags: [model, configuration, oidc-provider]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/oidc_provider"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# OIDC provider

OIDCProvider is the identity provider people log in through. The client secret is not part of the model; ClientSecretRef names its entry in the node's secret store.

| | |
| --- | --- |
| Kind | `oidc_provider` |
| API | [`/api/v1/oidc-providers`](../api/oidc-providers.md) |
| Console | `system/oidc` |
| Scopes | global |
| Permission | [`iam.oidc_provider`](../permissions/iam.oidc_provider.md) |
| AI | read, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `client_id` | string | required,max=255 | none | general | read | The client ID registered for Testudo at the identity provider. |
| `client_secret_ref` | string | omitempty,objname | secret | general | none | Empty for a public client; PKCE is always used. |
| `enabled` | bool | - | none | general | read | A disabled provider signs nobody in. |
| `groups_claim` | string | max=64 | none | general | read | Default groups; its values are matched against the claim value of groups. |
| `issuer` | string | required,url | none | general | read | The provider's issuer; its discovery document is read from there. |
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
| `redirect_url` | string | required,url | none | general | read | This console's public address followed by /auth/oidc/callback. |
| `scopes` | []string | max=16,dive,min=1,max=64 | none | general | read | Openid profile and email are always requested. |
| `signing_algs` | []string | max=8,dive,oneof=RS256 RS384 RS512 ES256 ES384 ES512 PS256 PS384 PS512 EdDSA | none | general | read | Default RS256 and ES256. |
| `username_claim` | string | max=64 | none | general | read | Default preferred_username. |

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
