---
type: Data Model Kind
title: "AI model endpoint (ai_endpoint)"
description: "AIEndpoint is a language model the assistant may send questions to: an OpenAI-compatible API on the LAN (local) or at a provider (cloud); the kind's fields, validation, references and permissions."
tags: [model, configuration, ai-endpoint]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/ai_endpoint"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# AI model endpoint

AIEndpoint is a language model the assistant may send questions to: an OpenAI-compatible API on the LAN (local) or at a provider (cloud). Endpoints are the only places the assistant sends data; one that may train on what it is sent is refused.

| | |
| --- | --- |
| Kind | `ai_endpoint` |
| API | [`/api/v1/ai-endpoints`](../api/ai-endpoints.md) |
| Console | `system/ai` |
| Scopes | global, site |
| Permission | [`settings.ai_endpoint`](../permissions/settings.ai_endpoint.md) |
| AI | none, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `context_tokens` | int, count | min=0,max=4000000 | none | general | none | The model's context window in tokens; empty is the size class's default. |
| `credential` | Ref[Credential] | - | none | general | none | A bearer credential when the API asks for a key. |
| `enabled` | bool | - | none | general | none | A disabled endpoint is never asked. |
| `location` | string | required,oneof=local cloud | none | general | none | Where the model runs: local (on your network) or cloud (at a provider). A cloud model never sees personal data or secrets. |
| `may_train` | bool | - | none | general | none | Whether the provider may train on what it is sent; such an endpoint is refused. |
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
| `model` | string | required,max=256 | none | general | none | The model's name as the API knows it. |
| `model_class` | string | required,oneof=small medium large | none | general | none | The model's size class; it sets how many tools and how much context a turn gets. |
| `price_input` | float64 | min=0,max=1000 | none | cost | none | The price of a million input tokens, in the site's budget currency. |
| `price_output` | float64 | min=0,max=1000 | none | cost | none | The price of a million output tokens, in the site's budget currency. |
| `timeout_sec` | int, s | min=0,max=600 | none | general | none | Seconds one request may take; empty is 60. |
| `url` | string | required,url,max=1024 | none | general | none | The API's base URL; Testudo adds /chat/completions. |

# References

- `credential` (authenticates_with: authenticates with)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
