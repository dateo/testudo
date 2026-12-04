---
type: How-to
title: "Overview, Compare sites and Health"
description: "Reading the console's Overview (Needs you, the network health grade, the sites), comparing sites, and using System › Health to find and fix a degraded subsystem."
status: draft
tags: [user-guide, overview, health, sites, monitoring]
sources:
  - id: defs
    resource: "https://github.com/dateo/testudo/blob/main/internal/overview/defs/home.json"
    title: "The Overview's definition"
  - id: ov
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/overviews.go"
    title: "What the Overview and Compare sites show"
  - id: grade
    resource: "https://github.com/dateo/testudo/blob/main/internal/tui/grade.go"
    title: "The network health grade"
  - id: health
    resource: "https://github.com/dateo/testudo/blob/main/internal/health/health.go"
    title: "Subsystem states"
  - id: app
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/app.js"
    title: "The Subsystems table"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Overview, Compare sites and Health

Three pages answer "is everything all right?". **Overview**, the first
page after sign-in, asks whether anything is wrong anywhere and what
changed.[^defs] **Compare sites** puts the sites side by side, and
**System › Health** asks whether the appliance itself is fine: its CPU,
memory and disk, and each of its subsystems.

All three share the same header: a site picker (**All sites** or one
site, shown when the model has more than one site), a time range
(**1 h**, **24 h**, **7 days** or **Custom**) and the time of the last
update. A line under the header lists only the problems of the chosen
scope, or one green line when there are none. Each tile and panel links
to the page that explains it.

## The Overview page

![Overview: health grade D, throughput, blocked traffic, 0 of 1 sites healthy, and Needs you with three DNS anomalies](images/overview.png)

The four tiles at the top are:

| Tile | What it says |
| --- | --- |
| **Network health** | The network quality grade with its score out of 100 and a word for it |
| **Throughput** | Traffic received and sent on the counted interfaces |
| **Blocked** | What blocking rules counted; a dash until a blocking rule has counted |
| **Sites** | How many sites are healthy; a single node shows "This node is degraded" when a subsystem is |

Under them:

