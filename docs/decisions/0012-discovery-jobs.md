---
type: Architecture Decision
title: "ADR 0012: Discovery scans are jobs in /api/v1"
description: "An nmap scan today is one request to /api/device/nmap-scan that blocks for up to five minutes (internal/web/connect.go), reports through a toast and folds its hosts into the device inventory without a record of the scan."
status: stable
tags: [decisions, architecture-decision]
timestamp: "2026-11-23T09:12:48Z"
generated: { by: docs-agent/1, at: 2026-11-23T09:12:48Z }
---

# ADR 0012: Discovery scans are jobs in /api/v1

Status: accepted, 2026-11-22.

## Context

An nmap scan today is one request to `/api/device/nmap-scan` that blocks
for up to five minutes (`internal/web/connect.go`), reports through a
toast and folds its hosts into the device inventory without a record of
the scan. Nothing shows progress, nothing can cancel it, and leaving the
page loses the answer. The coming TUI and CLI need the same operations.
Other long work (feed refreshes, imports, applies, captures, backups) has
the same problem ([feedback audit](../references/history/webui-feedback.md)).

## Decision

**A small job runner in the engine**, used by scans first and by every
long task after:

* `Job{ID, Kind, Title, Actor, Started, Ended, State (queued, running,
  done, failed, cancelled), Progress {Done, Total, Unit, Percent, ETA},
  Result {Summary, Link}, Error}`; kept in memory while running and the
  last 200 in SQLite (`jobs` table) per node.
* `GET /api/v1/jobs[?kind=&state=]`, `GET /api/v1/jobs/{id}`,
  `DELETE /api/v1/jobs/{id}` (cancel); progress also on the live stream
  (`jobs` part of the snapshot), so the activity centre needs no polling.
* A job's context is cancelled by DELETE; the runner kills the process
  group of anything it started.

**Discovery under `/api/v1/discovery`:**

* `POST /scans {target, profile, ports?}` → 202 with the job; `GET
  /scans`, `GET /scans/{id}`, `DELETE /scans/{id}`; `GET
  /scans/{id}/results`; `GET /scans/{a}/compare/{b}`.
* `GET /devices`, `GET /devices/{key}` (key: MAC when globally
  administered, else the address); `POST /devices/{key}/probe` (the
  old per-device port check).
* Targets: address, CIDR (at most /16), interface or zone (resolved to
  their subnets on this node). Profiles map to fixed nmap arguments
  (`-sn`; `--top-ports 100`; `-sV`; `-O`; `-p <list>`), never to
  operator text; `-oX -` and `--stats-every 2s` give results and
  progress.
* OS detection needs raw sockets: that profile runs through the
  privileged helper's runner like the other audited commands; the rest
  runs unprivileged as today.
* Rights: `discovery:read` to see, `discovery:write` to scan; every scan
  is an audit record (who, target, profile). Limits: one scan per node at
  a time, ten per user per hour (429 with Retry-After).
* Results are stored per scan (SQLite `scan_results`, 30 days); the
  comparison and the status against the model (new, known host, changed,
  gone) are computed on read against the current model.
* Scheduled scans are `scan_schedule` model objects (target, profile,
  interval, node), run by the node they name; their runs are jobs like
  any other.
* The old `/api/device/*` paths stay as thin aliases for one release.

## Consequences

* The scan survives navigation and shows in the activity centre; the
  result view can compare scans and feed "convert to host".
* One more SQLite table set per node; bounded by count and age.
* A new kind (`scan_schedule`) and, for auto-adoption, `adoption_rule`;
  additive.
* Without nmap, `POST /scans` answers 503 with `{"missing": "nmap"}`; the
  UI shows the dependency empty state. Passive discovery is unchanged.

## As built (runner, 2026-11-22)

* `internal/jobs`: `Runner.Start(ctx, Spec{Kind, Title, Actor, Area,
  Cancellable}, fn)`; a job keeps the request's values but not its end.
  `Handle.Progress(done, total, unit, step)` gives percent and ETA. A
  panic ends the job as failed. A job left running by a restart shows as
  failed. The last 200 are kept in memory and in SQLite (`jobs`, one JSON
  row each).
* Sight: the one who started a job sees it, and so do readers of its
  `Area`; writers of the area may cancel it. The live stream carries
  only `jobs: {rev, running}`, so the shared snapshot reveals nothing a
  viewer may not read; the console asks `GET /api/v1/jobs` when `rev`
  changes.
* The first job is the existing nmap scan (`/api/device/nmap-scan`, area
  `discovery`): the request waits for it as before, but the scan goes on
  when the page is left and can be stopped from the activity centre.
  Progress from `--stats-every` and the `/api/v1/discovery` endpoints come
  with the discovery step.

## As built (scans, 2026-11-23)

* Profiles: ping (`-sn`), quick (`--top-ports 100`), services (`-sV
  --version-light`), os (`-O`, needs raw sockets: it fails with that
  reason when the scanner has none; the privileged runner is not used
  yet), ports (`-p` with a checked list). Progress from `--stats-every
  2s`; a stop kills nmap's process group.
* Targets: an address or a network up to /16 (IPv6 /112); an interface
  by its device name, scanned as its IPv4 networks on the node (its IPv6
  networks are a /64, too large to sweep); `zone:<name>`, the IPv4
  networks of the zone's interfaces on the node. At most a /16 in all; a
  schedule resolves its target at each run, and the scan records the
  networks it covered.
* The routes are `/api/v1/scans` and `/api/v1/scan-profiles`, not
  `/api/v1/discovery/...`: `/api/v1/discovery/scans/{id}` has the shape of
  the generic `/api/v1/{plural}/{id}/used-by`, which Go's router refuses
  as ambiguous. A result is compared with the scan before of the same
  target, or with any finished scan as `GET /api/v1/scans/{id}?against=
  {other}` (422 for the scan itself or one not finished); the console
  offers Compare with on a result and Compare on two selected scans. The
  device endpoints are not built yet.
* `scan_schedule` (node scope: the node runs it): target, profile, ports,
  every (at least 1h). The engine looks once a minute, runs one due
  schedule as the actor `schedule:<name>` and waits while another scan
  runs. Under Devices → Schedules.
* After each scan a host of the model that opened a port since the scan
  before, or whose hardware address answers at another address, raises
  a warning. "Not seen for N days" and `adoption_rule` are not built.
* Results are in SQLite (`scans`, `scan_hosts`) for 30 days; each scan is
  in the audit; the built-in operator role got `discovery:write` (an
  existing model keeps its stored operator role as it is).
