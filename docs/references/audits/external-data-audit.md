---
type: Reference
title: "External data objects: audit"
description: "Scope: every piece of data Testudo takes from outside and lets operators assign or read: threat lists, countries, regions, networks (AS), cloud and service ranges, DNS categories, IPS rule sources, URL tables, and the compiled-in…"
status: deprecated
tags: [moved]
timestamp: "2026-11-26T14:17:52Z"
generated: { by: docs-agent/1, at: 2026-11-26T14:17:52Z }
---

# External data objects: audit

Status: audit, 2026-11-26, at commit `173c9ca` (branch `feat/r14-audit`).
No code was changed. Line references are to that commit.

Scope: every piece of data Testudo takes from outside and lets operators
assign or read: threat lists, countries, regions, networks (AS), cloud and
service ranges, DNS categories, IPS rule sources, URL tables, and the
compiled-in registries. The target is the catalogue, history, enrichment,
usage and lookup described in the brief and drawn in
[Ext-ThreatList](../../development/design-system/external-data/Ext-ThreatList.dc.html), [Ext-Country](../../development/design-system/external-data/Ext-Country.dc.html),
[Ext-Lookup](../../development/design-system/external-data/Ext-Lookup.dc.html) and [Ext-PickerPreview](../../development/design-system/external-data/Ext-PickerPreview.dc.html).

## Summary

* There is **one store for external data** (`internal/intel`) behind one
  model kind (`intel_source`), with 25 catalogue presets and 21 parsers.
  Every record is reduced to `{type, value, cc, asn, org, svc, rg, cat,
  conf, tags}` (`internal/intel/record.go:58-74`). Everything else the
  upstream file says (malware family, first listed, SBL reference's RIR,
  publish date, M365 category and ports, URLhaus threat and date) is
  dropped at import.
* Beside it run **three older paths**: the MaxMind integration configured
  in `settings.json` (`internal/integrations/maxmind`), the alias feed for
  `url_table` and `geoip` aliases (`internal/aliasfeed`), and the IPS rule
  store (`internal/ips/sources.go`). They have their own status shapes,
  guards and refresh logic.
* **Catalogue metadata** lives only in Go (`internal/intel/catalog.go`):
  name, URL, licence as free text, homepage, a rough download size, a
  default category and confidence. No description, publisher, attribution
  text, content type, false-positive behaviour or per-source update policy.
  The model object copies only `license`.
* **No history.** Each source keeps one status file and one records file.
  The last good version is kept when a new one fails the size guard, but the
  rejected version, its size and its reason survive only as the current
  `error` string, overwritten on the next attempt.
* **Enrichment** is one call, `Index.Lookup(addr)`, answering country, AS,
  organisation, services, region and threats, in about 1 microsecond with the
  three default reference sources loaded. It does not say which source
  answered the country or AS, which prefix matched, or which lists do not
  contain the address. Flows carry country, AS, organisation, the first
  service and the first threat; the firewall log carries both countries;
  nothing else in the traffic views is enriched.
* **Usage** of external data is invisible to the reference index: alias
  entries (`country:DE`, `source:feodo-tracker`, `category:c2`), rule
  locations (countries, AS numbers), DNS block categories and IPS threat
  categories are strings, not references. `intel_source` has no inbound
  references at all. **Matches are not counted per object**; the Lists
  overview says so ("Matches per list are not counted yet.",
  `internal/web/overview_areas.go:31`).
* **No picker previews.** Pickers show a name and the first two alias
  entries; country chips show the name from the browser; AS chips show the
  number only; category multi-selects show the word only.
* **Lookup** exists as `GET /api/v1/intel/lookup?q=` and a small form on the
  Intelligence sources list page. It answers what the index says and links
  to flows and logs filtered by the address.
* **Footprint**: the range index costs 16 bytes per IPv4 range and 56 bytes
  per IPv6 range plus about 120 bytes per distinct attribute set. A
  synthetic load shaped like the three default reference sources (2.2 M
  ranges, 155 k distinct attribute sets) held 96 MiB and answered a lookup
  in 0.9 to 1.1 microseconds (section 7). The three sources each cover the
  whole address space, so most of that is the same space held three times.

## 1. Sources today

### 1.1 Where data comes in

