---
type: Data Model Kind
title: "Default data (data_defaults)"
description: "DataDefaults is the ledger of the default data sources (ADR 0016): the mode chosen at the first start, and every default ever offered, so a source the operator deleted or switched off is not made again and a default new in a later release is offered, not added; the kind's fields, validation, references and permissions."
tags: [model, configuration, data-defaults]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/data_defaults"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Default data

DataDefaults is the ledger of the default data sources (ADR 0016): the mode chosen at the first start, and every default ever offered, so a source the operator deleted or switched off is not made again and a default new in a later release is offered, not added. One per model, kept by the engine.

| | |
| --- | --- |
| Kind | `data_defaults` |
| API | [`/api/v1/data-defaults`](../api/data-defaults.md) |
| Console | `system/settings` |
| Scopes | global |
| Permission | [`settings.data_defaults`](../permissions/settings.data_defaults.md) |
| AI | read+propose, risk low |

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
| `mode` | string | required,oneof=all reference none | none | general | read | All: reference data and threat lists; reference: countries and networks and services; none: nothing is fetched by default. |
| `offered` | []DefaultOffer | max=512,dive | none | general | read | The defaults made or offered so far and the release that did. |
| `offered.made` | bool | - | none | general | read | Made says it was created; false: it was only offered. |
| `offered.name` | string | required,max=64 | none | general | read | The data source a default offers. |
| `offered.release` | string | max=64 | none | general | read | The release of the default data offered. |

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
