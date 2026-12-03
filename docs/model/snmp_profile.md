---
type: Data Model Kind
title: "SNMP profile (snmp_profile)"
description: "SNMPProfile is a way to ask devices over SNMP: SNMPv3 with a user and its keys (or v2c with a community); the kind's fields, validation, references and permissions."
tags: [model, configuration, snmp-profile]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/snmp_profile"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# SNMP profile

SNMPProfile is a way to ask devices over SNMP: SNMPv3 with a user and its keys (or v2c with a community). Its secrets are credentials.

| | |
| --- | --- |
| Kind | `snmp_profile` |
| API | [`/api/v1/snmp-profiles`](../api/snmp-profiles.md) |
| Console | `discovery/snmp-profiles` |
| Scopes | global |
| Permission | [`discovery.snmp_profile`](../permissions/discovery.snmp_profile.md) |
| AI | read+propose, risk low |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `auth_credential` | Ref[Credential] | - | none | general | read | The credential with the SNMPv3 authentication password. |
| `auth_protocol` | string | omitempty,oneof=SHA SHA-224 SHA-256 SHA-384 SHA-512 | none | general | read | Empty is SHA; MD5 is not offered. |
| `community_credential` | Ref[Credential] | - | none | general | read | The credential with the SNMPv2c community. |
| `context` | string | max=64 | none | general | read | The SNMPv3 context polled; empty is the default context. |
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
| `port` | int | omitempty,min=1,max=65535 | none | general | read | Empty is 161. |
| `priv_credential` | Ref[Credential] | - | none | general | read | The credential with the SNMPv3 privacy password. |
| `priv_protocol` | string | omitempty,oneof=AES AES-192 AES-256 AES-192-C AES-256-C | none | general | read | Empty is AES; -C is the key extension Cisco uses; DES is not offered. |
| `retries` | int, count | min=0,max=5 | none | general | read | Empty is 1. |
| `security_level` | string | omitempty,oneof=authPriv authNoPriv | none | general | read | Empty is authPriv. |
| `snmp_version` | string | required,oneof=v3 v2c | none | general | read | V3 with authentication and privacy; v2c only for gear that knows nothing else. |
| `timeout` | string | omitempty,duration | none | general | read | Per request; empty is 2s. |
| `username` | string | required_if=SNMPVersion v3,max=64 | none | general | read | The SNMPv3 user devices are polled as. |

# References

- `auth_credential` (authenticates_with: authenticates with)
- `community_credential` (authenticates_with: authenticates with)
- `priv_credential` (authenticates_with: authenticates with)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