| Path | Model | Fetched by | Stored | Format in store | Schedule | Guard |
| --- | --- | --- | --- | --- | --- | --- |
| Intel store | `intel_source` (`internal/model/entities.go:1389-1416`), global scope | `internal/intel/store.go:212-273` (`syncOne`), driven by `internal/engine/intel.go:274-329` (every minute and on model change); each download a job (`intel.go:100-115`); cluster members copy the leader's file (`intel.go:118-127`, `internal/cluster/manager.go:905`) | `<storage>/intel/<id>/records.jsonl.gz` and `status.json` (`store.go:151`, `store.go:165-172`); uploads under `uploads/`, last five (`store.go:481`, `store.go:529-533`) | gzipped JSON lines of `Record` | importer default and minimum (`internal/intel/formats.go:21-142`, `urlhaus.go:23-30`, `generic.go:79-93`); `refresh` per source; backoff doubling up to the refresh (`store.go:256-263`) | empty after non-empty refused; under half or over four times the last good refused when the last had 1000 or more records (`store.go:444-457`) |
| MaxMind integration | none: `settings.json` fields `maxmind_*` (`internal/config/settings.go:126-132`) | `internal/integrations/maxmind/updater.go`, started in `internal/engine/maxmind.go:96-127` | `.mmdb` files in `maxmind_db_dir`; per-address results in SQLite `geoip_cache` (`internal/storage/geoip.go`) and a 16 384-entry map dropped whole when full (`internal/integrations/maxmind/maxmind.go:320-333`) | MaxMind DB | `maxmind_refresh_hours`, default 7 days | none |
| Alias feed | `alias` of type `url_table` or `geoip` (`internal/model/entities.go:176-183`) | `internal/aliasfeed/feed.go:129-184`; `geoip` read from the MaxMind country DB (`feed.go:248-296`) and skipped when the intel store has a country source (`internal/engine/confcore.go:142`) | `<storage>/.../alias-cache.json` (`internal/engine/confcore.go:135`) | element strings | URL table: alias `refresh`, default 1 h, minimum 1 min; geoip 24 h (`feed.go:32-38`) | 16 MiB and 500 000 entries per list (`feed.go:32-33`); a failed fetch keeps the previous elements (`feed.go:151-156`) |
| IPS rule store | `ips_rule_source` (`internal/model/entities.go:1457-1465`) | `internal/ips/sources.go:134-317`; members copy the leader's file (`internal/engine/ips.go:55`, `internal/cluster/manager.go:908`) | `<dir>/<id>/source.rules` (`sources.go:98`) | normalised `.rules` | default 24 h, minimum 1 h (`sources.go:50-53`) | refused when under a tenth of the last (1000 or more rules) (`sources.go:256-258`) |
| IANA service registry | compiled in | `go generate` (`internal/services/services.go:10`, `internal/services/ianagen/main.go:72`) | embedded `internal/services/iana.tsv.gz` (126 kB), header names source, date read and terms | TSV | per release | n/a |
| IEEE OUI vendors | compiled in | dependency `github.com/endobit/oui v0.7.0` (`go.mod:13`), overrides in `internal/discovery/vendor.go:27` | in the binary | Go map | per release | n/a |
| Built-in regions | `geo_region` written on first start (`internal/model/regions.go:11-28`, `internal/engine/defaults.go:114-115`) | curated in code | model | country lists | per release | n/a |

### 1.2 Sources: what each provides and what the catalogue would miss

"Provides" is what Testudo keeps per record after import. "Missing" lists
catalogue fields and per-entry attributes from the brief that Testudo does
not keep today; *upstream has* marks what the provider's file carries and
the importer drops (taken from the parser code where it names the fields,
otherwise from the provider's published format, to be re-checked before
building).

