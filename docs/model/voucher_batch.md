---
type: Data Model Kind
title: "Guest vouchers (voucher_batch)"
description: "VoucherBatch is a set of voucher codes for a captive portal, made from a key the cluster keeps: the console shows them for printing; the kind's fields, validation, references and permissions."
tags: [model, configuration, voucher-batch]
status: stable
timestamp: "2026-12-10T12:40:40Z"
resource: "testudo:model/voucher_batch"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-10T12:40:40Z }
---

# Guest vouchers

VoucherBatch is a set of voucher codes for a captive portal, made from a key the cluster keeps: the console shows them for printing. A code is good for its duration from its first use, on up to Devices devices at a time.

| | |
| --- | --- |
| Kind | `voucher_batch` |
| API | [`/api/v1/voucher-batches`](../api/voucher-batches.md) |
| Console | `access/vouchers` |
| Scopes | global, site |
| Permission | [`access.voucher_batch`](../permissions/access.voucher_batch.md) |
| Actions | `export` |
| AI | read+propose, risk low |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `count` | int | required,min=1,max=1000 | none | general | read | How many codes the batch makes. |
| `devices` | int, count | omitempty,min=1,max=16 | none | general | read | Empty is 1. |
| `duration` | string | required,duration | none | general | read | How long a code lasts from its first use such as 24h. |
| `enabled` | bool | - | none | general | read | A disabled batch's codes let nobody in. |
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
| `portal` | Ref[CaptivePortal] | required | none | general | read | The captive portal the codes are for. |
| `valid_until` | string | omitempty,datetime=2006-01-02 | none | general | read | The last day a code can be first used such as 2027-06-30; empty is no end. |

# References

- `portal` (belongs_to: belongs to)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
