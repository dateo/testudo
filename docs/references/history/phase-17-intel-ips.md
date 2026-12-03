---
type: Reference
title: "Phase 17: network intelligence, DNS filtering and the IPS"
description: "Countries and autonomous systems, the ranges of cloud and SaaS services, and lists of hostile addresses and names all come from outside sources, in as many formats as there are vendors."
status: deprecated
tags: [moved]
timestamp: "2026-11-22T01:22:40Z"
generated: { by: docs-agent/1, at: 2026-11-22T01:22:40Z }
---

# Phase 17: network intelligence, DNS filtering and the IPS

Countries and autonomous systems, the ranges of cloud and SaaS services,
and lists of hostile addresses and names all come from outside sources, in
as many formats as there are vendors. Phase 17 brings them into one record
format, keeps them on the node, and lets the packet filter, the resolver,
the IPS and the flow view read them the same way. It also runs Suricata as
an inline IPS.

## The record format

Every source, whatever its vendor, becomes `intel.Record`s:

| Field | Meaning |
| --- | --- |
| `t` (type) | `net` (an address or network, kept as a masked prefix), `domain` (a name and everything below it), `url`, `sha256` |
| `v` (value) | the canonical value |
| `cc` | country, ISO 3166-1 alpha-2 |
| `asn`, `org` | autonomous system and its organisation |
| `svc`, `rg` | service as `provider[/service]` (`aws/s3`, `microsoft365/exchange`, `cloudflare`) and the provider's region |
| `cat`, `conf` | threat category from a fixed vocabulary, and confidence 1–100 |
| `tags` | anything else the source says (Spamhaus SBL numbers, for example) |

The threat vocabulary is fixed so that every list is selected the same way:
`c2 malware phishing botnet attacker scanner spam tor anonymizer
cryptomining ads tracking adult gambling other`. A test keeps the model's
lists of formats and categories in step with the package.

## Sources and importers

A source is a model object (`intel_source`, global): its format
(importer), URL, refresh, the defaults it gives records that do not say
(a threat list's category and confidence, a range list's service), a
priority where sources disagree on a country or AS, and its licence. A
token (a licence key, an access token) is a model secret: it fills
`{token}` in the URL or is sent as basic (`id:key`) or bearer
authentication, and never shows in a status or an error. `{yyyy}` and
`{mm}` name the month for sources that publish monthly files; while the new
month's file is not out, the month before is taken.

Importers (`internal/intel/formats.go`):

| Importer | Kind | Reads |
| --- | --- | --- |
| `addresses` | threat | one address or network per line (FireHOL, Feodo Tracker, Tor exits, ET compromised, CINS, blocklist.de) |
| `domains` | threat | domains, hosts-file lines, adblock `\|\|name^` lines (URLhaus hostfile, StevenBlack) |
| `urls` | threat | one URL per line (URLhaus) |
| `spamhaus-drop` | threat | Spamhaus DROP as JSON lines |
| `dbip-country-csv`, `dbip-asn-csv` | geo, asn | DB-IP's range CSVs (the free Lite editions are CC BY 4.0) |
| `iptoasn` | asn | iptoasn.com's TSV (public domain) |
| `mmdb` | geo/asn | any MaxMind DB file: GeoLite2/GeoIP2 country and ASN, DB-IP, IPinfo Lite |
| `aws`, `gcp`, `azure`, `m365`, `github`, `fastly` | service | the providers' own range files (Microsoft 365 also gives domains) |

Downloads may be plain, gzip, tar (in gzip or not) or zip; ranges are
turned into the fewest prefixes. An importer tolerates a few bad lines but
refuses a download that is mostly not of its format, so a wrong URL never
quietly becomes an empty list.

### Adding a source of another vendor

Add one `register(Importer{...})` to `formats.go`: a name, its kind, a
default and a least refresh, the archive member it reads, and a `Parse`
function that emits `Record`s. Add the name to the `oneof` of
`IntelSource.Importer` (the test says so if you forget), a fixture under
`testdata`, and a case to `TestImporters`. Nothing after the import
changes: the store, the index, the aliases and every consumer work on the
records.

### The catalog

