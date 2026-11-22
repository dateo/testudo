# ADR 0012: Discovery scans are jobs in /api/v1

Status: proposed, 2026-11-22.

## Context

An nmap scan today is one request to `/api/device/nmap-scan` that blocks
for up to five minutes (`internal/web/connect.go`), reports through a
toast and folds its hosts into the device inventory without a record of
the scan. Nothing shows progress, nothing can cancel it, and leaving the
page loses the answer. The coming TUI and CLI need the same operations.
Other long work (feed refreshes, imports, applies, captures, backups) has
the same problem ([feedback audit](../webui-feedback.md)).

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
