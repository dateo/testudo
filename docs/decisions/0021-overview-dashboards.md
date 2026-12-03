---
type: Architecture Decision
title: "ADR: the overview dashboards (prompt 8, step 2)"
description: "How the overview dashboards keep and draw their series: a pure-Go ring-file store (internal/tsdb) in three tiers, sized for the smallest appliance, with a wall mode behind a pairing-code token."
status: stable
tags: [decisions, architecture-decision]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# ADR: the overview dashboards (prompt 8, step 2)

Status: **approved 2026-11-24** (all of O1–O7; smallest appliance 2 vCPU, 2 GB RAM, 16 GB disk; wall mode with the pairing-code token; the Dashboard entry is renamed Overview). Context: [audit.md](../references/audits/dashboards-audit.md)
and the artboards beside it. Each decision names what it costs and what it
rules out. Nothing is built until these are approved. What was built,
and where it differs, is under [As built](#as-built-2026-11-24).

## O1. Metrics store and retention

**Decision.** A new pure-Go package `internal/tsdb` keeps the series the
overviews draw in fixed-size ring files under `<storage>/tsdb/`: one file
per series and tier, three tiers, 1 minute for 48 hours, 5 minutes for 30
days, 1 hour for 13 months (each point: minute offset, average, maximum;
12 bytes). A series is identified by name and labels (`site`, `node`,
`zone`, `iface`, `gateway`, `tunnel`, `rule`, `service`), capped at 2,000
series per node; a new series beyond the cap is refused and counted, never
evicting an old one silently. Collectors already running (bandwidth,
conntrack, firewall counters, probes, WireGuard samples, log counts) feed
it through one `Record(name, labels, value)` call; tiers are filled by
rolling up on write, not by a background job.

One endpoint, `GET /api/v1/metrics?series=&scope=&from=&to=&step=`,
answers lines like today's `/api/series` and never sends more than 1,000
points a line (the step is raised to fit). Labels outside the caller's
scope permissions are filtered on the server. A cluster's leader asks
members for their series over the cluster API when the scope is a site or
all sites; each member answers for itself.

The existing `series` table and `/api/series` stay until every chart reads
`/api/v1/metrics`, then go (one release later).

**Why.** Bounded size from day one (≈ 116 MB on a busy branch, audit §4)
instead of a SQLite table that grows with every series and adds write
load; no cgo, no external database; reads touch only the tier asked for.

**Costs / rules out.** No ad-hoc queries over raw points older than 48
hours; no high-cardinality series (per host, per flow): those stay in the
log store and flows.

## O2. Baselines and anomalies

**Decision.** `internal/anomaly`:

* **Baseline** per series and weekday-hour from the last four weeks of the
  5-minute tier: median and the 10th and 90th percentile, recomputed
  hourly for the hour just ended. A series with less than two weeks of
  history has no baseline; its panels say "Collecting since …" and it
  raises no anomaly. The existing probe rollups (EMA per target and
  weekday-hour) are replaced by this for the probes, so there is one
  baseline everywhere.
* **Anomaly**: a series outside its band by more than a per-series
  threshold (a factor of the band width, default 3) for longer than a
  minimum duration (default 10 minutes; 2 for loss and tunnels). Severity
  from the size of the deviation and the scope affected (one interface,
  a site, all sites). Absolute rules stay beside it for what has a limit
  (session table 90 %, disk 90 %, certificate expiry).
* **Grouping** against alert floods: alerts sharing source, target and a
  30-minute window join one anomaly with a count ("18 alerts grouped");
  an open anomaly absorbs new alerts on the same series instead of opening
  another; a series that opened and closed three times in a day is marked
  flapping and its minimum duration doubles.
* **Feedback**: "Expected" (with a reason or a linked change set), "Not
  caused by this", "Useful" and "Noise" adjust that series' threshold and,
  for "Expected" with a schedule, add a quiet window; each decision is an
  audited, reversible record (who, when, before, after).
* Endpoints: `GET /api/v1/anomalies` (state, scope, range), `GET
  /api/v1/anomalies/{id}`, `POST …/{id}/acknowledge|expected|assign|mute`
  (mute with an expiry), `POST …/{id}/feedback`; live updates as a part of
  the existing live snapshot (`anomalies_rev` plus the open list).

**Acceptance check.** A recorded week of a healthy site's series (kept as
a test fixture, recorded from the dev appliance, no addresses in it)
produces at most a handful of anomalies a day; a known noisy series (Wi-Fi
signal) produces none after grouping.

