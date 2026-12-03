---
type: Reference
title: "Audit: the overview dashboards against the console (prompt 8, step 1)"
description: "The decisions this audit asks for are in adr-overviews.md."
status: deprecated
tags: [moved]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# Audit: the overview dashboards against the console (prompt 8, step 1)

No code. The dashboard drafts (canvas "Testudo Overview Dashboard
Concepts") are copied
here: 28 artboards as `*.dc.html`, the canvas index `canvas.json`, and
one screenshot per artboard under `screenshots/` (rendered from the copied
HTML at the artboard's width; the logo is an upload of the canvas and is
missing in the copies). All numbers on them are sample data.

The decisions this audit asks for are in [adr-overviews.md](../../decisions/0021-overview-dashboards.md).

## 1. The artboards

| Artboard | Screen | Size |
| --- | --- | --- |
| `Main` | Overview (home) | page, 1440 |
| `Anomaly` | Anomaly list and inspector | page, 1440 |
| `Quiet` | Overview when nothing is wrong | page, 1440 |
| `Wall` | NOC wall mode, dark | 1920×1080 fixed |
| `Sites` | Compare all sites | page, 1440 |
| `Overview-map` | The spec of every area | 3000×2400 |
| `Area-*` (22) | Firewall, NAT, Threat, Access, Guest, Hosts, Services, Lists, Logs, Traffic, Sessions, Interfaces, Routing, DHCP, DNS, VPN, LB, Devices, Users, Health, Certs, Integrations | page, 1440 |

The map lists 24 overviews (Home, Sites and 22 areas) and seven areas
without one: Topology, Schedules, Settings, Diagnostics, NTP, Backups &
updates, Policy sets.

## 2. Where the drafts and the guide disagree (the guide wins)

| # | Draft | Guide | Built as |
| --- | --- | --- | --- |
| D1 | Sidebar: "Overview", "Sites" as entries; groups differ from the built navigation (no Logs & monitoring › Sessions/Replay, no Zero-trust/Guest) | AppShell "Navigation as built" (prompt 7, G5) | "Dashboard" is renamed "Overview" (the guide's word for area pages too); "Sites" becomes an entry under Dashboard's group only when a cluster has more than one site; the rest of the navigation stays as built |
| D2 | Wall: "Standby · in sync" | Vocabulary forbids "in sync" | "Standby · same configuration" |
| D3 | Generic actions "Fix", "Review" on Needs you | Interface rules: a button says what it does | "Renew certificate", "Open the anomaly", "Diagnose the tunnel" |
| D4 | KPI "Blocked 8,412 / hour" with "41× usual" in red text only | Colour never alone; every number with unit and comparison | Same figure, the comparison as text plus a `badge-danger` with icon |
| D5 | Area status dots without words (Area overviews list) | StatusBadge: colour never alone | dot plus the status line's words, and the dot's meaning in the row's accessible name |
| D6 | Charts drawn as single SVG paths, no axis units on some, no "View as table" | ChartPanel: units, aria-label with the finding, table view | ChartPanel from chart.js (uPlot) with legend, tooltip, change marks, table and CSV |
| D7 | Wall: hard-coded inline SVG icons and 15–26 px type | Lucide from the sprite; type scale | Lucide sprite; the wall gets its own type scale step (wall body 18 px minimum, as the prompt asks), added to the guide as `wall-*` tokens before use |
| D8 | Time range "1 h, 24 h, 7 d" | Prompt: plus "custom" | 1 h, 24 h, 7 d and Custom (a from–to field pair in a popover) |
| D9 | "Was this useful?" thumbs | Taste: no gamified feedback | Two text buttons, "Useful" and "Noise", as the prompt names them |
| D10 | Sites table shows "Roll out now" for every site with drift | Commit-confirm, cluster leader rules | Shown only to roles with cluster:write, only on the leader's view, and through the existing rollout (canary first) |
| D11 | Home: Needs you · Sites, Last 24 hours, What is different · Areas (three panel rows) | Template: at most two panel rows | Home keeps three rows (the prompt lists all five panels); every other overview stays at two, enforced by the definition check |

## 3. Data sources: every overview's attention, KPIs and panels

E = exists (named where), P = partly (the raw data exists, the figure is
derived new), N = new backend work. "Series" means the new metrics store
(ADR O1); today's `series` table holds throughput, drops and session table
use at 30 s for 15 days, and the probes' samples.

### Home (`Main`, `Quiet`)
| Item | Source | |
| --- | --- | --- |
| Attention: open anomalies | anomaly engine (ADR O2) | N |
| Attention: sites or tunnels down | cluster members, WireGuard/IPsec state (snapshot `wireguard`, `ipsec`) | E |
| Attention: changes since your last visit | history (`/api/v1/history`) + per-user last visit (ADR O4) | P |
| Attention: new devices | new/gone snapshots (ADR O4) | N |
| KPI Health grade | quality grade (snapshot `quality.grade`); per site and its cause | P |
| KPI Throughput with "usual for Monday 14:00" | series + weekday-hour baseline (ADR O2) | P |
| KPI Blocked per hour vs usual | firewall log counts (log store) as a series + baseline | P |
| KPI Sites healthy | cluster `/api/v1/cluster` members and sites; per-site health | P |
| Needs you (3) | anomalies + expiring certificates (runtime `certificates`) + tunnels down | P |
| Sites panel | per-site grade and state | N (aggregation over members) |
| Last 24 hours | series throughput + history markers (E) + events (anomaly starts, tunnel down) | P |
| What is different: New / Gone | ADR O4 | N |
| What is different: Policy hygiene | rule hygiene (§3.6 of the prompt) | N |
| Area overviews list | one status line per area from its definition (ADR O5) | N |
| Quiet: Coming up (temp rules, certificate renewals, feed updates, maintenance windows) | filter rules with an end (model), certificates (runtime), intel sources' next refresh (model + jobs), maintenance windows | P; maintenance windows N (no object yet) |
| Quiet: Resolved overnight | anomalies closed since the user's last visit | N |

### Sites
| Item | Source | |
| --- | --- | --- |
| Attention: site down, drift, waiting rollouts | cluster members `state` (applied/pending/failed/drift), rollout phase | E |
| KPIs Sites, Firewalls, Anomalies, Rollouts | cluster + anomaly engine | P |
| Compare sites (grade, firewalls, uplinks, tunnels, anomalies, traffic) | members' runtime gathered by the leader | N (member summary over the cluster API) |
| Drift, Roll out now | cluster drift, rollout (`/api/v1/cluster`) | E |
| Side by side | member summaries | N |

### Firewall rules
| Item | Source | |
| --- | --- | --- |
| Attention: block anomalies | anomaly engine on blocked-per-source series | N |
| Attention: expiring temporary rules | filter rules with an end time | N (note 1) |
| Attention: unused rules | per-rule counters (runtime `counters`) | E |
| KPIs Allowed, Blocked | log store `traffic` counts by action; series | P |
| KPI Rules applied | `firewall_policy.in_sync`, rule count | E |
| KPI Rule hygiene | never hit (E), shadowed (policylookup over the rule base: N), any-service (model: P), owner missing (model: P), temporary (P) | P/N |
| Allowed vs blocked | series per action | N |
| Top blocked | `/api/v1/logs/top?category=traffic&field=src` | E |
| Zone matrix | `/api/v1/zone-matrix` | E |
| Top rules | counters | E |

### NAT & port forwarding
| Item | Source | |
| --- | --- | --- |
| Attention: forward without hits | NAT counters (snapshot `model_nat`) | E |
| Attention: target down | reachability check of each forward's target | N |
| Attention: port exhaustion | `ephemeral_util` in the snapshot | P |
| KPIs Port forwards, Reachable, Hits 24 h, Source NAT ports | model + checks + counters series + ephemeral use | P/N |
| Published services, SNAT usage, Hits per forward | same | P |

### Threat prevention
| Item | Source | |
| --- | --- | --- |
| Attention: attack spike | anomaly on threat log rate | N |
| Attention: feeds stale | IPS rule sources, intel sources (model + jobs) | E |
| Attention: IPS bypassed | IPS stage state (runtime) | E |
| KPIs Threats blocked, Hosts targeted | log store `threat` | E |
| KPI Signatures age | IPS sources' last update | P |
| KPI Intel matches | log store, matches by list | P |
| Threats over time, Top signatures, Attacked hosts, Origins (GeoIP) | log store histogram/top + GeoIP | E |

### Zero-trust access
| Item | Source | |
| --- | --- | --- |
| Pending requests, break-glass used | `access_grant` objects, access-event log | E |
| KPIs Active grants, Pending, Denied 24 h, Break-glass | same | E |
| Request queue, Top resources, Expiring grants, Denied by reason | same | E/P |

### Guest access
| Item | Source | |
| --- | --- | --- |
| Vouchers running out | voucher batches | E |
| Abuse | portal sessions × traffic | N |
| KPIs Guests online, Vouchers left | portal sessions, batches | E |
| KPI Bandwidth (guests) | flows by guest zone | P |
| KPI Blocked categories | DNS filter categories | N (no category filter today; see note 2) |
| Guests over the day, Top blocked | series of guests online (N), log store (E) | P |

### Hosts & groups
| Item | Source | |
| --- | --- | --- |
| Address changed, host gone (drift) | hosts vs observed devices/neighbours | N (host drift) |
| Unused objects | used-by references | E |
| KPIs Hosts, Managed, Drift findings, Unused | model + drift | P |
| Drift, Hosts by zone, Unused and empty groups | same | P |

### Services & groups
| Item | Source | |
| --- | --- | --- |
| Services seen but not defined | flows' ports vs service objects | N |
| KPIs Services, Custom, Seen not defined, Unused | model + the derivation | P |
| Seen in traffic not defined, Most used | flows + counters | P |

### Dynamic lists
| Item | Source | |
| --- | --- | --- |
| Feed stale or failed | intel sources + jobs | E |
| Sudden shrink | record counts per refresh (list-source sanity) | N |
| KPIs Sources, Healthy, Records, Matches 24 h | model, jobs, log store | P |
| Source health, Matches by list | same | P |

### Logs
| Item | Source | |
| --- | --- | --- |
| Storage full, export failing, error spike | `/api/v1/logs/stats`, `log_exports`, log rate series | P |
| KPIs Records/s, Storage, Retention, SIEM export | logs stats, settings, exports | E |
| Volume by category, Top error sources, Export status | histogram/top, exports | E |

### Traffic
| Item | Source | |
| --- | --- | --- |
| Volume anomaly | anomaly engine | N |
| New country, new app | new/gone snapshots of destination countries and apps | N |
| KPIs Throughput, Top app, New destinations, Blocked share | series, flows, snapshots, log store | P |
| Paths (Sankey), Throughput by zone, Top talkers | flows (E), series per zone (N), talkers (E) | P |

### Sessions
| Item | Source | |
| --- | --- | --- |
| Table near limit, setup rate spike | conntrack count/max (E), setup rate series (N) | P |
| KPIs Sessions, Setup rate, Table use, Long-lived | conntrack + derivation | P |
| Sessions over time, By state, Biggest sessions | series (E), conntrack list (E) | E |

### Interfaces
| Item | Source | |
| --- | --- | --- |
| Link down, errors, saturation | snapshot `ifaces`, `bandwidth`, errors | E |
| KPIs Links up, Utilisation, Errors, Link changes | same; link changes from the netlink watcher's events | P |
| Port panel, Throughput per interface, Errors | same + series | E/P |

### Routing
| Item | Source | |
| --- | --- | --- |
| Gateway loss, failover, neighbour down | gateway monitors (runtime), FRR neighbours (runtime routing) | E |
| KPIs Gateways ok, Failovers, Neighbours up, Routes | runtime; failovers counted from events | P |
| Gateway quality, Neighbours, Route changes | series per gateway (N), runtime (E), route churn (E) | P |

### DHCP
| Item | Source | |
| --- | --- | --- |
| Pool exhaustion, conflicts | leases vs scopes | P; exhaustion forecast N |
| KPIs Scopes, Leases, Fullest pool, Conflicts | model + `/api/v1/dhcp/leases` | P |
| Pool use per scope, New clients | leases (E), first-seen per MAC (N, ADR O4) | P |

### DNS
| Item | Source | |
| --- | --- | --- |
| Upstream slow, block spike | DNS probes (E), resolver statistics (N) | P |
| KPIs Queries/s, Cache hits, Blocked, Upstream latency | resolver statistics through the services runner | N; latency E |
| Queries and blocks, Top domains, Upstreams, Top clients | resolver statistics / query log | N |

### VPN
| Item | Source | |
| --- | --- | --- |
| Tunnel down, handshake failures | WireGuard/IPsec state, handshake age | E |
| KPIs Site tunnels, Remote users, Throughput, Failed handshakes | same + `wireguard_samples`; failed handshakes counted | P |
| Tunnels, Remote access, Throughput | same | E |

### Load balancing
| Item | Source | |
| --- | --- | --- |
| Backend down | runtime `load_balancer` pools | E |
| Error rate, slow p95 | proxy metrics | N |
| KPIs Services up, Backends healthy, Requests/s, Errors | runtime (E) + proxy metrics (N) | P |
| Service health, Latency p95, Backend health timeline | same + series | P |

### Devices
| Item | Source | |
| --- | --- | --- |
| Unknown devices, missing hosts | devices (snapshot), hosts (model), first/last seen | P |
| KPIs Devices, New 24 h, Managed, Not seen | same + ADR O4 | P |
| New and gone, By type, Devices by segment | ADR O4 (N), device classes (E) | P |

### Users & authentication
| Item | Source | |
| --- | --- | --- |
| Failed sign-in spike, admin without MFA | audit log `login` rows, localauth MFA state | E |
| KPIs Sign-ins, Failures, MFA coverage, Admin sessions | same + sessions | E |
| Sign-ins over time, Failed by source, Admins without MFA | audit log as series (P), same | P |

### Health
| Item | Source | |
| --- | --- | --- |
| Service stopped, disk full, HA out of sync | subsystems (E), disk (N), HA (E) | P |
| KPIs CPU, Memory, Disk, Services | process and host resources | N (procfs, pure Go); services E |
| Resources, Services, HA and cluster | series (N), subsystems, cluster | P |

### Certificates & credentials
| Item | Source | |
| --- | --- | --- |
| Renewal failed (with reason), credential unused or failing | runtime certificates, `/api/v1/credentials/status` | P (reason kept per renewal: N) |
| KPIs Certificates, Expiring 30 d, Credentials, Failing | same | E |
| Expiry calendar, Failed renewals | same | P |

### Integrations
| Item | Source | |
| --- | --- | --- |
| Delivery backlog, auth failures | log exports, IPFIX, Sentry, Guacamole, OIDC status | P; backlog N |
| KPIs Integrations, Healthy, Backlog, Last delivery | same | P |
| Integration status | same | P |

Notes: (1) filter rules carry no end time today (`model.FilterRule` has
none), so "temporary rule" is a model addition (ADR O7) with a schema
version step. (2) DNS block categories need a category feed for Unbound;
until then the Guest KPI shows blocked domains, not categories, and says
so.

### Totals

Of the 24 overviews' roughly 280 items, about 40 % read existing data as
it is, 40 % derive new figures from existing data, and 20 % need new
collection: the metrics store, the anomaly engine, change correlation,
new/gone snapshots, rule hygiene, host drift, services seen but not
defined, list-source sanity, NAT reachability, DHCP forecast, resolver and
proxy statistics, host resources, and the per-site summary.

## 4. Storage on the smallest appliance

No smallest appliance is written down in the repo. Assumed for the
estimate: 2 vCPU, 2 GB RAM, 16 GB disk (to be confirmed).

Series on one node, a busy branch: 8 interfaces × 4 (rx, tx, errors,
drops) = 32; 4 gateways × 3 (latency, loss, jitter) = 12; 20 tunnels × 3 =
60; 20 zone pairs × 2 (allowed, blocked) = 40; global and per-area figures
≈ 60; per-rule hits for the 200 busiest rules = 200; per-service
requests/errors for 20 LB services × 3 = 60. About **460 series**.

Points per series: 1 min × 48 h = 2,880; 5 min × 30 d = 8,640; 1 h × 13
months ≈ 9,500; together ≈ 21,000. In fixed-size ring files at 12 bytes a
point (int32 minute offset, float32 value, float32 max), 460 × 21,000 × 12
B ≈ **116 MB**, fixed from the first day, written append-only per tier.
Kept in the existing SQLite table instead (≈ 60 B a row with index): ≈ 580
MB and growing write load; this is why ADR O1 chooses ring files.

Baselines: 168 weekday-hours × (median, p25, p75, count) × 4 B ≈ 2.7 KB a
series, ≈ 1.3 MB in all. Anomalies, feedback and correlations: bounded by
count (10,000 kept), a few MB. New/gone snapshots: one compressed snapshot
per kind and hour for 30 days, ≈ 50 MB on a branch with 2,000 devices.

RAM: the 1-minute tier of the last 2 hours of every series stays in memory
for first paint (460 × 120 × 12 B ≈ 0.7 MB); everything else is read from
the files on demand.
