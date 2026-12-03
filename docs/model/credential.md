---
type: Data Model Kind
title: "Credential (credential)"
description: "Credential is a reusable, write-only secret; the kind's fields, validation, references and permissions."
tags: [model, configuration, credential]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/credential"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Credential

Credential is a reusable, write-only secret.

| | |
| --- | --- |
| Kind | `credential` |
| API | [`/api/v1/credentials`](../api/credentials.md) |
| Console | `objects/credentials` |
| Scopes | global, site, node |
| Permission | [`objects.credential`](../permissions/objects.credential.md) |
| Actions | `credential.use`, `credential.test` |
| AI | none, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `certificate` | Ref[Certificate] | - | none | general | read | The client certificate presented with the credential (mutual TLS). |
| `client_id` | string | required_if=Type oauth2_client,omitempty,max=256 | none | general | read | The OAuth2 client ID; the client secret is the credential's value. |
| `expires` | string | omitempty,datetime=2006-01-02 | none | general | read | The last day it works; Testudo warns two weeks ahead. |
| `header` | string | required_if=Type header,omitempty,max=64 | none | general | read | The header the value goes in such as X-API-Key. |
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
| `param` | string | required_if=Type query,omitempty,max=64 | none | general | read | The parameter the value goes in such as key. |
| `scopes` | []string | max=16,dive,max=128 | none | general | read | The OAuth2 scopes asked for with the token; empty asks for none. |
| `set_at` | time.Time | - | none | general | read | When the value was last set; set by the server. |
| `set_by` | string | max=128 | none | general | read | Who last set the value; set by the server. |
| `token_url` | string | required_if=Type oauth2_client,omitempty,url | none | general | read | The OAuth2 token endpoint the client credentials are exchanged at. |
| `type` | string | required,oneof=bearer header query basic oauth2_client mtls password psk | none | general | read | Type says how the value is presented: bearer (Authorization: Bearer), header (in Header), query (as the parameter Param), basic (Username and the value as password), oauth2_client (client ID and the value as client secret at TokenURL), mtls (Certificate; no value), password and psk (the value as it… |
| `username` | string | required_if=Type basic,omitempty,max=128 | none | general | read | The account name sent with the password (basic credentials). |
| `value_set` | bool | - | none | general | read | Whether the node's secret store holds a value for the credential; the value itself is never shown. |

# References

- `certificate` (signs_with: uses certificate)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