| Source (catalogue name, importer) | Kind | Provides | Missing for catalogue | Licence / attribution (as recorded) |
| --- | --- | --- | --- | --- |
| `dbip-country-lite`, `dbip-country-csv` (`catalog.go:58`, `formats.go:96-100`) | geo | IPv4 and IPv6 ranges, country | description, publisher, release month of the file, accuracy level, ranges per country, history of moves | "CC BY 4.0 (attribution: IP Geolocation by DB-IP)"; attribution required where the data is shown, shown nowhere next to the data |
| `dbip-asn-lite`, `dbip-asn-csv` (`catalog.go:60`, `formats.go:101-108`) | asn | ranges, AS number, organisation | description, network kind, AS country, ranges and size per AS | same as above |
| `iptoasn` (`catalog.go:62`, `formats.go:109-128`) | asn | ranges, AS number, country of the AS, AS description as organisation | network kind, owner beyond the AS description | "PDDL v1.0 (public domain)" |
| `geolite2-country`, `geolite2-asn`, `ipinfo-lite`, `mmdb` (`catalog.go:64-74`, `formats.go:211-252`) | geo (also asn) | country (else registered country), AS number and organisation | city, continent, IPinfo `as_domain` (upstream has, per provider format); file build date (MaxMind DB metadata, not read) | GeoLite2 EULA; "CC BY-SA 4.0" for IPinfo; both need a key (`KeyShape`) |
| `aws` (`catalog.go:77`, `formats.go:269-298`) | service | prefix, `aws/<service>`, region, org "Amazon" | upstream has `createDate`, `syncToken`, `network_border_group`; no description | "published by Amazon for customers' firewalls" (no redistribution terms) |
| `google-cloud`, `google` (`catalog.go:79-82`, `formats.go:299-328`) | service | prefix, `google/<service>`, scope as region | upstream has `creationTime`, `syncToken` | "published by Google for customers' firewalls" |
| `azure` importer, no preset (`formats.go:136`, `formats.go:329-357`) | service | prefix, `azure/<systemService>`, region | no catalogue entry (ADR 0010 "not yet") | none recorded |
| `microsoft365` (`catalog.go:83`, `formats.go:358-385`) | service | IPs and URLs (as domains), `microsoft365/<serviceArea>` | upstream has `category` (Optimize, Allow, Default), `required`, `tcpPorts`, `udpPorts`, `expressRoute`, `notes`, endpoint `id`, list `version` | "published by Microsoft for customers' firewalls" |
| `github` (`catalog.go:85`, `formats.go:387-409`) | service | prefix, `github/<key>` (hooks, web, api, actions, ...) | no description; no date | "published by GitHub for customers' firewalls" |
| `fastly` (`catalog.go:87`, `formats.go:410-425`) | service | prefix, `fastly` | none beyond description | "published by Fastly for customers' firewalls" |
| `cloudflare-v4`, `cloudflare-v6`, `addresses` (`catalog.go:89-92`) | service (through the `service` default) | prefix, `cloudflare` | none beyond description | "published by Cloudflare for customers' firewalls" |
| `spamhaus-drop-v4`, `-v6`, `spamhaus-drop` (`catalog.go:95-98`, `formats.go:73-95`) | threat | prefix, SBL id as tag, category `attacker`, confidence 95 | upstream has `rir` per entry and a metadata line (generation time, record count); first listed; per-entry reason (behind the SBL id, not fetched) | "Spamhaus DROP terms (free)"; ADR 0016 requires credit to The Spamhaus Project and at most one fetch per hour; the credit is not shown |
| `feodo-tracker`, `addresses` (`catalog.go:99`) | threat | address, category `c2`, confidence 90 | family, first seen, last online, port, status: the plain list has none; abuse.ch also publishes a JSON blocklist with these fields (to verify) | "CC0" |
| `urlhaus-urls`, `urlhaus-hosts` (`catalog.go:103-108`, `urlhaus.go:23-99`) | threat | URLs with tags; hosts (as domains or addresses) without tags | upstream has `dateadded`, `threat`, `url_status`, `last_online`, `reporter`, `urlhaus_link` (columns listed at `urlhaus.go:13-16`); only `online` rows kept | "CC0; abuse.ch terms of use"; needs an Auth-Key |
| `tor-exits` (`catalog.go:109`) | threat | address, category `tor`, confidence 100 | none upstream beyond the address | "published by the Tor Project" |
| `et-compromised` (`catalog.go:111`) | threat | address, `attacker`, 70 | none upstream | "Emerging Threats open (free)"; tier unclear (ADR 0016) |
| `firehol-level1` (`catalog.go:113`) | threat | prefix, `attacker`, 90 | upstream header names maintainer, sources and entry count (comment lines, dropped) | "aggregated; see each list's terms" |
| `cins-army`, `blocklist-de` (`catalog.go:115-118`) | threat | address, `scanner` 60 / `attacker` 60 | none upstream | "CINS Army list (free)", "blocklist.de (free)" |
| `stevenblack-hosts`, `domains` (`catalog.go:119`) | threat (category `ads`) | domains, confidence 70 | upstream header has date and entry count (comments, dropped) | "MIT" |
| Generic `lines`, `csv`, `json`, `stix21` (`generic.go:79-93`) | threat | value, optional category and tags columns; STIX `labels`, `confidence`, `valid_until` filter | first listed, family, country unless mapped; STIX `created`/`valid_from` dropped | whatever the operator types in `license` |
| `url_table` alias (aliasfeed) | alias | addresses and networks | everything: no licence, no confidence, no record of source | none |
| MaxMind integration | none | country, city, coordinates, AS, organisation, anonymous, VPN, Tor, hosting and proxy flags (`internal/integrations/maxmind/maxmind.go:36-53`) | is the only path that knows "hosting"; not connected to the intel store, the rules or the web UI | GeoLite2 EULA; not shown |
| `ips_rule_source` | IPS | rules with SID, action, classtype, message, enabled (`internal/ips/rules.go:16-23`) | rule `metadata` (created, updated, severity, former category), `rev`, `reference`; per-rule description; no catalogue of rule sources | `license` free text on the object |
| IANA registry, OUI | compiled | service names; vendor names | not shown as data objects; OUI redistribution unconfirmed (ADR 0016) | IANA terms in the embedded header; OUI none |

