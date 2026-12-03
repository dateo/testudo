---
type: Data Model Kind
title: "Certificate authority (certificate_authority)"
description: "CertificateAuthority is an authority whose certificates are trusted: one of Testudo's own (internal/pki) or an existing PKI's (R11); the kind's fields, validation, references and permissions."
tags: [model, configuration, certificate-authority]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/certificate_authority"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Certificate authority

CertificateAuthority is an authority whose certificates are trusted: one of Testudo's own (internal/pki) or an existing PKI's (R11).

| | |
| --- | --- |
| Kind | `certificate_authority` |
| API | [`/api/v1/certificate-authorities`](../api/certificate-authorities.md) |
| Console | `system/authorities` |
| Scopes | global |
| Permission | [`pki.certificate_authority`](../permissions/pki.certificate_authority.md) |
| AI | read+propose, risk low |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `authority` | string | omitempty,objname | none | general | read | Testudo: the name of the internal/pki authority ("nac"). |
| `chain_pem` | string | max=65536 | none | general | read | External: the chain, root last. |
| `crl_every` | string | omitempty,duration | none | revocation | read | At most this long; sooner when the CRL says so. Empty is 1h. |
| `crl_urls` | []string | max=8,dive,url | none | revocation | read | Revocation. |
| `est_credential` | Ref[Credential] | - | none | enrolment | read | The credential clients log in to the EST enrolment with; empty turns EST off. |
| `est_url` | string | omitempty,url,startswith=https:// | none | enrolment | read | Enrolment through this authority's EST service (proxy, R11). |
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
| `ocsp` | bool | - | none | revocation | read | Answers OCSP requests about the certificates this authority issued. |
| `ocsp_url` | string | omitempty,url | none | revocation | read | Empty: the address in its certificates; none: OCSP is not asked. |
| `source` | string | required,oneof=testudo external | none | general | read | Testudo: one of this appliance's authorities. external: an existing PKI such as AD CS. |

# References

- `est_credential` (authenticates_with: authenticates with)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
