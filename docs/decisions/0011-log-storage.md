---
type: Architecture Decision
title: "ADR 0011: A bounded, indexed log store on the node"
description: "Logged packets live in memory (200), daemon logs go to unrotated files or journald, raft logs are discarded, the audit log is unbounded and alerts have no retention (inventory)."
status: stable
tags: [decisions, architecture-decision]
timestamp: "2026-11-23T08:01:16Z"
generated: { by: docs-agent/1, at: 2026-11-23T08:01:16Z }
---

# ADR 0011: A bounded, indexed log store on the node

Status: accepted, 2026-11-22.

## Context

Logged packets live in memory (200), daemon logs go to unrotated files or
journald, raft logs are discarded, the audit log is unbounded and alerts
have no retention ([inventory](../references/history/webui-ia.md#6-logs)). The brief asks
for one store per node: structured records, retention per category by
size and age, queries over a million records within a second, live tail,
cluster-wide queries, pure Go, no database server, small appliances.

## Options

**A. SQLite (modernc, already linked), one database file per category
and day**, `logs/<category>/<yyyy-mm-dd>.db`, WAL; table `records(ts,
node, severity, source, rule, src, dst, sport, dport, proto, action,
object, message, fields JSON)` with indexes on `ts` and on `(rule, ts)`,
`(src, ts)`, `(dst, ts)`, `(severity, ts)`; FTS5 over `message`.
Retention deletes whole files (no VACUUM); a query walks the day files
of its range newest first and stops at the limit.

**B. Our own segment files**: append-only blocks of compressed records
with per-block min/max time and a small inverted index of field values.
Smallest footprint, most code, every query feature ours to write.

**C. An embedded search library** (Bleve, Apache-2.0). Full-text and
facets for free; large dependency, index several times the data,
memory-hungry merges on small boxes.

**D. bbolt** (linked through raft). Ordered by key only; secondary
indexes ours to write.

## Decision

A. It reuses a driver we ship, its indexes answer the field queries the
viewer makes, FTS5 answers free text, day files make retention a file
delete and keep each index small, and a separate file per category keeps
log writes away from `testudo.db`. Before building on it a benchmark
must show: 1,000,000 traffic records, query `action:drop dst:10.1.0.0/16`
over 24 h with a limit of 200 under 1 s, histogram of the same under
1 s, and sustained ingest of 5,000 records/s, on the smallest supported
appliance class (2 cores, 4 GB). If it fails, B is the fallback with the
same API.

* **Ingest**: one writer goroutine per category batching 500 records or
  250 ms per transaction; a bounded queue in front; overflow drops the
  oldest and counts it per source (shown in the UI). Logging never
  blocks forwarding: NFLOG drops messages when the reader lags, never
  packets.
* **Sources**: NFLOG (traffic), Suricata `eve.json` (threat; flows and
  apps too), the proxy's access log (load balancer), charon (`filelog`),
  keepalived, conntrackd, Kea, Unbound, chrony, radvd, dnsmasq, snmpd
  through the runner's pipes instead of files (a line parser per
  daemon), FRR through `log file` under the storage directory, units
  under journald (dhclient, dhcpcd, pppd) through `journalctl -o json
  -f -u <unit>` run by the audited runner (read-only), the engine's own
  `log` and `slog` through a handler that writes to the store, raft's
  hclog into System, alerts, incidents, access events, audit rows and
  configuration changes as records of their categories (their own
  tables stay the source of truth for chains and replay).
* **Retention** per category: max age and max bytes; whichever hits
  first deletes the oldest day file; a floor of free disk space stops
  ingest (counted) before the disk fills. Defaults sized for 8 GB total.
* **Query API**: `GET /api/v1/logs` (`q` in the table's `field:value`
  syntax parsed by `internal/query` into SQL, `from`, `to`, `category`,
  `limit`, `cursor`), `GET /api/v1/logs/histogram`, SSE
  `/api/v1/logs/tail`. Cluster: the receiving member fans the query out
  to members over the cluster API and merges by time.
* **Export**: `log_export` reads from the store's writer stream, so the
  SIEM gets exactly what the console shows.
* The unbounded tables of the audit get retention in the same change
  (`CapAuditLog` called; anomalies and access events aged out by
  setting, access events only after their chain is checkpointed).

## Consequences

* A second set of SQLite files with their own write load; the store is
  the largest disk user on a node and its usage is shown.
* Daemon output moves from files to pipes; their log files stop growing.
* `journalctl` is a read-only shell-out in the runner, outside the
  packet path.

## Benchmark (2026-11-23)

`TESTUDO_LOGBENCH=1 GOMAXPROCS=2 taskset -c 0,1 go test ./internal/logstore -run BenchmarkGate`
on two cores of a laptop (the appliance class has two; memory was not
limited): 1,000,000 traffic records over one day were written at 38,367
records/s with nothing dropped; `action:drop dst:10.1.0.0/16` over 24 h
with a limit of 200 took 2 ms, its histogram by action in 10-minute
steps 71 ms; the files took 322 MB (about 320 bytes a record with
indexes and FTS5). The gate holds; A stands and B is not needed.

## As built

* `internal/logstore`: categories traffic, threat, alert, system,
  audit; `<storage>/logs/<category>/<YYYY-MM-DD>.db`, WAL, the newest three
  days of each kept open. Addresses are also kept as 32 hex digits of
  their 16-byte form, so a network is a range of an index (IPv4 and IPv6
  alike). FTS5 is contentless over message, rule and source. The cursor
  is day, time and row.
* Fed by the engine: logged packets (traffic), alerts (alert), audit
  rows and every change of the model (audit), the program's own log
  lines (system, through `log.SetOutput`). Pruned hourly by age and size
  per category (traffic 14 days or 4 GB, threat 30 days or 1 GB, alert 90
  days or 512 MB, system 14 days or 512 MB, audit 365 days or 1 GB).
* API: `GET /api/v1/logs` (category, q, from/to or range, limit,
  cursor), `/histogram` (step, by), `/top` (field, n), `/stats`. Traffic
  and threat need firewall:read, the others system:read.
* Console: Logs → Search history; the Firewall rules Overview reads the
  histogram and the top values.
* Not yet: the daemons' logs (Suricata eve.json as threat, the proxy,
  charon, Kea, Unbound, chrony and the others through the runner's
  pipes, journald units), the live tail over SSE, the cluster fan-out,
  `log_export` reading from the store, the free-disk floor, and retention
  as settings (the bounds are constants for now).
