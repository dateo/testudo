---
type: Data Model Kind
title: "Certificate (certificate)"
description: "Certificate is a TLS certificate; the kind's fields, validation, references and permissions."
tags: [model, configuration, certificate]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/certificate"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Certificate

Certificate is a TLS certificate. The private key is not part of the model; KeyRef names the entry in the node's secret store.

| | |
| --- | --- |
| Kind | `certificate` |
| API | [`/api/v1/certificates`](../api/certificates.md) |
| Console | `system/certificates` |
| Scopes | global, site, node |
| Permission | [`pki.certificate`](../permissions/pki.certificate.md) |
| AI | read, risk high |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `acme_ca` | string | omitempty,max=65536 | none | general | read | What that server's own certificate is checked against; empty takes the system's. |
| `acme_directory` | string | omitempty,url,startswith=https://,max=512 | none | general | read | Another ACME server than Let's Encrypt: a company's internal CA (step-ca and the like) or a test server. Its account and keys are kept apart from Let's Encrypt's. |
| `chain_pem` | string | required_if=Source import,max=65536 | none | general | read | The certificate and its intermediates in PEM, for an imported or issued certificate. |
| `challenge` | string | required_if=Source acme,omitempty,oneof=http-01 tls-alpn-01 dns-01 | none | general | read | How Let's Encrypt checks the domains are ours: http-01, tls-alpn-01 or dns-01. |
| `dns_from` | Ref[DynamicDNS] | - | none | general | read | For the DNS-01 challenge: a dynamic DNS entry whose provider (cloudflare, desec, rfc2136 or duckdns) and credential set the challenge's TXT record, in place of a provider code with credentials in the proxy's environment. Its credential reaches the proxy as an environment file the privileged side writes (0600), never in the rendered configuration. |
| `dns_provider` | string | omitempty,objname | none | general | read | Provider code for the DNS-01 challenge; its credentials come from the proxy's environment. A dynamic DNS entry (DNS from) is the way to give them from the model. |
| `domains` | []string | required,min=1,max=100,dive,fqdn_or_wildcard | none | general | read | The names the certificate is for; a wildcard covers one label (*.example.com). |
| `email` | string | required_if=Source acme,omitempty,email | personal | general | read | The account address Let's Encrypt writes to about expiry and problems. |
| `key_ref` | string | omitempty,objname | secret | general | none | The entry of the node's secret store holding the private key; the key itself never enters the model. |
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
| `not_after` | *time.Time | - | none | general | read | When the certificate expires; set from the certificate. |
| `source` | string | required,oneof=acme import internal_ca | none | general | read | Acme: Let's Encrypt obtains and renews it. internal_ca: issued by this appliance's local authority. |
| `staging` | bool | - | none | general | read | For trying a setup out: no rate limits and certificates browsers do not trust. |

# References

- `dns_from` (validates_with: proves its names with)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