### 1.3 Catalogue fields against today

| Target field | Today | Where |
| --- | --- | --- |
| Publisher and link | `homepage` URL only; no publisher name | `catalog.go:16` |
| Licence and attribution | one free-text `license` (catalogue and object); attribution embedded in it for DB-IP only | `catalog.go:15`, `entities.go:1403` |
| Description from source or curated | none in the catalogue; the object's `description` is operator text and is left empty when seeded (`internal/engine/defaults.go:85-88`); `Importer.Doc` describes the format, not the data | `internal/intel/importer.go:27` |
| Content type | importer `Kind` (geo, asn, service, threat) per source; record types counted only in a preview (`preview.go:16`) | `importer.go:17-20`, `store.go:60` |
| Size | `Size` text in the catalogue ("8 MB", download); `Status.Records` (all types together); no per-type count, no address count | `catalog.go:28`, `store.go:62` |
| Update interval | importer default and minimum, `refresh` on the object; `Status.Next` | `formats.go`, `store.go:65` |
| Last good update | `Status.Updated` (when records last changed) | `store.go:63`, `store.go:476` |
| Last attempt and result | `Status.Checked`, `Status.Error`, `Status.Failures`; a job per download in the activity centre | `store.go:64-73`, `engine/intel.go:100-115` |
| Confidence | one number per source (catalogue, object), copied to every record that has none | `catalog.go:14`, `store.go:422-424` |
| False-positive behaviour | none | |
| Per-entry family, category, first listed, country, AS, owner, network kind | category (fixed vocabulary, `record.go:36-52`) and tags; country, AS and organisation only where the source itself carries them; no family field, no first-listed date, no network kind anywhere | `record.go:58-67` |

### 1.4 Licence and attribution: where shown today

* The Intelligence sources list, "Add a well-known source" table:
  `internal/web/assets/config.js:1146` (licence and the key it needs).
* Settings, Data & first run: `config.js:2141-2143` (size, refresh, licence).
* The source's own form: the `license` field (`entities.go:1403`).
* `Status.License` in `GET /api/v1/runtime` (`store.go:61`).
* Not shown: next to enriched data (flows, logs, the lookup), on an About
  page (ADR 0016 "not yet"), in exports, or for the MaxMind integration,
  URL tables, IANA or OUI. DB-IP (CC BY 4.0) and IPinfo (CC BY-SA 4.0)
  attribution and the Spamhaus credit are therefore not met where the data
  appears.

## 2. History

What survives an update:

* Intel store: one `status.json` per source (records count, SHA-256,
  updated, checked, next, error, failures, ETag, Last-Modified) and one
  records file. The previous records file is replaced by rename
  (`store.go:468`); nothing records the previous count, the diff or the
  time of the change beyond `Updated`.
* Held-back updates: a version failing the size guard or arriving empty is
  discarded with its temporary file (`store.go:404`, `store.go:444-457`);
  the reason is `Status.Error` until the next attempt overwrites it. There
  is no list of held-back versions and no way to accept one.