**Costs / rules out.** No machine-learning model; the band is explainable
in one sentence on the inspector ("usual for Monday 14:00 is 150–260").
Two weeks of silence after install.

## O3. Change correlation

**Decision.** For every anomaly, the change sets applied on the same site
in the 15 minutes before its start (configurable per anomaly kind) are
candidates, ranked by overlap between the objects they touched and the
anomaly's labels (same rule > same zone > same interface > same host >
same site). The inspector shows the top one as **Likely cause** with its
diff and the words "likely", never certainty, plus "Expected: caused by
#N" and "Not caused by this". "Roll back #N" appears only when #N is still
the latest change for every object it touched (the existing revert
checks this) and the user may write those objects.

**Costs / rules out.** No correlation with changes outside Testudo (a
provider's maintenance) unless entered as a maintenance window.

## O4. New, gone and changed

**Decision.** Hourly snapshots (and one at every change) of
inventory-like state into `<storage>/inventory/` as compressed JSON per
kind: devices (MAC, address, class), hosts' observed addresses, listening
services seen, neighbours and peers, tunnels, intel feeds with record
counts, certificates, and destination countries and ASNs seen in flows.
`GET /api/v1/changes/since?t=&scope=` diffs the snapshot at `t` against
now and answers New, Gone and Changed with each item's source and link.
**Since your last visit**: the time a user last opened the Overview, kept
server-side per user (preferences store), with "Mark all as seen". Kept
30 days; the diff for an older `t` says it reaches back only so far.

**Costs / rules out.** Hourly granularity for "new" (a device that came
and went within the hour is in the device log, not here).

## O5. Overview definitions as data

**Decision.** Each overview is a definition, not a page:
`internal/overview/defs/<area>.json`, embedded, declaring the question,
the attention sources, exactly four KPIs (metric, unit, baseline or limit,
link) and at most two panel rows (kind, query, span, height). The schema
is a Go struct (validated in tests: four KPIs, spans adding to 12, every
link a known route) and published in `ui.json` so the TUI can render the
same definitions as text later. The server answers one request per
overview, `GET /api/v1/overviews/<area>?scope=&range=`, with the four KPIs
and their baselines, the attention items and every panel's data; the
console's `OverviewPage` renders it, and live updates arrive through the
live store. Adding an area means adding a definition and, where the data
is new, its query; no new page code.

The Dashboard entry becomes **Overview** (audit D1) and its page is the
Home definition plus the quiet state; the old Dashboard cards go.

**Costs / rules out.** A panel kind that is not in the template's set
(timeseries, bars, table, list, matrix, sankey, map, status grid) needs
the template extended first, then the guide.

## O6. Wall mode authentication

**Decision.** `/console/wall` (and `?wall=1` on the Overview) runs with
either a session of a user whose role has only read permissions, or a
**wall token**: a new object kind `wall_display` with a name, the scope it
may show, the overviews it rotates through, and a secret shown once
(stored hashed in the secret store, like API tokens). The token is sent
as a cookie set by `/console/wall/pair?code=…` after an admin enters a
pairing code shown on the display, so it never sits in a URL or a
screenshot. A wall session can only read the overview endpoints and the
live stream for its scope, is refused everything else, cannot be an
admin session (an admin opening `/console/wall` is asked to pair a
display instead), and is listed and revocable under Users &
authentication.

**Costs / rules out.** No wall over a plain admin login; a public
read-only URL is not offered.

## O7. Temporary filter rules

**Decision.** `FilterRule` gains an optional `ends_at`; the renderer
leaves an ended rule out at the next apply after its end, and the rule
stays in the model, disabled and marked "Ended", until someone deletes
or extends it. A schema version step migrates nothing (the field is
optional). Shown on the Firewall overview ("expiring temporary rules")
and in Coming up.

## As built (2026-11-24)

All seven decisions and the morning summary are built, in the order
below. Where the build differs from the text above:

**O1.** One ring file per series holds all three tiers; a slot is 16
bytes (bucket, average, maximum, count). Fed by the Prometheus gauges as
they are and counters as `<name>_per_second`, the probes (latency, loss,
jitter) and the host's CPU, memory and disk, written on every record; the
old `series` table was imported once (`<storage>/tsdb/imported`). Not
built: the leader asking members for their series (a site or all-sites
scope answers for the node serving the request), filtering labels by the
caller's scope, retiring `/api/series`.

**O2.** The band is computed from the 5-minute tier when a series is
checked (every minute), not cached hourly. Minimum durations are per
watch (10 minutes by default, 5 and 2 for the watches that need it),
doubled for a flapping series. Decisions are one endpoint,
`POST /api/v1/anomalies/{id}/{action}` (acknowledge, expected,
not-caused, useful, noise, assign, mute with an end, undo); "Expected"
makes that weekday and hour quiet for the series (there is no schedule
to enter). Not built: anomalies in the live
snapshot (the list asks again), the recorded week as a test fixture, and
replacing the probes' EMA baselines, which the Network quality grade
still uses.

**O3.** As written; a cause needs a score of 3 or more, so a change that
only shares the site is not offered.

**O4.** Kinds kept: devices, the services they listen on, WireGuard and
IPsec tunnels, certificates, intel feeds, destination countries and
networks. Snapshots are hourly and two minutes after the start, not at
every change. Not built: hosts' observed addresses, neighbours and
peers, the `scope` parameter.

**O5.** Definitions for Home, Compare sites and the 22 areas; Home keeps
three panel rows (audit D11), every other definition is held to two by
the definition check. Thirteen sources the node does not collect yet
answer as "not collected yet" and never with a made-up figure:
`notyet:denied_reasons` (Zero-trust access), `dhcp_pools`, `dns_stats`,
`top_domains`, `categories` (DNS, Guest access), `guest_online`,
`guest_bw`, `backlog` (Integrations), `lb_metrics`, `intel_matches`,
`nat_reach`, `setup_rate` (Sessions). Not built: the definitions in
`ui.json` for the TUI, checking every link against the known routes.

**O6.** As written. The wall cookie reads `GET /api/v1/overviews/<area>`
of the display's overviews only; the live stream stays closed to it (the
snapshot is not narrowed to a scope), so a wall asks again every 30 s.
The display's site is forced as the scope (see O1 for what a scope
answers today). A read-only session's wall shows the Overview alone. The
pairing code is eight characters without look-alike letters, good for
ten minutes, bound to the screen by a nonce cookie and handed over once;
the secret is stored as a SHA-256 hash in the `wall_display` object
(like an API token's) and never shown. Covered by
`scripts/ui-wall.mjs` and `internal/web/walls_test.go`.

**O7.** The rule stays enabled in the model; the renderer leaves it out
once `ends_at` has passed, and the engine loads the rules again within
30 s of the end. The rule table marks it "Ends …" or "Ended"; the
Firewall overview's attention line and Home's Coming up name it.

**Morning summary.** Node settings, group Morning summary: Send at, mail
(recipients, server, user, a credential, sender) and webhook (address
and a credential). The leader sends the Overview's last 24 hours as text
(and as JSON to the webhook) within 30 minutes of the time, once a day;
Integrations has Send now.

**Not built from the brief yet:** per-user layout and pinning panels to
the Overview through the preferences API; role-based default layouts;
Roll out now on Compare sites (audit D10); screenshots of every overview
in every state next to the artboards; a keyboard walk of the overviews.

## Order of work (after approval)

1. O1 metrics store and `/api/v1/metrics`; collectors moved onto it.
2. O5 template (`OverviewPage` in the guide first), definitions, the
   overview endpoint; Overview (Home), quiet state, Sites.
3. O2 baselines, anomalies, grouping, feedback.
4. O3 correlation and the inspector.
5. O4 new/gone and "since your last visit".
6. Area overviews in the prompt's order, each with its derived data.
7. O6 wall mode.
8. Morning summary (e-mail or webhook, the quiet state's content).

## Questions for approval

1. Approve O1–O7 as written, or name the ones to change.
2. The smallest supported appliance for the storage budget (assumed: 2
   vCPU, 2 GB RAM, 16 GB disk).
3. Wall mode: the pairing-code token (O6), or only read-only user
   sessions for now.
4. Rename the Dashboard entry to Overview (O5, audit D1).
