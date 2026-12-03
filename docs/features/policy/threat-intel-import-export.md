---
type: Feature
title: "Threat intel: import, export and credentials"
description: "Audit of how lists come into Testudo and how integrations hold their secrets (commit f1c12bd), and the source and credential model that replaces it."
status: stable
tags: [features, policy, feature]
timestamp: "2026-11-22T13:32:54Z"
generated: { by: docs-agent/1, at: 2026-11-22T13:32:54Z }
---

# Threat intel: import, export and credentials

Audit of how lists come into Testudo and how integrations hold their
secrets (commit `f1c12bd`), and the source and credential model that
replaces it. Decisions are recorded in
[ADR 0007](../../decisions/0007-credentials.md) and
[ADR 0010](../../decisions/0010-intel-source-model.md).

## Audit

### Sources today

An `intel_source` (`internal/model/entities.go:1039-1051`, global scope)
is an importer name, a URL, a token, a refresh interval and defaults
(category, service, confidence, priority, licence).

| Importer | Kind | Parses | Refresh / minimum |
| --- | --- | --- | --- |
| `addresses` | threat | first field per line as IP or CIDR; `#` `;` comments | 1 h / 5 min |
| `domains` | threat | names, hosts-file lines, adblock `\|\|name^` | 1 h / 5 min |
| `urls` | threat | one http(s) URL per line | 1 h / 5 min |
| `spamhaus-drop` | threat | JSON lines `{cidr, sblid}` | 12 h / 1 h |
| `dbip-country-csv`, `dbip-asn-csv` | geo, asn | fixed CSV columns | 7 d / 24 h |
| `iptoasn` | asn | TSV | 24 h / 6 h |
| `mmdb` | geo | MaxMind DB (MaxMind, DB-IP, IPinfo fields) | 7 d / 24 h |
| `aws`, `gcp`, `azure`, `m365`, `github`, `fastly` | service | each provider's JSON | 24 h / 1 h |

* Importers are Go functions registered in `internal/intel/formats.go`;
  a new format needs code. CSV appears only inside the DB-IP parser.
* Records (`internal/intel/record.go`) are `{t, v, attrs}` with `t` one
  of `net`, `domain`, `url`, `sha256` (no importer emits `sha256`) and
  attributes `cc asn org svc rg cat conf tags`.
* Fetching (`intel/fetch.go`, `store.go`): http and https, at most five
  redirects, ETag and If-Modified-Since, 1 GiB download and 4 GiB
  unpacked limits, gzip/tar/zip. A version with no records after one with
  records is refused, as is a shrink below a tenth. Backoff doubles per
  failure up to the refresh interval.
* Storage: `<storage>/intel/<id>/records.jsonl.gz` (0600) and
  `status.json`; an immutable in-memory index. Cluster members pull the
  leader's file (`/cluster/v1/intel/{id}`) instead of fetching.
* Consumers: aliases of type `intel` and `geoip` (dynamic nft sets,
  selector syntax `country: asn: service: region: category:
  confidence: source:`), the DNS resolver's blocked categories, the IPS
  policy's threat categories (Suricata datasets), flow attribution and a
  daily threat alert per address pair and list.
* API: `GET /api/v1/intel/catalog`, `GET /api/v1/intel/lookup?q=`;
  per-source status only inside `GET /api/v1/runtime`.