* Uploads keep the last five files (`store.go:529-533`), the only kept
  versions anywhere.
* The jobs of the activity centre record each download's summary
  ("N records" or "unchanged", `store.go:354-364`) for as long as jobs are
  kept; it is the only per-update size trail.
* Alias feed: `{entries, refreshed, error}` per alias, previous elements
  kept on failure (`aliasfeed/feed.go:41-46`, `151-156`).
* IPS rules: same shape as the intel status (`ips/sources.go:33-48`).
* MaxMind: no history; per-address cache rows with `updated_at`.
* Nothing tracks ranges moving between countries or networks, added or
  removed entries, or size over time. The Lists overview shows current
  records only (`internal/web/overview_areas.go:936-968`).

## 3. Enrichment

### 3.1 Lookups and structures

* `intel.Index` (`internal/intel/index.go:130-201`): an immutable slice of
  per-source tables, rebuilt on every change (`store.go:204-210`). Each
  table holds IPv4 ranges as `{lo, hi, attr}` (12 bytes) with a running
  maximum (4 bytes), IPv6 ranges as 40 bytes plus a 16-byte running maximum,
  a slice of distinct `Attrs` (about 120 bytes each plus strings) and maps
  for domains, URLs and hashes (`index.go:14-34`). A lookup binary-searches
  each table and walks back over overlapping ranges (`index.go:109-128`).
* `Lookup(addr)` merges every table in priority order into `Info{country,
  asn, org, services, region, threats[{source, category, confidence,
  tags}]}` (`index.go:146-201`). Country and AS come from the first table
  that has them; which table that was is not returned. The matched prefix
  is not returned.
* `LookupDomain(name)` walks the name's parents through each table's domain
  map (`index.go:205-227`).
* Reverse direction: `Networks(filters)` (`index.go:268-299`) turns a
  selector into prefixes by scanning every range of every table; it serves
  the firewall's sets. There is no per-country or per-AS aggregate (range
  count, address count, AS list, share of network kinds); a country page
  would have to scan.
* MaxMind integration: per-address reads from `.mmdb` with the two caches
  above; results reach the TUI (`internal/tui/maxmind.go:16-84`), device and
  host inventory (`internal/engine/maxmind.go:155`) and
  `GET /api/ip/{addr}` (`internal/web/web.go:352-353`), which no page of the
  web UI calls.

### 3.2 Where enrichment is shown

| View | What | Code |
| --- | --- | --- |
| Flows (live and history) | country, AS, organisation, first service, first threat as "category source" | `internal/flowattr/flowattr.go:322-342`, `internal/flows/flow.go:105-109`; shown in the flow detail line `internal/web/assets/app.js:748-751` |
| Traffic Sankey "geo" view | country, else AS | `app.js:772`, `app.js:781` |
| Firewall log (packets logged by rules) | source and destination country | `internal/engine/fwlog.go:124-125`; facets and columns `app.js:1177-1188` |
| Threat alerts | one WARN anomaly per address pair and list per day, text only | `internal/engine/intel.go:342-367` |
| Policy lookup, Diagnose, rule impact | country and AS decide location matches; intel aliases are reported as "may be in" without consulting the index | `internal/policylookup/lookup.go:344-366`, `lookup.go:577`; `internal/diagnose/diagnose.go:440-448`; `internal/web/config.go:79-82` |
| Sessions (conntrack), top talkers, anomaly inspector, IPS alerts ("Threats" log), DNS log, topology, devices in the web UI | nothing from the intel index | `app.js:535-560` (talkers), `logs.js:25` |
| TUI flow and device panes | MaxMind integration only | `internal/tui/maxmind.go` |

Only the first threat of a flow is kept (`flowattr.go:338-340`), so a flow
to an address on three lists names one.

## 4. Usage and matches

### 4.1 References

* Typed references (ADR 0008) and the reverse index
  (`internal/confstore/refs.go:43-63`, `state.go:231-250`) cover aliases,
  regions and rule sources:
  * aliases are referenced by filter rules (`entities.go:198`, `203`),
    nested aliases (`180`), app rules (`1480`, `1482`), early drop
    (`1497`), the captive portal's walled garden (`1545`), policy sets
    (`policysets.go:31-32`, `54-55`);
  * `geo_region` by rule locations (`entities.go:227`);
  * `ips_rule_source` by IPS policies (`entities.go:1445`).
