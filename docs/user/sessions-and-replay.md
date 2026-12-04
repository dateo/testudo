---
type: How-to
title: "Sessions and replay"
description: "Logs & monitoring › Sessions (the firewall's connection table, address translation, ending a session) and Logs & monitoring › Replay (past runs of Testudo with their anomaly timeline and snapshots)."
status: draft
tags: [user-guide, sessions, conntrack, nat, replay]
sources:
  - id: app
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/app.js"
    title: "The session table and the Replay page"
  - id: index
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html"
    title: "The Sessions and Replay panes"
  - id: defs
    resource: "https://github.com/dateo/testudo/blob/main/internal/overview/defs/sessions.json"
    title: "The Sessions overview"
  - id: snap
    resource: "https://github.com/dateo/testudo/blob/main/internal/engine/snapshotter.go"
    title: "What a session records"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Sessions and replay

The firewall remembers every connection that passes it: who opened it,
to where, what address translation made of it and how long it stays in
memory. **Logs & monitoring › Sessions** shows that table live and lets
you end a session.[^index] **Logs & monitoring › Replay** goes back in
time: each run of Testudo is recorded, with the alerts it raised and
snapshots of the firewall, routes, NAT and topology, so you can look at
what happened after the fact.

For the idea behind the table, read
[connection tracking](../explanations/connection-tracking.md); for the
traffic itself (flows, top talkers), [Traffic and flows](traffic-and-flows.md).

## The Sessions page

**Sessions** has two tabs.

- **Overview** asks whether the session table is healthy: the tiles
  **Sessions**, **New per second**, **Table use** and **Flows**, then
  **Sessions over time**, **By protocol** and **Biggest sessions**.[^defs]
- **Sessions** is the table itself.

![Session table: 0 % full, 295 of 262144 entries, the source line, and the empty state "No connections in the table"](images/sessions.png)

Above the table:

- The gauge says how full the table is (live entries against the
  kernel's limit). It is green below 80 %, amber from 80 % and red from
  95 %. When the table is full, new connections fail on the whole
  firewall.
- The source line says where the figures come from: connection tracking,
  IP bytes, out from the client and in to it. It also says when sessions
  have no counts.

The columns:[^app]

| Column | What it shows |
| --- | --- |
| **Protocol** | TCP, UDP, ICMP, … |
| **Source**, **Destination** | Address and port as the client sent them |
| **User** | Who is signed in at the source address, when known |
| **Translated to** | What NAT made of it: "to 10.20.10.12:443" for a destination NAT, "from 203.0.113.10:51234" for a source NAT; empty without NAT |
| **State** | The connection state, such as ESTABLISHED |
| **Bytes** | Bytes both ways; "not counted" or "≈" when the kernel has no exact count |
| **Expires in** | Seconds until the firewall forgets an idle session |
| **Session** | The **Kill session** button |

**Columns** also offers **Port**, **Out** and **In** (bytes each way).

## Find a connection

1. Open **Logs & monitoring › Sessions › Sessions**.
2. Type in **Filter: text or field:value**, for example
   `dst:10.20.10.12`, `port:443` or `user:alice.berg`. The facets
   narrow by protocol, state and translation.
3. Sort by **Bytes** (the default) to find the biggest sessions.
4. The row's **Actions** menu (⋮) has **Diagnose this connection**,
   which opens System › Diagnostics with the connection filled in, and
   **Save … as a host…** and **Block …** for either end. **Block** drafts
   a drop rule at the top of the rule table for you to review and apply.

## See what NAT did

A port forward (destination NAT) shows the public address in
**Destination** and the inside server in **Translated to**. Masquerading
or source NAT shows the inside client in **Source** and the address it
leaves with in **Translated to**. Filter with the **Translated to** facet
to see only translated sessions. If a forward works from outside but not
from inside, see
[why does my forward not work from inside?](../faq/why-does-my-forward-not-work-from-inside.md).

## End a session

Use this for a stuck session, or after changing a NAT rule: an existing
session keeps its old translation until it ends.

1. Find the row and click **Kill session**.
2. Confirm **End this connection?** with **End connection**.

The firewall forgets the session: its next packet must pass the rules
again, and the application may reconnect at once.[^app] The button needs
permission to change the firewall, and it is greyed out until the node
may apply changes (System › Settings › This node, **Allow changes on this
node**).

## The Replay page

Every time Testudo starts, it begins a new session (the ID in the
lower-left corner of the console, such as `20261204-154610-…`). While it
runs, it records the alerts it raises and, every 30 seconds, snapshots
of the firewall counters, the routes, the NAT rules and the
topology.[^snap] **Replay** lists these past sessions.

![Past sessions: one session started 23 minutes ago, still running, with its probe targets](images/replay.png)

**Past sessions** has the columns **Session**, **Started**, **Ended**,
**Length** and **Probe targets** (the addresses Testudo probed in that
session). A session still going shows "running".

## Look back at a past session

1. Open **Logs & monitoring › Replay**. **Refresh** reloads the list.
2. Click a session. Under the list, **Session …** says when it started
   and ended, how long it ran, and its probe targets.
3. **Anomaly timeline** lists every alert of the session in time order
   (**When**, **Severity**, **What**). Filter it by severity.
4. **Snapshots** lists what was recorded (**Snapshot**, **Kind**,
   **When**). **Inspect** shows one snapshot as recorded; **Close** hides
   it.

The address keeps the open session (`#/live/history?open=<id>`), so you
can send the link to a colleague.

Replay shows only what was recorded: alerts and the snapshots, not
packets. Packets exist only where someone started a capture
([Diagnostics](diagnostics.md#capture-packets)). For a single fault,
the [anomalies](logs-alerts-and-anomalies.md#work-through-the-anomalies)
are usually quicker.

## Troubleshooting

| Symptom | Likely cause | What to do |
| --- | --- | --- |
| **Bytes** says "not counted" | Connection accounting was off when the session began | See the conntrack-accounting row in [Health](overview-and-health.md#what-the-notes-ask-for); new sessions are counted once it is on |
| **Bytes** shows "≈" | The session is on the fast path; its counts lag | Nothing to do |
| **Kill session** is greyed out | The node may not apply changes, or you lack the permission | Allow changes on this node; ask for firewall write permission |
| The gauge is amber or red | Too many sessions for the table | Look at **Biggest sessions** and the top sources; a scan or a flood fills it fast |
| "The session table is not available on this node" | The kernel's connection tracking cannot be read here | Check System › Health › Subsystems |
| A changed port forward still sends to the old server | The session keeps its translation | Kill the session |
| Replay lists only one session | Testudo has not restarted since it was installed | Each start adds one |

## Related

- [Traffic and flows](traffic-and-flows.md)
- [Firewall rules and NAT](firewall-rules-and-nat.md)
- [Diagnostics](diagnostics.md)
- [Logs, alerts and anomalies](logs-alerts-and-anomalies.md)
- Feature reference: [Sessions](../features/logs-monitoring/sessions.md),
  [Replay](../features/logs-monitoring/replay-sessions.md)
- Background: [connection tracking](../explanations/connection-tracking.md),
  [NAT](../explanations/nat.md)

# Citations

- `app`: [The session table and the Replay page](https://github.com/dateo/testudo/blob/main/internal/web/assets/app.js)
- `index`: [The Sessions and Replay panes](https://github.com/dateo/testudo/blob/main/internal/web/assets/index.html)
- `defs`: [The Sessions overview](https://github.com/dateo/testudo/blob/main/internal/overview/defs/sessions.json)
- `snap`: [What a session records](https://github.com/dateo/testudo/blob/main/internal/engine/snapshotter.go)

[^app]: The session table and the Replay page
[^index]: The Sessions and Replay panes
[^defs]: The Sessions overview
[^snap]: What a session records