* The catalogue (`intel/catalog.go`, 23 presets) carries licence,
  homepage and a hint of the key it needs (GeoLite2: "account ID and
  license key as id:key"; IPinfo: "the free access token"). There is an
  `azure` importer but no Azure preset.

**Absent** (a repository-wide search finds none): file upload, CSV or
JSON with a mapping, STIX, TAXII, MISP, any export of records, an
external-dynamic-list URL, a preview before a source is saved. Finding 5
of the brief holds.

### Secrets today

`secret:"true"` fields are masked as `********` in API answers, audit
records, events and diffs (`model.Mask`, `reflect.go:86`); sending the
mask back keeps the stored value. Rendered daemon files are redacted by
stages that implement `confapply.Redactor` (FRR, interfaces, IPsec, load
balancer). The secret store (`internal/secrets`) holds one 0600 file per
entry under `<storage>/secrets`; the cluster replicates entries through
raft sealed with AES-256-GCM under the cluster key.

| Integration | Field | Where the value lives |
| --- | --- | --- |
| Intel source | `token` | inline in the model, masked |
| IPS rule source (oinkcode) | `token` | inline, masked |
| LDAP / AD | `bind_password` | inline, masked |
| RADIUS, TACACS+, RADIUS accounting | `secret` | inline, masked |
| BGP neighbour | `session_secret` | inline, masked, redacted in FRR config |
| IPsec tunnel | `psk` | inline, masked, redacted |
| PPPoE | `password` | inline, masked, redacted |
| SNMPv3 user | `auth_password`, `priv_password` | inline, masked; **not redacted** (below) |
| Fence device (Redfish, fence agents) | `password` | inline, masked |
| Captive portal SMTP | `smtp_password` | inline, masked |
| Node settings | `sentry_dsn`, `guacamole_api_password`, `maxmind_license_key` | inline, masked, also in `settings.json` (0600) |
| OIDC provider | `client_secret_ref` | secret store |
| Certificate, SAML SP key | `key_ref` | secret store |
| WireGuard tunnel key, peer PSK | `key_ref`, `preshared_ref` | secret store |
| ACME DNS-01 | none in the model | the proxy's environment (`/etc/default/testudo`) |
| Log export | none: no authentication, no client certificate | – |
| Webhooks, notifiers | do not exist | – |

* 16 fields in 13 kinds keep a secret inline. Inline values are plain
  text in the configuration log (0600), in raft replication of the
  model, and in `GET /api/v1/export` (needs `system:write`, says so).
  Backups are encrypted (`backup/backup.go`).
* **SNMPv3 passwords leak into the plan.** `svcrender` writes
  `createUser <u> SHA-256 <auth> AES <priv>` into `snmpd.conf`
  (`svcrender/snmp.go:63`); the file is in the services artifact;
  `svcstage` has no `Redact`, and `POST /api/v1/plan` returns
  `Engine.Display(arts)` (`confapi/ops.go:150`). Anyone who may plan sees
  them in clear.
* A token over `http://` is allowed (`fetch.go:59`).
* `{token}` in the URL is replaced; without it a token with `:` is sent
  as basic authentication, otherwise as `Authorization: Bearer`
  (`fetch.go:51-53, 124-130`). It is masked in errors and status.
* **Blind creation:** adding a catalogue entry that needs a key posts it
  with `enabled: false` and no token, then says "Added disabled: it needs
  …" (`config.js:571-582`). Nothing tests a key before it is used.
  Finding 6 holds.

## Target: a source is transport, authentication, format, mapping, schedule

```text
intel_source
├─ transport    https | upload | taxii | misp | local
│   https:  url, conditional GET (ETag, If-Modified-Since), max size
│   upload: one file, kept as versions (last N) under the source
│   taxii:  api root, collection id, added_after cursor
│   misp:   base url, feed or event search (tags, published, last)
│   local:  entries maintained in the console (like an alias)
├─ credential   Ref[credential] (optional; required when the preset says so)
├─ format       lines | csv | json | stix21 | misp | mmdb | provider:<name>
├─ mapping      indicator field, type (auto | net | domain | url | sha256 | …),
│               category, confidence, valid_until, tags, country, asn, service;
│               per field: a column, a JSON path, or a constant default
├─ schedule     refresh, min refresh (from the preset), jitter
└─ defaults     category, confidence, priority, licence, tags
```

* **Formats.** `lines` keeps the tolerant parser (comments, blank lines,
  hosts and adblock syntax) and detects the type per line. `csv` takes a
  delimiter, header yes/no, and columns by name or number. `json` takes
  a JSON path to the records array and field paths (`$.data[*]`,
  `.ip_str`), also JSON lines. `stix21` reads bundles and TAXII
  envelopes: `indicator` objects with simple patterns
  (`[ipv4-addr:value = '…']`, `domain-name`, `url`, `file:hashes`) and
  observables (`ipv4-addr`, `ipv6-addr`, `domain-name`, `url`, `file`);
  `valid_until`, `confidence`, `labels` map by default; compound
  patterns that are not a plain OR of equalities are rejected per
  object with the reason. `misp` reads feed manifests and event JSON
  (`Attribute` types `ip-src`, `ip-dst`, `domain`, `hostname`, `url`,
  `sha256`, with `to_ids`).
* **Presets.** Every importer of today becomes a preset that fills
  transport, format and mapping; `spamhaus-drop` is `json` lines with
  `cidr` and `sblid → tags`, DB-IP is `csv` with three columns, the cloud
  providers stay `provider:<name>` parsers because their JSON needs code.
  The catalogue stays one click.
* **Preview before commit**: `POST /api/v1/intel/preview` takes an
  unsaved source (and an uploaded file), fetches or reads it once and
  answers: the first 50 records, counts by type, rejected lines with the
  reason (first 50), overlap with each existing source, estimated index
  memory, the detected format and the mapping it would use. Nothing is
  stored until the source is saved.
* **Each source page** shows health, last and next fetch, record count
  over time (the `series` store), errors, licence, and where its records
  are used (aliases, DNS filter, IPS policy) through the References tab.

### Export

| From | Formats | Endpoint |
| --- | --- | --- |
| a source's records | list, CSV, JSON, STIX 2.1 | `GET /api/v1/intel-sources/{id}/records?format=` |
| an alias, host group or service group (resolved members) | list, CSV, JSON, STIX 2.1 | `GET /api/v1/{plural}/{id}/export?format=` |
| a lookup or table selection | list, CSV, JSON, STIX 2.1 | in the browser from the rows shown; the same encoders in JS |
| external dynamic list | plain text, one entry per line | `GET /edl/{token-id}` |

* An **external dynamic list** is an `edl` object: which alias, host
  group, source or selector it serves, and a credential of type bearer
  or basic that the consumer must present. The URL works without a
  console session; it is rate-limited, counts its fetches, and shows the
  last consumer address. It is read-only and can be revoked by deleting
  it. A TAXII 2.1 collection over the same objects is a later step.
* Round trip: exporting a source as CSV, JSON or STIX and importing that
  file with the matching preset gives the same records (a test).
* The same encoders serve hosts, host groups, services and service
  groups (CSV and JSON in and out), so lists move in and out one way.

## Target: credentials

See [ADR 0007](../../decisions/0007-credentials.md). In short:

* A `credential` kind: name, type (`bearer`, `header` (name), `query`
  (parameter name), `basic`, `oauth2_client` (token URL, client id,
  scopes), `mtls` (certificate ref)), scope, expiry, notes. The values
  live in the secret store as `cred-<id>`; the model holds only whether
  each value is set, when and by whom (no hash of the value: a short
  key's hash can be guessed).
* Values are written once through `PUT /api/v1/credentials/{id}/value`
  and never read back by any API; "Replace" is the only way to change
  one. The audit log records who replaced and who used it (use is
  counted, not logged per request).
* `POST /api/v1/credentials/{id}/test` tries the credential against each
  object that uses it (or one given) and records the last success.
* Every inline secret of the table above becomes a `Ref[Credential]`
  (with a one-time migration that moves each value into the store), and
  log export, webhooks and ACME DNS providers gain one.
* A preset that needs a key opens the new-source sheet at the
  credential step, says what is needed and where to get it (the
  catalogue's homepage), runs the preview with it, and only then saves.
  A source whose credential is missing or failed its last test cannot
  be enabled, and says why.