* Not covered, because they are strings:
  * intel selectors in alias entries, including `source:<name>`
    (`entities.go:179`); the ADR 0008 migration to `source:<uuid>` is not
    built, so `intel_source` has no `used-by` at all;
  * countries and AS numbers in rule locations (`entities.go:226`, `228`)
    and region countries (`georegion.go:8`);
  * DNS resolver `block_categories` (`entities.go:1042`) and IPS
    `threat_categories` (`entities.go:1449`), which select every source of
    a category without naming any.
* So "which rules, DNS filters, IPS settings use Feodo Tracker" or "use
  Germany" cannot be answered from the index; it needs a derived reference
  pass (selector to sources, category to sources, country and AS strings).
* NAC policies (`internal/model/nac.go:199-224`) and access policies
  (`entities.go:828-846`) reference no external data object today; the
  draft's "Access policy: remote admin, Allow sign-in from" has no model
  field behind it.

### 4.2 Match counting

* Firewall: per-rule packet and byte counters keyed by object ID
  (`internal/confapi/rulebase.go:29`, `165-166`); no counter per set, so
  an alias or country is counted only through a rule that uses it alone. No
  per-day history of rule counters.
* Early drop: drops counted per reason (`lists`, `ports`, `syn`;
  `internal/xdp/xdp.go:49`), not per list.
* DNS filtering: Unbound logs RPZ hits (`internal/svcrender/daemons.go:206-207`)
  but nothing reads that log; no counts.
* IPS: alerts are logged with SID and signature (`internal/ips/eve.go:28-32`);
  no mapping from SID to rule source and no count per source or per intel
  dataset.
* Flows: the threat attribute is on each flow; counted nowhere except the
  daily de-duplicated alert.
* The Lists overview declares the gap (`overview/defs/lists.json`,
  `overview_areas.go:31`).

## 5. Assignment without preview