- **Needs you**, most urgent first: the open anomalies, tunnels that are
  down and certificates that expire within 14 days.[^ov] The panel shows
  the three most urgent; the rest are counted under it ("14 more under
  Needs you"). Each item has a button that opens it, such as
  **Open the anomaly**.
- **Sites**, one line per site with its grade and state.
- **Throughput** over the range, with the changes of the range marked.
- **What is different** since your last visit, in three tabs: **New**,
  **Gone** and **Policy hygiene** (rules that never matched, rules that
  allow any service from anywhere, rules without a description).
- **Area overviews**: one line per area, with its worst problem or
  "normal".

When nothing needs you, **Coming up** (certificates and temporary rules
that end soon) and **Resolved** (what went wrong and righted itself)
take the place of the lists.

### The network health grade

The grade combines packet loss, round-trip time, throughput, congestion,
DNS, LAN reachability, interface stability, jitter, HTTP checks and
Wi-Fi into a score from 0 to 100.[^grade] Firewall drops never lower it:
a blocked packet is policy, not quality.

| Score | Letter | Word |
| --- | --- | --- |
| 95 and more | A+ | Excellent |
| 90–94 | A | Very good |
| 85–89 | A- | Good |
| 80–84 | B+ | OK |
| 70–79 | B | Acceptable |
| 60–69 | C | Degraded |
| 50–59 | D | Poor |
| below 50 | F | Failing |

A dimension without measurements yet is left out. Until the first probes
answer, the tile says "Waiting for the first probes". The thresholds
behind the grade are the node settings described in
[Logs, alerts and anomalies](logs-alerts-and-anomalies.md#change-a-threshold).

## Find out what needs you

1. Open **Overview** and pick the range, for example **24 h**.
2. Read **Needs you** from the top. The icon shows the severity.
3. Click **Open the anomaly** (or the item's own button). An anomaly opens
   in Logs & monitoring › Logs › Anomalies, where you can acknowledge it
   or mark it as expected.
4. Click the line "N changes in this range" at the top to see what was
   changed (System › Changes).

## Compare sites

**Compare sites** appears in the menu once the model has more than one
site. It asks which site needs you and whether the sites are
consistent.

![Compare sites: tiles for sites healthy, firewalls up, open anomalies and rollouts waiting, and the comparison table](images/compare-sites.png)

| Part | What it shows |
| --- | --- |
| **Sites healthy** | Sites without a degraded or unreachable member |
| **Firewalls up** | Members that answer |
| **Open anomalies** | Anomalies of warning or worse |
| **Rollouts waiting** | A staged rollout that has reached only its first member |
| **Compare sites** table | Site, Grade, State, Firewalls, Tunnels, Alerts, Traffic; worst first |
| **Configuration drift** | Members that run a different configuration, or where it failed |
| **Members side by side** | Member, Role, Configuration, Build |

In a cluster, each member is a row of the comparison for now; a member
that does not answer is **Down**, one with drift or a failed
configuration **Degraded**.[^ov] Click a row to open the cluster. With
one node, **Configuration drift** says "One node: there is nothing to
drift from."

## The Health page

**System › Health** has three tabs: **Overview**, **Subsystems** and
**Assistant** (the assistant's own status, see
[the assistant](../features/system/assistant.md)).

![Health overview: CPU, memory and disk use, 17 of 20 subsystems working, the resources chart, the degraded subsystems and the HA table](images/health.png)

The **Overview** tab shows CPU, memory and disk use over the last five
minutes, how many subsystems work (**Services**, "17 of 20"), a chart of
the resources over the range, the subsystems that are not fine with
their notes, and **HA and cluster**: each member with its role,
configuration state and build. The tiles get a usual range once the node
has two weeks of history.

## Check a subsystem

The **Subsystems** tab lists every part of Testudo that runs on its own:
collectors (ICMP, DNS, interfaces, neighbours, …), the firewall stage,
the privileged helper and checks such as model consistency. The line
above the table says how the node runs privileged work.

![Subsystems: conntrack-accounting, firewall and priv-helper degraded with their notes; the other subsystems ok](images/health-subsystems.png)

1. Open **System › Health › Subsystems** (the menu entry carries a dot
   while a subsystem has failed). The ones that are not fine
   come first; healthy ones are greyed.
2. Filter with **State** or type `state:degraded` in the filter box.
3. Read **Last error or what it needs**. For a subsystem that lacks a
   privilege the column shows what to do; otherwise it shows the last
   error.[^app]
4. Fix the cause (see the table below). The row turns **ok** by itself
   once the subsystem reports back; there is nothing to reset.

**Restarts** counts how often Testudo restarted the subsystem. A name
marked **(core)** feeds the health grade: while it is not ok, the grade
rests on fewer measurements.

### What the states mean

| State | Meaning |
| --- | --- |
| **ok** | Running and producing data |
| **degraded** | Not working right now. A collector is restarted with a growing pause (1 s, doubling up to 30 s); a check stays degraded until its cause is gone |
| **failed** | A collector that failed after 8 restarts and is no longer retried; or a managed daemon that does not run. Restart the service after fixing the cause |
| **unprivileged** | It lacks a Linux capability; retrying does not help. The note says which |

The states are defined in the health registry.[^health]

### What the notes ask for

| Subsystem | Note | What to do |
| --- | --- | --- |
| conntrack-accounting | connection accounting is off: sessions show no byte or packet counts | Testudo switches it on when it applies the firewall through the privileged side; by hand: `sysctl -w net.netfilter.nf_conntrack_acct=1` |
| firewall | an error from `nft`, such as "nft is not installed" | The rule set cannot be loaded: install nftables, then look at [firewall drift](../operations/runbooks/firewall-drift.md) |
| firewall | unprivileged: run with the privileged helper or grant CAP_NET_ADMIN | Start Testudo with its privileged helper (the default) |
| priv-helper | privsep disabled | The service was started with `--privsep=false`; start it without that flag |
| priv-helper | another error | The helper did not start; privileged work runs in the main process. Check how the service starts and its capabilities |
| wireguard | unprivileged: grant CAP_NET_ADMIN | Run with the privileged helper |
| a collector (icmp, dns, l2, tcpinfo, …) | needs CAP_NET_RAW/CAP_NET_ADMIN | Run with the privileged helper |
| model consistency | N findings where the model disagrees with itself or the network | Open Objects › Hosts & groups › **Consistency** |
| ssh-host-certs | which host certificates are bad | [Renew SSH host certificates](../how-to/renew-ssh-host-certificates.md) |
| dynamic-dns | why the last update failed | Check the dynamic DNS entry and its credential |
| network access (FreeRADIUS) | wrong build, or FreeRADIUS not running | Install the testudo-freeradius package of this release; see `/var/log/testudo-radius/radius.log` |
| network access: PEAP (winbind) | what winbind lacks | [Why is PEAP off?](../faq/why-is-peap-off-for-network-access.md) |

The screenshots come from a demo node that runs without privileges, so
three subsystems are degraded there. On a real node every row should be
**ok**.

## Troubleshooting

| Symptom | Likely cause | What to do |
| --- | --- | --- |
| Network health shows "–" | No probe has answered yet | Wait a minute; check the icmp and dns subsystems |
| The grade is low but nothing seems wrong | A threshold is stricter than your line, or the expected speed is unset | Adjust the thresholds or the expected download and upload in Node settings |
| "This node is degraded" | A subsystem is not ok | Open Health › Subsystems |
| Compare sites is not in the menu | The model has only one site | Nothing to compare; it appears with a second site |
| A member is **Down** | It does not answer the cluster | [Site cut off](../operations/runbooks/site-cut-off.md), [quorum lost](../operations/runbooks/quorum-lost.md) |
| CPU, memory and disk say "a usual range after 2 weeks" | The node is new | Nothing to do |

More in the [runbooks](../operations/runbooks/index.md) and
[Monitor Testudo](../operations/monitoring.md) (the same subsystem state
as the metric `testudo_subsystem_ok`).

## Related

- [Getting started](getting-started.md): the menu and how a change is applied
- [Logs, alerts and anomalies](logs-alerts-and-anomalies.md)
- [Diagnostics](diagnostics.md)
- [Cluster and HA](cluster-and-ha.md)
- Feature reference: [Overview](../features/overview/overview.md),
  [Compare sites](../features/overview/compare-sites.md),
  [Health](../features/system/health.md)
- Background: [observability](../architecture/observability.md)

# Citations

- `defs`: [The Overview's definition](https://github.com/dateo/testudo/blob/main/internal/overview/defs/home.json)
- `ov`: [What the Overview and Compare sites show](https://github.com/dateo/testudo/blob/main/internal/web/overviews.go)
- `grade`: [The network health grade](https://github.com/dateo/testudo/blob/main/internal/tui/grade.go)
- `health`: [Subsystem states](https://github.com/dateo/testudo/blob/main/internal/health/health.go)
- `app`: [The Subsystems table](https://github.com/dateo/testudo/blob/main/internal/web/assets/app.js)

[^defs]: The Overview's definition
[^ov]: What the Overview and Compare sites show
[^grade]: The network health grade
[^health]: Subsystem states
[^app]: The Subsystems table
