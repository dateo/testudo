---
type: Architecture Decision
title: "ADR: external data made readable (prompt 16, step 2)"
description: "External data made readable: every external data object has one catalogue key and entry, whatever store holds its data."
status: stable
tags: [decisions, architecture-decision]
timestamp: "2026-11-26T14:17:52Z"
generated: { by: docs-agent/1, at: 2026-11-26T14:17:52Z }
---

# ADR: external data made readable (prompt 16, step 2)

Status: **accepted 2026-11-26** with every recommended answer to Q1–Q5;
built in the order of work below (see "As built"). Context: the audit [audit.md](../references/audits/external-data-audit.md) and the drafts beside
this file ([Ext-ThreatList](../development/design-system/external-data/Ext-ThreatList.dc.html),
[Ext-Country](../development/design-system/external-data/Ext-Country.dc.html), [Ext-Lookup](../development/design-system/external-data/Ext-Lookup.dc.html),
[Ext-PickerPreview](../development/design-system/external-data/Ext-PickerPreview.dc.html)). The annotation standard
and the permission model of prompt 15 apply to everything below.

## E1. One catalogue, with addressable keys

**Decision.** Every external data object has a **catalogue key** and one
catalogue entry, whatever store holds its data:

| Kind | Key | Data from |
| --- | --- | --- |
| threat list, cloud/service range, reference source (geo, ASN) | `source:<intel_source uuid>` | intel store |
| country | `country:DE` | the enrichment index (E4) |
| region | `region:<geo_region uuid>` | model + index |
| network (AS) | `as:3320` | the enrichment index |
| DNS category, threat category | `category:c2` | the sources that fill it |
| IPS rule source | `ips:<ips_rule_source uuid>` | IPS rule store |

The entry carries the brief's fields: name, kind, publisher and link,
licence, **attribution text** (separate from the licence), description
with its **origin** (`source`: quoted from the provider, `curated`:
written for Testudo and reviewed, `operator`: typed by the operator),
content types with counts per type, size, update interval, last good
update, last attempt and result, confidence, false-positive note, and the
per-entry attributes the source provides.

* Publisher, link, licence, attribution, description and false-positive
  note of the **well-known sources** are curated in
  `internal/intel/catalog.go` (versioned with the release, reviewed like
  code, never generated). An operator's own source gets `operator` origin
  and empty fields stay empty: the page says "no description from the
  source", never a made-up one.
* Countries, AS numbers and categories are **derived entries**, not model
  objects: they exist because the index or a source names them; their
  "publisher" is the reference source that answered (with its licence).
* The three side paths join the catalogue: the MaxMind integration
  becomes an `mmdb` intel source (Q4), URL-table aliases are listed as
  `operator` lists, IPS rule sources appear with their own key. IANA and
  OUI are listed on the About page with their terms.

## E2. Records keep what the source says

**Decision.** `intel.Record` gains `family`, `first_listed`, `status` and
a small `extra` map (bounded, string values), and the importers keep what
the upstream format carries (audit 1.2: Spamhaus RIR and metadata line,
URLhaus `dateadded`/`threat`/`url_status`, M365 category and ports, AWS
and Google sync tokens and dates, STIX `created`/`valid_from`, file build
dates). The records file gets a format version in its first line; an old
file is rebuilt on the next sync (no migration of on-disk records).
Feodo switches to abuse.ch's JSON blocklist if, as the audit expects, it
carries family and first seen under the same licence (checked before
building).

## E3. History: updates, changes, held-back versions

**Decision.** SQLite, beside the other node-local stores, kept **90 days**:

* `extdata_update(source, at, result, reason, sha256, counts per type,
  added, removed)`; `result` is `applied`, `unchanged`, `held_back` or
  `failed`. One row per attempt that downloaded something.
* `extdata_change(update, op, value, attrs)`: added and removed entries of
  **lists** (threat lists, service ranges, operator lists), capped at
  20 000 rows per update; above the cap the update row says so and the
  diff is summarised by category.
* For **geo and ASN sources** per-range rows are useless and large; their
  updates store per-country and per-AS summaries instead: ranges and
  addresses added and removed, and **moves** (ranges whose country or AS
  changed, aggregated per from/to pair, with up to 50 example prefixes)
  (Q2).
* A **held-back** version (empty, under half, over four times the last
  good) keeps its file (the last one per source) with the reason; an
  operator with update permission on the source can accept it, which is
  audited.

