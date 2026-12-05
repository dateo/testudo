---
type: Data Model Kind
title: "Captive portal (captive_portal)"
description: "CaptivePortal holds the devices on the networks of its zones until their user signs in on its page: with a voucher, an account of a directory, by accepting the terms, or by registering an email address; the kind's fields, validation, references and permissions."
tags: [model, configuration, captive-portal]
status: stable
timestamp: "2026-12-05T17:13:37Z"
resource: "testudo:model/captive_portal"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-05T17:13:37Z }
---

# Captive portal

CaptivePortal holds the devices on the networks of its zones until their user signs in on its page: with a voucher, an account of a directory, by accepting the terms, or by registering an email address. Until then they reach DHCP, DNS, the portal and the walled garden; their web requests are sent…

| | |
| --- | --- |
| Kind | `captive_portal` |
| API | [`/api/v1/captive-portals`](../api/captive-portals.md) |
| Console | `access/portals` |
| Scopes | global, site, node |
| Permission | [`access.captive_portal`](../permissions/access.captive_portal.md) |
| AI | read+propose, risk medium |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `certificate` | Ref[Certificate] | - | none | general | read | The portal's certificate for HTTPS; empty lets the local authority issue one for the host name and the node's addresses in the portal's zones (devices warn until they trust the authority). |
| `directory_groups` | []Ref[Group] | max=16 | none | directory | read | Only members of these groups sign in with an account; empty is every account. |
| `duration` | string | omitempty,duration | none | general | read | How long a sign-in lasts; empty is 8h; a voucher has its own. |
| `enabled` | bool | - | none | general | read | A disabled portal lets nobody in through it and is not served. |
| `garden` | []ObjRef | max=16 | none | general | read | Destinations guests reach before signing in. |
| `hostname` | string | omitempty,hostname_rfc1123 | none | general | read | The portal's name such as portal.example.com: in its certificate and the address single sign-on returns to (needed for sso). A DNS record must point it at the node; empty uses the node's address in the guest zone. |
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
| `methods` | []string | required,min=1,max=4,dive,oneof=vouchers directory sso terms register | none | general | read | Vouchers: codes staff hand out; directory: accounts of the console's users and directories; terms: accepting the terms; register: a code sent to an email address. |
| `onboard` | Ref[WiFiNetwork] | - | none | general | read | The Enterprise Wi-Fi network the portal sets devices up for: after signing in with an account (not a voucher) a person gets a device certificate for it and the settings. |
| `port` | int | omitempty,min=1,max=65535 | none | general | read | Where plain HTTP is caught and sent on to the portal on HTTPS; empty is 8008. |
| `register_domains` | []string | max=32,dive,fqdn_or_wildcard | none | registration | read | Only addresses of these domains register; empty is any. |
| `remediation` | string | max=4096 | none | general | read | Shown to a device in network access quarantine with the reason. Such a device cannot sign in here. |
| `smtp_credential` | Ref[Credential] | - | none | registration | read | The credential with the mail account's password, for sending registration codes. |
| `smtp_from` | string | omitempty,email | none | registration | read | The sender address of registration mails. |
| `smtp_password` | string | max=256 | secret | registration | none | Kept in a credential now; see Mail password. Deprecated: use smtp_credential. |
| `smtp_server` | string | omitempty,hostport | none | registration | read | Host:port that sends the codes (STARTTLS when offered). |
| `smtp_user` | string | max=256 | none | registration | read | The account name for the mail server; empty sends without logging in. |
| `terms` | string | max=16384 | none | general | read | Shown on the page; every guest accepts them when set. |
| `title` | string | max=128 | none | general | read | The heading of the portal's page; empty shows the portal's name. |
| `tls_port` | int | omitempty,min=1,max=65535 | none | general | read | Where the node serves the portal page on HTTPS; empty is the plain-HTTP port plus one (8009). |
| `zones` | []Ref[Zone] | required,min=1,max=16 | none | general | read | The guest networks held at the portal. |

# References

- `certificate` (authenticates_with: authenticates with)
- `directory_groups` (admits: admits members of)
- `garden` (lets_through: lets through to)
- `onboard` (onboards: sets up devices for)
- `smtp_credential` (authenticates_with: authenticates with)
- `zones` (protects: protects)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