| File:line | Object kinds | Preview today? |
| --- | --- | --- |
| `internal/web/assets/config.js:1203-1218` (match-picker: rule From/To addresses, services) | alias (any type), host, host group | No. Option shows name and first two entries (`config.js:493-499`), e.g. "category:c2, category:botnet +1"; no record count, no source, no freshness |
| `config.js:1219-1245` (ref-picker: XDP "Drop from", app rule source and destination, walled garden, policy sets, nested aliases, rule locations' regions) | alias, geo_region | No. Same option text; a region shows its first two countries |
| `internal/web/assets/components/object-picker.js:120-131` (chips) | any | Chip title is "Kind name"; no hover card |
| `internal/web/assets/components/list-input.js:139`, `161-170`, `213-218` (rule locations' countries, region countries, `geoip` alias entries) | country | Partly: code and English name from the browser (`Intl.DisplayNames`); no size, no source, no hosting share |
| `list-input.js:219`, `234` (rule locations' AS numbers) | AS | No. Syntax check only; no name, no size |
| `config.js:1159-1165` (alias entries for type `intel`) | intel selectors | No. Free text; checked on save (`internal/fwrender/render.go:818`); no count of networks it selects, no list of sources |
| `config.js:1279-1282` (enum lists as checkboxes: DNS `block_categories`, IPS `threat_categories`) | threat categories | No. The word only; not which sources fill the category or how many names |
| `config.js:1484-1512` (rule editor location block) | country, region, AS | A sentence on unknown countries only |
| `internal/web/assets/rules.js:136-146` (rule table location pills), `rules.js:127-133` (address pills) | country, region, AS, alias | Country shows code and name; region shows its name; AS shows "AS14061"; alias pill links to the alias (`config.js:1997-2000`) with title "Alias: name" |
| `config.js:1641-1645` (rule sentence) | country, region, AS | Names only |
| `internal/web/assets/wizards.js:202-203` (port forward source) | alias of type intel, geoip, url_table | No. "name (type)" in a select |
| `wizards.js:411-436` (Threat protection) | catalogue sources, categories | Source name and category; no size, licence or confidence; creates an intel alias with fixed categories |
| `config.js:1139-1150`, `2079-2153` (add a well-known source; Data & first run) | catalogue entries | Licence, size, refresh; no description, no sample; the preview (`config.js:2161-2199`) is on the source's form after it exists, not in the catalogue |
| `config.js:812-814`, `843-845` (list rows) | alias, intel source | Live column: entries and refresh time for URL tables and geoip aliases; records, update time and error for sources; nothing for intel aliases (their element count is computed in `engine/intel.go:246-270` but not reported) |
| Flows, Sankey, firewall log (`app.js:748-751`, `781`, `1187-1188`) | country, AS, organisation, threat | Text only; not links, no hover |
| Topology, NAC pages | none | n/a |

The user can see what an object is before assigning it only by opening it
in another tab; for countries, AS numbers and categories there is no page to
open.

## 6. Address lookup today

* API: `GET /api/v1/intel/lookup?q=<address or DNS name>`
  (`internal/confapi/intel.go:38-58`, route `api.go:397`), needs
  `firewall:read`, reads only the local index, answers the `Info` above.
* UI: a form on the Intelligence sources list (`config.js:1055-1084`):
  country, "Network" (AS and organisation), services and region, a table of
  threats (source, category, confidence, tags), and links to flows and
  logged packets filtered by the address.
* Missing against the draft: the matching prefix and its size, which
  source said what (and when it was updated), the lists that do not contain
  it, network kind, reverse DNS, the rules and features that would match it
  (the policy lookup exists, `GET /api/v1/policy-lookup`, but is not
  joined), activity counts in the network, the history of the address in
  the data (when listed, moved country), and actions. The legacy
  `GET /api/ip/{addr}` (MaxMind) is a second, unused lookup.

## 7. Footprint

Measured on this host with `GOMAXPROCS=2`:

| Load | Ranges | Held | Per range | Lookup | Select one country |
| --- | --- | --- | --- | --- | --- |
| `TestIndexAtScale` (`internal/intel/scale_test.go`), 10 distinct attribute sets | 200 000 IPv4 | 3 MiB | 18 B | 141 ns | 1.4 ms (20 000 prefixes) |
| same, `TESTUDO_SCALE=1` | 2 000 000 IPv4 | 34 MiB | 17 B | 436 ns | 15.9 ms (200 000 prefixes) |
| Synthetic default reference set (temporary test, removed): country 500 k v4 + 300 k v6 with 250 sets; ASN 500 k + 250 k with 80 000 sets; iptoasn 450 k + 200 k with 75 000 sets; organisation names of about 35 characters | 2 200 000 in 3 tables | 96 MiB | 46 B | 0.91 µs v4, 1.09 µs v6 (all three tables) | 2.8 ms |

The synthetic range counts are assumptions; the real counts of the
current DB-IP lite and iptoasn files should be read from a fetched copy
before sizing. The catalogue says the downloads are about 8, 9 and 7 MB
compressed (`catalog.go:58-62`). The build of the synthetic set took 0.9 s
and the process reached 210 MiB from the OS during it (builder maps and
garbage); loading from `records.jsonl.gz` adds JSON decoding on top.

What this means for a small appliance:

* The three default reference sources overlap: each covers the routed
  address space, and iptoasn alone carries country and AS. Holding all three
  costs about three times a single combined table. An enrichment index that
  keeps one range table with small integer references to a country table
  and an AS table (country 1 byte, AS index 4 bytes) would hold the same
  answers in roughly a third, around 30 MiB for the synthetic load.
* Per-AS and per-country aggregates for the country and network pages
  (ranges, addresses, country, network kind) are small: about 80 000 AS
  rows of 40 to 60 bytes, 3 to 5 MiB; 250 country rows are negligible.
* Threat lists are small next to that: the default threat set is under
  1 MB of downloads apart from StevenBlack (about 4 MB, on the order of
  100 000 names at about 30 bytes a line, each a Go map entry of roughly
  50 to 80 bytes plus the name).
* History at the target's granularity: one size row per source per update
  (25 sources, hourly at most, 90 days is under 55 000 rows), plus
  added/removed entries per update, which for country and AS data can be
  tens of thousands of ranges per monthly file; those need a cap or a
  per-country/per-AS summary instead of per-range rows.
* Match counts per object per day: objects times days, trivial in SQLite.
* Kernel side: a country selection becomes an nft set; one large country
  can be well over 100 000 prefixes (the 2 M synthetic run gave 200 000 for
  a tenth of the space), which costs kernel memory per rule set and is not
  measured here.
* There is no documented memory budget for an appliance in `docs/`. A
  working assumption for the next phase: keep resident external data under
  64 MiB on a 1 GiB box, which the combined index meets and the current
  three-table layout does not with margin.

## 8. Gaps by implementation step

**1. Catalogue and history**
* Catalogue entry fields missing: publisher, attribution text separate from
  licence, description (from the provider or curated, with its origin),
  content types and counts per type, false-positive behaviour, update policy
  (keep last good, hold-back thresholds), a stable source identity for
  defaults (today the label `default=<name>`).
* Status lacks counts per record type and address totals; `Records` mixes
  networks, domains and URLs.
* No history store: sizes per update, added/removed per update for 90 days,
  ranges moving between countries or AS, held-back versions with reason and
  an accept action.
* Per-entry attributes dropped at import (section 1.2): family, first
  listed, status, publish dates, M365 category and ports. The `Record` has
  no field for family or first-listed; adding them changes the record
  format (on-disk records files would need a version or a rebuild).
* Three side paths (MaxMind integration, URL tables, IPS rule sources) do
  not appear in the catalogue; IANA and OUI are not shown as data at all.

**2. Enrichment index and lookup API**
* `Lookup` does not return the matched prefix, the answering source per
  facet, or the lists that do not contain the address.
* No reverse aggregates: country or AS to ranges, address counts, network
  kind shares.
* No network kind data: no source in the catalogue provides it; "cloud"
  can be derived from the service ranges; "hosting" exists only in the
  MaxMind integration's paid Anonymous-IP flags; access, business and
  education need a curated or new source (licence to be checked).
* Duplicate country and AS tables (section 7); one combined index is the
  footprint fix.
* The legacy MaxMind path duplicates the lookup with a different answer
  shape and caches; it should feed the same index (the `mmdb` importer
  already reads its files) or be retired.

**3. Usage and match counts**
* `source:<name>` selectors, location countries and AS strings, and
  category lists are not references; a derived reference pass is needed so
  `used-by` works for sources, countries, AS and categories.
* No per-object counters: nft rules count per rule only; XDP per reason;
  RPZ hits not read; IPS alerts not mapped to sources; flows' threats not
  aggregated. A daily counter per object (rule hit attribution, RPZ log
  reader, flow threat tally) is needed.
* Only the first threat per flow is kept (`flowattr.go:338-340`).

**4. PreviewCard**
* No component; pickers show name and first two entries (`config.js:493-499`).
  The card needs: kind, publisher, licence, size, freshness, confidence,
  matches today, used by, held-back state, and for countries the hosting
  share; the data for most of it does not exist yet (steps 1 to 3).
* Countries, AS numbers and categories are not objects, so they have no
  `open` link; they need addressable pages (steps 5 and 6) for the card's
  "Open details".

**5. Data object pages**
* An intel source today opens as a generic form with a live column and the
  preview, upload and export tools (`config.js:2161-2199`). Missing:
  overview, entries with per-entry attributes, changes, matches, used by,
  source tabs as drafted; an entries API with search and paging (export
  exists, `confapi/intel.go:118`, but streams everything).
* Intel aliases show no element count.

**6. Country and region pages, hosting warning**
* No country or AS page; regions are plain forms.
* No per-country aggregates or network kind shares, so the hosting warning
  ("about 14 % are data centres") cannot be computed.
* Rule location editor has no warning beyond unknown countries
  (`config.js:1508`).

**7. Lookup page**
* The lookup is a panel on the sources list, not a page or a route of its
  own; missing pieces listed in section 6. Joining the policy lookup and
  flow history is possible with what exists.

**8. Enrichment badges in traffic views**
* Flows and the firewall log carry the data as text; sessions, talkers,
  IPS alerts, DNS logs, anomalies and topology carry none.
* Firewall log keeps countries only (`fwlog.go:124-125`), not AS or threat.
* Attribution required by DB-IP and IPinfo licences is not shown next to
  enriched values.

## Open points to verify before building

* Real row counts of DB-IP country lite, DB-IP ASN lite and iptoasn, and
  the share of IPv6 rows (section 7 used assumptions).
* Which provider formats carry the fields listed as "upstream has"
  (Feodo JSON, Spamhaus metadata line, AWS and Google sync tokens, M365
  categories), checked against the providers' current documentation.
* A source for network kind and its licence.
