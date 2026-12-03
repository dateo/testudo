---
type: Data Model Kind
title: "Network access policy (nac_policy)"
description: "NACPolicy is one rule of network access: first match wins; the kind's fields, validation, references and permissions."
tags: [model, configuration, nac-policy]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/nac_policy"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Network access policy

NACPolicy is one rule of network access: first match wins.

| | |
| --- | --- |
| Kind | `nac_policy` |
| API | [`/api/v1/nac-policies`](../api/nac-policies.md) |
| Console | `nac/policies` |
| Scopes | global, site, node |
| Permission | [`nac.nac_policy`](../permissions/nac.nac_policy.md) |
| Actions | `nac.reauthenticate`, `nac.quarantine` |
| AI | read+propose, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `enabled` | bool | - | none | general | read,propose | A disabled policy matches nothing. |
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
| `result` | string | required,oneof=role reject registration quarantine | none | general | read,propose | What a match does: give a role, reject, send to registration or to quarantine. |
| `role` | Ref[NACRole] | - | none | general | read,propose | The role a match gives (with result role). |
| `sequence` | int | min=0,max=1000000 | none | general | read,propose | Where the policy stands; the lowest number is checked first and the first match decides. |
| `when` | NACCondition | - | none | general | read,propose | The conditions an authentication must meet; empty conditions match everything. |
| `when.cert_name` | string | max=128 | none | general | read | Subject CN or a SAN (UPN or DNS name); * matches any run of characters. |
| `when.cert_template` | string | max=128 | none | general | read | The Microsoft template OID or name. |
| `when.clients` | []Ref[RADIUSClient] | max=64 | none | general | read | Matches authentications through these switches or access points; empty matches any. |
| `when.device_kinds` | []Ref[DeviceClass] | max=16 | none | general | read,propose | Matches endpoints of these device kinds; empty matches any. |
| `when.endpoint_state` | string | omitempty,oneof=quarantined registered unknown | none | general | read | Matches endpoints that are quarantined, registered or unknown; empty matches any. |
| `when.groups` | []Ref[Group] | max=64 | none | general | read,propose | Matches users in these groups; empty matches any. |
| `when.hosts` | []ObjRef | max=64 | none | general | read,propose | Matches endpoints that are these hosts or in these host groups; empty matches any. |
| `when.issuers` | []Ref[CertificateAuthority] | max=16 | none | general | read | Matches client certificates issued by these authorities; empty matches any. |
| `when.methods` | []string | max=4,dive,oneof=eap-tls mab peap ttls | none | general | read,propose | Matches these authentication methods (eap-tls, mab, peap, ttls); empty matches any. |
| `when.ouis` | []string | max=64,dive,min=8,max=8 | none | general | read,propose | Such as 00:1b:4f. |
| `when.ports` | string | max=256 | none | general | read | Matches these switch ports, by name; empty matches any. |
| `when.schedule` | string | max=64 | none | general | read | Such as Mon-Fri 07:00-19:00. |
| `when.sites` | []Ref[Site] | max=16 | none | general | read | Matches authentications at these sites; empty matches any. |
| `when.ssids` | []string | max=16,dive,max=32 | none | general | read,propose | Matches these Wi-Fi networks; empty matches any. |
| `when.users` | []Ref[User] | max=64 | none | general | read | Matches these users; empty matches any. |

# References

- `role` (assigns: gives the role)
- `when.clients` (matches_device: matches)
- `when.device_kinds` (matches_device: matches)
- `when.groups` (matches_device: matches)
- `when.hosts` (matches_device: matches)
- `when.issuers` (matches_device: matches)
- `when.sites` (matches_device: matches)
- `when.users` (matches_device: matches)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
