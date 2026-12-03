---
type: Data Model Kind
title: "Intelligence source (intel_source)"
description: "IntelSource is a source of network intelligence: a country or AS database, a provider's list of its service ranges, or a threat list; the kind's fields, validation, references and permissions."
tags: [model, configuration, intel-source]
status: stable
timestamp: "2026-12-02T19:25:55Z"
resource: "testudo:model/intel_source"
sources:
  - id: model
    resource: "https://github.com/dateo/testudo/blob/main/internal/model"
  - id: schema
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json"
generated: { by: process:docgen, at: 2026-12-02T19:25:55Z }
---

# Intelligence source

IntelSource is a source of network intelligence: a country or AS database, a provider's list of its service ranges, or a threat list. Its importer turns the download into the one record format every consumer reads; the records are kept on the node and fetched again at the source's pace, never per…

| | |
| --- | --- |
| Kind | `intel_source` |
| API | [`/api/v1/intel-sources`](../api/intel-sources.md) |
| Console | `firewall/intel` |
| Scopes | global |
| Permission | [`firewall.intel_source`](../permissions/firewall.intel_source.md) |
| Actions | `export` |
| AI | read+propose, risk low |

# Schema

| Field | Type | Validation | Sensitivity | Field group | AI | Meaning |
| --- | --- | --- | --- | --- | --- | --- |
| `category` | string | omitempty,oneof=c2 malware phishing botnet attacker scanner spam tor anonymizer cryptomining ads tracking adult gambling other | none | general | read | For a threat list: what its entries are. |
| `category_column` | int, count | min=0,max=64 | none | format | read | The column of a CSV source holding each entry's category; 0 means none. |
| `confidence` | int, count | min=0,max=100 | none | general | read | 1 to 100: how sure the list is of its entries. |
| `credential` | Ref[Credential] | - | none | general | read | The key or token the source asks for; it goes into {token} in the URL or as the credential's type says. |
| `delimiter` | string | omitempty,oneof=comma semicolon tab pipe | none | format | read | Csv: empty is a comma. |
| `enabled` | bool | - | none | general | read | A disabled source is not fetched and matches nothing. |
| `entries` | []string | max=4096,dive,min=1,max=2048 | none | general | read | For local: one address or network or domain or URL each. |
| `importer` | string | required,oneof=lines csv json stix21 addresses domains urls urlhaus-csv urlhaus-csv-hosts feodo-json peeringdb-net spamhaus-drop dbip-country-csv dbip-asn-csv iptoasn mmdb aws gcp azure m365 github fastly | none | general | read | Lines csv json and stix21 read any feed as the fields under Format say; the others are one provider's format. |
| `json_path` | string | max=256 | none | format | read | Json: dotted names to the values such as data.ip; empty: the document is a list of values. |
| `license` | string | max=256 | none | general | read | The terms the data comes under. |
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
| `priority` | int | min=0,max=1000 | none | general | read | Where sources disagree on a country or an AS the lower wins. |
| `refresh` | string | omitempty,duration | none | general | read | Empty is the format's own pace; sources are never asked more often than the format allows. |
| `service` | string | max=128 | none | general | read | For a list of a service's ranges: its name such as cloudflare. |
| `skip_header` | bool | - | none | format | read | The first row of a CSV source names the columns and is not an entry. |
| `tags_column` | int, count | min=0,max=64 | none | format | read | The column of a CSV source holding each entry's tags; 0 means none. |
| `token` | string | max=512 | secret | general | none | Kept in a credential now; see Credential. Deprecated: use credential. |
| `transport` | string | omitempty,oneof=https upload local | none | general | read | Https (empty): fetched from the URL; upload: a file sent to the source; local: the entries below. |
| `url` | string | omitempty,url,max=1024 | none | general | read | {token} stands for the token and {yyyy} and {mm} for the month; needed when it is fetched. |
| `value_column` | int, count | min=0,max=64 | none | format | read | Csv: the column of the value counting from 1; empty is the first. |
| `value_type` | string | omitempty,oneof=net domain url | none | format | read | How a generic format (lines, csv, json, stix21) reads the feed. |

# References

- `credential` (authenticates_with: authenticates with)

# Citations

- `model`: [internal/model](https://github.com/dateo/testudo/blob/main/internal/model)
- `schema`: [internal/model/schema/openapi.json](https://github.com/dateo/testudo/blob/main/internal/model/schema/openapi.json)