Each cluster member computes its own history when it swaps a file it
copied from the leader: same input, same rows, no replication needed.

## E4. One enrichment index, built off the request path

**Decision.** The three reference tables (country, ASN, iptoasn) are
merged at build time into **one non-overlapping range table** per
address family, in source priority order, whose values are small indexes
into a country table and an AS table (country, AS number, organisation,
network kind, and which source answered each facet). Threat lists and
service ranges stay per-source tables (they are small and need to say
"which lists contain it" and "which do not").

* Built in a goroutine when a source changes, swapped atomically; lookups
  never wait for a build.
* **Reverse aggregates** are computed in the same pass: per country
  (ranges, IPv4 addresses, IPv6 /48s, the biggest AS, share per network
  kind), per AS (ranges, addresses, country, organisation, kind).
* `Lookup` answers the matched prefix and its size, each facet with its
  source and update time, every list checked (listed or not, since when),
  network kind, and reverse DNS (from the resolver's cache, never a live
  query on the lookup path).
* **Budget:** external data resident under 64 MiB on a 1 GiB appliance
  (Q5). The audit's synthetic load is 96 MiB as three tables and about
  30 MiB as one; a scale test with 2.2 M ranges asserts the budget and a
  lookup under 5 µs (the brief's 200 ms is for the whole API answer,
  including usage and activity).
* Entry search of big lists: sorted slices with prefix and substring
  search, paged by cursor; the UI virtualises.

## E5. Network kind

**Decision (recommended, Q1).** Kinds: `access`, `hosting`, `cloud`,
`business`, `education`, `unknown`.

* `cloud`: exact, from the service ranges and the AS numbers of their
  publishers.
* the others from **PeeringDB's network type** (`info_type`: NSP, Content,
  Cable/DSL/ISP, Enterprise, Educational/Research, Non-Profit, ...) for the
  AS numbers it covers, mapped by a table in the code; PeeringDB is
  fetched as a catalogue source like any other (licence and terms checked
  before building).
* a **curated hosting list** of AS numbers PeeringDB does not classify
  (each with a reason and a reference), maintained in the repository;
* everything else is `unknown`, and pages show the unknown share as such.
  No share is ever extrapolated.
* A licensed MaxMind or IPinfo database with hosting flags, when present,
  refines `hosting` per range; its answer is labelled with its source.

## E6. Usage: derived references

**Decision.** The reference index (ADR 0008) gets **derived edges**,
computed on every model change and never stored: intel selectors in
aliases (`source:`, `category:`, `country:`, `asn:`) to the sources and
keys they select; rule locations' countries and AS strings to `country:`
and `as:` keys; regions to their countries; DNS `block_categories` and IPS
`threat_categories` to the category and, through it, to the sources that
fill it. The ADR 0008 migration of `source:<name>` to `source:<uuid>` is
built now. "Used by" on every page and card reads this index.

## E7. Matches per object per day

**Decision.** `extdata_match(key, day, blocked, allowed, dns_blocked,
early_dropped, source)` in SQLite, 90 days, filled by:

* **flows**: every threat a flow matched (not only the first, audit 3.2)
  and its country and AS, counted as allowed or blocked by the flow's
  verdict;
* **DNS**: a reader of Unbound's RPZ log (already written, unread) per
  category and source;
* **early drop**: a per-list counter in the XDP program (one map slot per
  list) instead of one per reason;
* **firewall rules**: the per-rule counters are not split across the
  objects of a rule; a rule's hits count for an object only when the
  object is the rule's only external data object, and the page says so.

Every number shows its source and date (DataSourceChip).

## E8. PreviewCard and DataObjectHeader in the guide first

**Decision.** Two new core components, specified in `docs/design/`
(component pages, states, keyboard, light and dark) before any page uses
them:

* **PreviewCard**: what it contains, source and date, size, your usage
  today, used by, and the one warning that matters (held back, stale,
  includes data centres). Opens on hover after 300 ms and on focus; pills
  become focusable; Escape closes, Enter opens the page. In pickers the
  card shows beside the highlighted option and follows the arrow keys.
  Data from `GET /api/v1/extdata/{key}/preview` (small, cached 60 s).
* **DataObjectHeader**: kind, health, publisher, licence, size, cadence,
  confidence; the header of every data object page.

## E9. Pages, routes and API

