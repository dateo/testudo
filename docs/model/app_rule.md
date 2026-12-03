---
type: Data Model Kind
title: "Application rule (app_rule)"
description: "AppRule accepts or drops connections by what the IPS recognises on them: the application and the server name the client asks for (TLS and QUIC server names, HTTP hosts); the kind's fields, validation, references and permissions."
tags: [model, configuration, app-rule]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/app_rule"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Application rule

AppRule accepts or drops connections by what the IPS recognises on them: the application and the server name the client asks for (TLS and QUIC server names, HTTP hosts). It runs on the nodes whose IPS inspects the traffic inline.

| | |
| --- | --- |
| Kind | `app_rule` |
| API | [`/api/v1/app-rules`](../api/app-rules.md) |
| Console | `firewall/apps` |
| Scopes | global, site, node |
| Permission | [`firewall.app_rule`](../permissions/firewall.app_rule.md) |
| AI | read+propose, risk low |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `action` | string | required,oneof=accept drop | none | general | read | Accept wins over drop and the connection skips the other IPS rules. |
| `applications` | []string | max=32,dive,oneof=http http2 tls quic ssh dns ftp tftp smtp imap smb dcerpc nfs ntp ike krb5 dhcp snmp sip rfb rdp telnet mqtt bittorrent-dht | none | general | read | Empty is any application the server names are seen in. |
| `destination` | []ObjRef | max=64 | none | match | read | Aliases of addresses: hosts and networks and URL tables and intel and users; empty is any. |
| `destination_nets` | []string | max=64,dive,cidr_or_ip | none | match | read | Destination addresses and networks the rule is limited to; empty matches any. |
| `enabled` | bool | - | none | general | read | A disabled rule is kept but not applied. |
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
| `server_names` | []string | max=256,dive,fqdn_or_wildcard | none | general | read | Example.com matches it and its subdomains; *.example.com only the subdomains; looked for in TLS and QUIC server names and HTTP hosts. |
| `source` | []ObjRef | max=64 | none | match | read | Aliases of addresses: hosts and networks and URL tables and intel and users; empty is any. |
| `source_nets` | []string | max=64,dive,cidr_or_ip | none | match | read | Source addresses and networks the rule is limited to; empty matches any. |

# References

- `destination` (matches_to: matches traffic to)
- `source` (matches_from: matches traffic from)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
