---
type: Data Model Kind
title: "SPIFFE settings (spiffe_settings)"
description: "SPIFFESettings are how the cluster issues SPIFFE identities: whether it does, the name of its trust domain and the lifetimes SPIRE issues with; the kind's fields, validation, references and permissions."
tags: [model, configuration, spiffe-settings]
status: stable
timestamp: "2026-12-19T11:09:19Z"
resource: "testudo:model/spiffe_settings"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-19T11:09:19Z }
---

# SPIFFE settings

SPIFFESettings are how the cluster issues SPIFFE identities: whether it does, the name of its trust domain and the lifetimes SPIRE issues with. There is at most one, global. SPIFFE stays off until it is enabled.

| | |
| --- | --- |
| Kind | `spiffe_settings` |
| API | [`/api/v1/spiffe-settings`](../api/spiffe-settings.md) |
| Console | `system/settings` |
| Scopes | global |
| Permission | [`iam.spiffe_settings`](../permissions/iam.spiffe_settings.md) |
| AI | read+propose, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `agent_ttl` | string | omitempty,duration | none | general | read | How long a SPIRE agent's own SVID lasts, such as 24h; empty is 24h. |
| `ca_ttl` | string | omitempty,duration | none | general | read | How long the SPIRE server's signing certificate lasts, such as 168h; empty is 168h (7 days). SPIRE guarantees no SVID, the agents' own included, a lifetime longer than a sixth of it, and never more than 7 days. |
| `component_svid_ttl` | string | omitempty,duration | none | general | read | How long the X.509-SVIDs of Testudo's own components (the engine, the proxy) last, such as 12h; empty is 12h. |
| `enabled` | bool | - | none | general | read | Starts the SPIRE agent on every node and the SPIRE server on the cluster's leader, so Testudo's components and registered workloads get SPIFFE identities. Off by default. |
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
| `poc_allow` | string | omitempty,max=2048 | none | general | read | The one SPIFFE ID, of this trust domain, that the proof of concept's mTLS listener (127.0.0.1:8444) lets in; empty lets none in. |
| `trust_domain` | string | omitempty,max=255 | none | general | read | The cluster's SPIFFE trust domain, a DNS name the organisation controls such as fw.example.com: lowercase letters, digits, dots, dashes and underscores. Empty is <the UUID of these settings>.testudo.invalid, a name of this cluster alone that federation partners cannot use. Changing it means a new trust domain: every identity is issued again. |
| `x509_svid_ttl` | string | omitempty,duration | none | general | read | How long a workload's X.509-SVID lasts, such as 1h; empty is 1h. Shorter limits what a stolen key is worth, longer keeps workloads working through a longer loss of the cluster's quorum. |

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