**Decision.** One page template, `#/data/<key>` (sections as in the
brief: what this is, content over time, breakdowns, entries, used by and
matches, changes in the last update); country and region pages add the
biggest networks, network kinds, the hosting warning and your traffic;
`#/data/lookup?q=` is the lookup page (address, network, domain or AS),
which replaces the panel on the sources list and the unused
`GET /api/ip/{addr}`.

API (all under the prompt 15 permission catalogue as resource
`extdata`, actions `view`, `export`, and `update` on the source to accept a
held-back version): `/api/v1/extdata`, `/{key}`, `/{key}/preview`,
`/{key}/entries?q=&type=&cursor=`, `/{key}/export?format=csv|json|plain`,
`/{key}/history`, `/{key}/history/{update}`, `/{key}/usage`,
`/{key}/matches?range=`, `/lookup?q=`. Every answer carries
`attribution` and `licence`; exports carry them in a header line.

## E10. The hosting warning and its exclusion

**Decision.** A rule that **allows** traffic from or to a location whose
hosting and cloud share is above 5 % shows the warning in the rule editor,
the rule table and the country card, with the one-click exclusion "Not
from: hosting networks". The exclusion is a new field on the rule's
location (`exclude_network_kinds`), rendered as one named nft set per
kind built from the index's AS ranges, shared by all rules (Q3). Kernel
memory of those sets is measured in the scale test.

## E11. Attribution wherever data shows

**Decision.** Each source's attribution text is shown next to its data:
the DataSourceChip on enriched values ("IP geolocation by DB-IP"), the
card, the pages, the lookup, exports, and an About page listing every
source with its terms. A test walks the UI and fails on enriched data
without its attribution.

## Order of work (after approval)

As in the brief: catalogue and record format (E1, E2) → history (E3) →
enrichment index, aggregates and lookup API (E4, E5) → derived references
and match counts (E6, E7) → PreviewCard and DataObjectHeader in the guide,
then in pickers and pills (E8) → data object pages (E9) → country and
region pages with the hosting warning (E10) → lookup page → enrichment
badges and attribution in traffic views (E11).

Tests: fixtures per source type (one per importer, upstream fields kept);
history and diffs including held-back and accepted versions and moves;
lookup in several lists and none; network kind and hosting share against
a fixture with known answers; the warning on a rule that allows a country
with data centres and the rendered exclusion set; card content and
keyboard; attribution wherever data appears; budget and latency at scale;
Playwright for every view against the drafts.

## Questions for approval

* **Q1 Network kind source.** Recommended: PeeringDB network type plus a
  curated hosting AS list, `unknown` otherwise (E5). Alternatives: only a
  curated list (less coverage), or only licensed databases (no answer
  without a key).
* **Q2 History of geo and ASN sources.** Recommended: per-country and
  per-AS summaries with moves (E3). Alternative: per-range rows with a
  cap (large, and a monthly file changes tens of thousands of ranges).
* **Q3 Hosting exclusion as a model field.** Recommended: a new location
  field `exclude_network_kinds` rendered as shared nft sets (E10).
  Alternative: a generated alias the rule references (visible as an
  object, but one more thing to keep in sync).
* **Q4 MaxMind integration.** Recommended: migrate its settings into an
  `mmdb` intel source on upgrade (key into the secret store) and remove
  the separate path and `/api/ip/`. Alternative: keep both.
* **Q5 Memory budget.** Recommended: 64 MiB resident for external data on
  a 1 GiB appliance, enforced by a scale test (E4).

## As built

* **E1, E2 (stage A).** `internal/extdata`: keys (`source:`, `list:` for an
  operator's URL-table alias, `ips:`, `region:`, `country:`, `as:`,
  `category:`), the catalogue entry and `GET /api/v1/extdata[?kind=]` and
  `GET /api/v1/extdata/{key}` under the permission resource
  `firewall.extdata` (view, export). Publisher, attribution, description
  and false-positive note of every well-known source are curated in
  `internal/intel/catalog.go`, and a test fails on an entry without them.
  Records keep `fam`, `first`, `st` and up to eight extra fields; what a
  file says of itself (Spamhaus's build time and terms, AWS's and Google's
  sync token and date) is kept on the source's status. The records file has
  a format version in its first line; a file of an older format is fetched
  again at once. Feodo Tracker is read from its JSON blocklist (family,
  port, status, first seen; same terms). URL-table aliases have the key
  `list:` rather than `source:`, since they are no intel source.
