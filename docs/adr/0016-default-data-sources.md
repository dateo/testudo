# ADR 0016: Default data sources, first run and an offline bundle

Status: accepted, 2026-11-22. Builds on ADR 0010 (intel source model).

## Context

A fresh install seeds only roles; country, ASN, cloud service,
known-bad tags, service names and NIC vendors stay empty until someone
adds sources by hand, and the charts that use them stay empty with them.
The catalogue (`internal/intel/catalog.go`) already lists 25 sources. The
brief asks for data from the first minutes, without changing what the
firewall blocks, with reviewed licences, an opt-out and an offline path.

## Decision

**Seeding.** At first start, and on each start after, the engine (on
the cluster leader) creates the `intel_source` objects of the default
set that the **seed ledger** has not offered yet, in one commit by
`system` with the note "system defaults", each marked `made_with:
defaults/<name>@<release>`. The ledger is a model singleton
(`data_defaults`: `mode` all/reference/none, `offered` names with the
release that offered them). A default the operator deleted or disabled
is in `offered` and is never created again; a default new in a later
release is *offered* (a card under Settings → Data), not created, unless
`mode` says otherwise at first start.

**Data, not enforcement.** Seeding creates sources only: no rule, no
alias a rule uses, no IPS drop policy, no DNS block. A test asserts the
seeded model renders the same firewall as an empty one.

**The default set, by licence status** (checked 2026-11-22; to be
re-checked against each provider's page before the release that ships
it):

| Source | Licence / terms | Keyless | Default |
| --- | --- | --- | --- |
| DB-IP country lite, ASN lite | CC BY 4.0, attribution "IP Geolocation by DB-IP" | yes | enabled; bundle |
| iptoasn | PDDL 1.0 | yes | enabled; bundle |
| AWS, Google, Google Cloud, Microsoft 365, GitHub, Fastly, Cloudflare ranges | published for customers' firewalls; no redistribution terms stated | yes | enabled; not bundled |
| Tor exit list | published by the Tor Project | yes | enabled |
| Spamhaus DROP v4/v6 | free; credit to The Spamhaus Project when used in a product; no more than one fetch per hour; commercial use not stated | yes | enabled, with the credit; not bundled |
| abuse.ch Feodo Tracker | CC0; plain download still keyless per recent reports | yes | enabled |
| abuse.ch URLhaus | keyless exports answer 410 since 2025 | **no** | keyed (credential flow) |
| IANA service names and ports | IANA/IETF licensing statement of 2021 for protocol registries | yes | enabled; bundle |
| IEEE OUI registry | public download; blocks some default user agents; redistribution not stated | yes, with an identifying User-Agent | enabled; not bundled until redistribution is confirmed |
| ET Open rules | GPLv2 / BSD by SID range; used by Suricata as a separate process | yes | enabled when the IPS is installed; not bundled |
| ET compromised IPs | tier (Open or Pro) unclear | yes | enabled as data (threat lists only in mode *all*) |
| CINS Army, blocklist.de, FireHOL level 1, StevenBlack | free / aggregated / MIT; lower confidence or categories | yes | enabled as data with their confidence (threat and category lists only in mode *all*) |
| GeoLite2, IPinfo lite | account and key | no | recommended with the credential flow |

Licence and attribution are fields of the source and show on the source,
next to the data they enrich and on the About page.

**Decided 2026-11-22**: Testudo is a non-commercial open-source project
today, so every keyless source whose terms allow free use is enabled
and kept locally: each is fetched once per refresh interval (never more
often than its provider asks, by the cluster leader only) and served to
the node and its members from the local copy. Operators who run Testudo
commercially are responsible for the terms of the sources they keep on;
each source shows its licence. This choice is revisited if Testudo is
ever distributed commercially.

**First run and opt-out.** The first-run step lists each source (from
where, about how big, how often) with a switch and the choice
*all / reference only / none*; the same list lives under Settings → Data
& first run. Unattended installs pass `--default-data
all|reference|none` (or the setting in the install file); *reference*
leaves out the threat lists.

**Downloading.** Each fetch is a job (ADR 0012), staggered over the first
minutes, through the box's own resolver and proxy (ADR 0015), with ETag
and If-Modified-Since, exponential backoff and each provider's limit as
the minimum refresh. In a cluster the leader fetches and publishes the
result to the members over the cluster transport (content-addressed,
like the secret store's replication); members do not each hit the
provider.

**Sanity checks** before a new version replaces the last good one: it
parses; its record count is within bounds of the last good (by default
no more than 50 % smaller or 300 % larger); signatures or checksums
where the provider offers them. A failed check keeps the last good
version and raises a finding on the source.

**Offline bundle.** A release artefact `testudo-data-<release>.tar.zst`
with `manifest.json` (per file: source, licence, attribution, retrieved
at, SHA-256) signed with the release key (Ed25519, verified in pure Go).
Contents: only what may be redistributed (today: DB-IP lite, iptoasn,
IANA registry; OUI once confirmed). Imported in the UI or with
`testudo data import <file>`; it seeds the same sources with the bundled
content and leaves them fetching if the box later gets a connection.

**Service names.** The hard-coded map in `internal/services` becomes a
built-in read-only source: the IANA registry plus a curated overlay of
application names; precedence bound services, custom services, overlay,
IANA. Built-ins stay clonable.

## Consequences

* New singleton kind `data_defaults`; additive.
* `urlhaus-*` catalogue entries become keyed.
* Redistribution in the offline bundle stays limited to data whose terms
  allow it; the OUI registry joins once that is confirmed.
* A release step builds and signs the bundle.