`GET /api/v1/intel/catalog` (and the console's "Add a well-known source")
lists open sources with their formats, URLs, categories, licences and
homepages: DB-IP Lite, iptoasn, GeoLite2 and IPinfo Lite (with their
tokens), AWS, Google, Microsoft 365, GitHub, Fastly, Cloudflare, Spamhaus
DROP, Feodo Tracker, URLhaus, the Tor exit list, ET compromised, FireHOL
level 1, CINS, blocklist.de and StevenBlack. Nothing in it is fetched
until a source of the model names it.

## Kept on the node

The store (`<storage>/intel/<source>/`) holds each source's normalised
records (gzipped JSON lines, 0600) and its status: when it was asked and
last changed, how many records, their hash, the validators of the last
download and the last error.

* **Conditional requests.** A source is asked again with `If-None-Match`
  and `If-Modified-Since`; an unchanged list costs a 304.
* **At its pace.** Each format has a default and a least interval (an
  address list hourly at most every 5 minutes, a monthly database weekly at
  most daily); a source cannot ask for more. A failing source is asked
  again after 2, 4, 8... minutes, never later than its interval.
* **Last good kept.** A failed download keeps the last records. A new
  version with no records, or with less than a tenth of the last one's
  (from at least 1000), is refused as a broken download.
* **Lookups are local.** Nothing is asked per address or per name: every
  lookup is answered from an in-memory index (address ranges sorted per
  source, about 12 bytes per IPv4 range, facets kept once per distinct
  value).
* **A cluster asks once.** A member copies its leader's records over the
  member API (`/cluster/v1/intel/<source>`, with the records' hash as the
  ETag); only the leader asks the sources.

## What reads the records

* **Intel aliases.** An alias of type `intel` lists selectors, facets
  joined with `&`: `country:DE`, `asn:3320`, `service:aws&region:eu-central-1`,
  `service:microsoft365`, `category:c2&confidence:80`, `source:feodo-tracker`.
  It is a named set of the packet filter, filled from the records and
  loaded again when they change, like a URL table: the FortiGate "Internet
  Service" idea, from open data. A selector that does not parse stops the
  apply with the alias's name.
* **GeoIP aliases** are served from the country sources once one has
  records; until then from the MaxMind directory as before.
* **Flows** name the remote end's country, AS and organisation, the
  service it belongs to and a threat with the list that named it; a flow
  to or from a listed address raises a warning once a day per address and
  list.
* **Lookup.** `GET /api/v1/intel/lookup?q=<address or name>` and the
  console's look-up box show everything the records say.

## DNS filtering

The resolver (`dns_resolver`) blocks the names the records list in the
categories it names (`block_categories`, with a least confidence), answers
NXDOMAIN or NODATA, and never blocks `allow_domains` and the names below
them.

It is Unbound's response policy zone: the rendered configuration only
names the zone; the services stage writes the zone file from the records
when it applies and again when they change, and has Unbound reload just
that zone (`auth_zone_reload`), without a restart. The names are not part
of the configuration's history.

## The IPS

`ips_policy` runs Suricata (7, from bookworm-backports on Debian 12) on
the forwarded traffic of its zones:

* **ips** inline: a chain of its own in the packet filter, after the filter
  on the same hook, queues what the filter accepted from or to the zones
  (`queue flags bypass` unless the policy fails closed; `fanout` over
  several queues with several workers). What the filter drops never
  reaches Suricata.
* **ids** on a copy of the zones' interfaces (AF_PACKET); nothing is
  dropped, every rule only alerts.

Rule sources (`ips_rule_source`) are kept on the node like the intelligence
sources, with the same download (conditional requests, archives, last good
kept, least interval an hour); for Emerging Threats Open use the archive
for the installed Suricata version, such as
`https://rules.emergingthreats.net/open/suricata-7.0.3/emerging.rules.tar.gz`.
The policy says which rules drop in ips mode (`all`, `sid:<n>`,
`classtype:<name>`, `msg:<prefix>`), which do not run, and which of those
a source ships turned off do.

The intelligence records reach Suricata too: the domains of the threat
categories the policy names become datasets, and rules look for them in
DNS questions, TLS server names and HTTP hosts, which the packet filter
cannot see. Addresses stay in the packet filter, where they are cheaper.

Changes of rules or domains are loaded over Suricata's command socket:
domains entry by entry, rules with a rule reload. Suricata is restarted
only when its configuration changes. The stage checks every configuration
with `suricata -T` before it is applied.

Suricata's events (`<storage>/ips/eve.json`, kept at 64 MiB with one old
file) become alerts (one per rule and source in ten minutes, the severity
from the rule's), go out through the log export like every alert, and name
the application of a flow: `tls` with the server name, `http` with the
host, `ssh`.

## Tests

* Unit: every importer against a fixture (and an MMDB file written in the
  test in MaxMind's and IPinfo's shapes), range to prefix conversion,
  normalisation, the index (overlapping ranges, priorities, domains below a
  listed one, selections), the store against an HTTP server (conditional
  requests, restart without asking, a shrunken list refused, an archive
  member, the month fallback, the token kept out of statuses, removal), a
  member copying its leader's records, selectors, the catalog; the zone
  file; the rendered queue chain; Suricata's configuration, the rule
  rewrite, events, the command socket and the rule store.
* Real kernel: Unbound answers NXDOMAIN for a listed name and below it,
  lets an allowed name through, and takes a changed list without a
  restart. Suricata inline drops what a source's rule drops and what goes
  to a threat domain, logs the drops, takes changed domains without a
  restart, and stops with the policy. Through the daemon: intel aliases
  and a GeoIP alias fill the kernel's sets from served sources and follow
  a changed list; an IPS policy with a fetched rule source drops a request
  and lets another through.

## Open

Done in [phase 20](phase-20-ips-and-early-drop.md): Suricata as its own
unit, the leader's copy of rule sources, application rules.
