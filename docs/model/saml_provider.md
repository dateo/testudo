---
type: Data Model Kind
title: "SAML identity provider (saml_provider)"
description: "SAMLProvider is a SAML 2.0 identity provider the console's login page offers (Entra ID, AD FS, Keycloak, Okta...); the kind's fields, validation, references and permissions."
tags: [model, configuration, saml-provider]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/saml_provider"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# SAML identity provider

SAMLProvider is a SAML 2.0 identity provider the console's login page offers (Entra ID, AD FS, Keycloak, Okta...). Its metadata is kept in the model, so a login fetches nothing; the groups its answer lists map to the model's groups by their claim value.

| | |
| --- | --- |
| Kind | `saml_provider` |
| API | [`/api/v1/saml-providers`](../api/saml-providers.md) |
| Console | `system/saml` |
| Scopes | global |
| Permission | [`iam.saml_provider`](../permissions/iam.saml_provider.md) |
| AI | read, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `certificate` | Ref[Certificate] | - | none | general | read | Its key signs requests and decrypts assertions; empty sends requests unsigned. |
| `console_url` | string | required,url,max=512 | none | general | read | This console's public address; the provider posts to it under /auth/saml/acs and reads its metadata at /auth/saml/metadata. |
| `enabled` | bool | - | none | general | read | A disabled provider signs nobody in. |
| `entity_id` | string | max=512 | none | general | read | How the provider knows the console; empty is the metadata address. |
| `groups_attribute` | string | max=256 | none | general | read | Empty looks for groups and memberOf and the Entra ID groups claim. |
| `idp_metadata` | string | required_without=IdPMetadataURL,max=262144 | none | general | read | Or fetch it from an address below. |
| `idp_metadata_signer` | string | required_with=IdPMetadataURL,max=16384 | none | general | read | The certificate the provider or the federation signs its metadata with. |
| `idp_metadata_url` | string | omitempty,url,max=1024 | none | general | read | Fetched daily and kept on the node; taken only signed by the certificate below. |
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
| `username_attribute` | string | max=256 | none | general | read | Empty uses the subject's NameID. |

# References

- `certificate` (signs_with: uses certificate)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