* **E3 (stage B).** The intel store reports every attempt that read a
  version (`Store.OnUpdate`): applied with the entries added and removed
  (lists; 20,000 kept, the rest counted per category or service),
  unchanged, held back (empty, under half, over four times the last good;
  its file kept as `held.jsonl.gz` until a good version comes or it is
  accepted) or failed. Reference sources are summarised per country and
  per AS by walking both versions' ranges together, with moves per
  from/to pair and up to 50 examples. The engine keeps it in SQLite
  (`extdata_update`, `extdata_change`, 90 days). A cluster member does not
  apply the bounds to the leader's records: the leader judged them.
  `GET /api/v1/extdata/{key}/history[/{update}]`, and
  `POST /api/v1/extdata/{key}/accept`, which needs update on the source
  and is audited as `extdata_accept_held`.
* **E4, E5 (stage C).** `intel.Enrichment`: the country and AS sources
  painted into one table of ranges that do not overlap (the lowest
  priority number wins), with the source of each facet, per-country and
  per-AS aggregates (ranges, IPv4 addresses, IPv6 /48s, IPv4 per network
  kind, a country's ten biggest networks). The store rebuilds it in the
  background when a reference or network table changes. Budget test: 2.2
  million ranges take 51 MiB and a lookup 132 ns (limits 64 MiB, 5 µs).
  *Closed 2026-11-27:* once the enrichment is built, the per-source
  country and AS tables keep only their names and counts; lookups and the
  `country:` and `asn:` selectors (a selector naming a source takes the
  ranges where that source answered) read the enrichment, so it is the one
  resident copy of the reference data. A rebuild and an update's history
  read the tables from their files for as long as they take.
  `GET /api/v1/extdata/lookup?q=` answers an address, a network, a domain
  or an AS with the facets and their sources, the network kind and why,
  every threat list checked and the attribution of every source shown.
  *Closed 2026-11-27:* the names of an address come from the resolver's
  own answers (dnstap), kept a day for up to 100,000 addresses: the
  answer to a reverse query a client made, and the names clients resolved
  to the address. Never a live query. Country and AS entries carry their totals.
* **Q1 changed in building (2026-11-27).** PeeringDB's Acceptable Use
  Policy allows storing its data only for Internet operational purposes
  and forbids passing it on in bulk, so PeeringDB is an offered catalogue
  source, never a default: its entry carries the terms, which the console
  asks the operator to confirm. Network kind comes from the cloud
  providers' AS numbers and published ranges, a curated list of hosting AS
  numbers (`intel.HostingASNs`, each with its reference), PeeringDB's type
  when the operator turned it on, and the hosting flags of licensed MaxMind
  or IPinfo databases; everything else is `unknown`.
* **E6 (stage D).** Intel aliases' `source:<name>` selectors become
  `source:<uuid>` once (`MigrateIntelSelectors`, run with the other model
  migrations); filters match a source by ID or, as written before, by
  name. `extdata.BuildUsage` derives, from the current model and never
  stored, which objects use each key: intel and GeoIP aliases' entries,
  rule locations (a region's countries count through the region), regions'
  countries, DNS filtering's and the IPS's categories; a source is used by
  whatever uses its category. `GET /api/v1/extdata/{key}/usage` lists them,
  only those the caller may read.
* **E7 (stage D).** `extdata_match(key, day, source, blocked, allowed,
  dns_blocked, early_dropped)`, 90 days, filled by the engine and added to
  the store every minute: every flow once a day as allowed, by its remote
  public end (every list it is on, the list's category, its country and
  AS); every logged packet by its rule's action; every name Unbound's
  response policy refused (`rpz: applied [testudo-block]` in its log,
  followed from the end) as DNS-blocked. `GET
  /api/v1/extdata/{key}/matches?range=7d|30d|90d` adds the rules whose only
  external data object the key is, with their hits since applied.
  The open points of the first build, closed on 2026-11-27: *Early
  drop:* the XDP program's list entries carry their list's
  number and a per-CPU counter per list (up to 256) counts the drops; the
  stage makes one list per selector of an intel alias, per country of a
  GeoIP alias and per URL table, keyed by its data object, and the engine
  adds the counters' growth to `early_dropped` every minute. A network on
  several lists counts for the first. *Rules without logging:* a rule that matches
  on exactly one external data object (a country, a region, an AS, or what
  one list it names selects) and does not log is counted from its nft
  counter instead, the growth per minute added to the day as blocked or
  allowed (`rule_counters`). Units differ by who counted: flows are
  connections, the firewall log and the rule counters packets, DNS
  answers.
* **E8 (stage E).** PreviewCard and DataObjectHeader are specified in the
  design system (`components/PreviewCard`, `components/DataObjectHeader`).
  `GET /api/v1/extdata/{key}/preview` serves the card (contents, freshness,
  today's matches, used by as far as the caller may read, the one warning:
  held back, failed, stale or data centres above 5 %), its parts cached a
  minute. `previewcard.js` attaches the card to every element with
  `data-extkey`: 300 ms after hover, at once on focus, Escape closes, Enter
  opens `#/data/<key>`. The rule table's location pills (countries,
  regions, AS) carry their keys, and the ObjectPicker shows the card beside
  a highlighted region, source or operator list. Browser test:
  `tests/e2e/specs/extdata.spec.mjs`. DataObjectHeader is built with the
  pages (stage F).
* **E9 (stage F).** Pages in Objects › Dynamic lists, tab External data:
  the catalogue (`#/data`, grouped by kind, each with publisher, entries,
  last update and health), one page per data object (`#/data/<key>`:
  DataObjectHeader with Look up, Export, Edit and Accept held-back
  version; a country's or AS's breakdown with network kinds, the
  data-centre warning and the biggest networks; the updates and the
  changes of the last one; used by; matches in 30 days; the entries,
  searched and paged) and the lookup (`#/data/lookup?q=`), which the
  sources list's lookup now opens. API: `GET /api/v1/extdata/{key}/entries`
  and `/export` (plain, csv, json, stix21; attribution and licence in
  `X-Attribution` and `X-Licence` and a first comment line), export needing
  `firewall.extdata:export`, which every built-in role that reads has. A
  catalogue source with terms (PeeringDB) is added only after the operator
  confirms them.
* **E10 (stage G).** A rule's location has `exclude_network_kinds`
  (hosting, cloud, access, business, education), applied whatever its
  mode: the rule matches outside one shared set per kind (`nk4_<kind>`,
  `nk6_<kind>`), declared once whatever rules use it and filled by the
  engine from the enrichment (the kind's AS ranges; for hosting also the
  ranges a licensed database flags; for cloud also the providers'
  published ranges). The rule table flags an allowing rule whose country or
  region has more than 5 % hosting and cloud ("Includes data centres") with
  the one-click fix, and shows the kinds a rule leaves out; the country
  page and the PreviewCard warn as well. *Closed 2026-11-27:* the rule
  editor shows the same warning under a side's locations while the rule
  is edited, with "Leave them out", which ticks hosting and cloud.
  *Measured 2026-11-27* (`TestNetworkKindSetsMemory`, in
  `scripts/scale-tests.sh`): hosting and cloud with 100,000 IPv4 and
  50,000 IPv6 networks each, none of them adjacent, load in 1.5 s and take
  52 MiB of kernel memory charged to the loading cgroup, about 180 bytes
  per network; 14,000 networks take 2.3 MiB.
* **E11 (stage H).** `GET /api/v1/extdata/attribution` names the
  reference sources that answer countries and networks, every enabled
  source with its publisher, licence and attribution, and what is built in
  (the IEEE OUI registry, IANA's special-purpose ranges). The flows and the
  logged packets say under their tables where their countries and networks
  come from, with a link to the About page (`#/data/about`); the card, the
  pages, the lookup and the exports carry the attribution of what they
  show. A browser test walks these views and fails on one without it.

* **Q4 (2026-11-27).** The first start of this build moves an enabled
  MaxMind integration of node settings into intelligence sources
  (`engine.migrateMaxMind`, after the other model migrations): one `mmdb`
  source per edition (GeoLite2-Country and GeoLite2-ASN unless editions
  were named), from MaxMind's download URL, with a basic credential of the
  account ID whose value is the old licence key, copied inside the secret
  store, and the refresh of the old setting. The setting is switched off;
  one without an account ID or key is switched off with a log line, and its
  databases are uploaded to an mmdb source from then on. The node settings'
  MaxMind fields are read-only and kept for older snapshots. Gone: the
  separate enricher, its cache, the `geoip2-golang` dependency and
  `GET /api/ip/{addr}`; devices, the TUI and "new destinations" ask the
  enrichment (`Engine.GeoOf`). Test: `TestMigrateMaxMind`.
