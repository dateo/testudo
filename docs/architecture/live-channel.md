---
type: Architecture
title: "The live channel"
description: "How the console's live views are pushed: one snapshot builder per member, a full snapshot once per viewer and then only the parts that changed, filtered by what the viewer may see."
status: draft
tags: [console, live, sse]
sources:
  - id: live
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/live.go"
    title: "The live channel"
  - id: perm
    resource: "https://github.com/dateo/testudo/blob/main/internal/web/consoleperm.go"
    title: "Per-viewer filtering"
  - id: adr
    resource: "../decisions/0028-ui-state.md"
    title: "ADR: UI state under live data"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# The live channel

The console's live views are **pushed, not polled**.[^live]

```mermaid
sequenceDiagram
  participant E as Engine
  participant B as Snapshot builder
  participant V as Viewer (browser)
  E->>B: news (an alert, a link or route change)
  B->>V: the whole snapshot, once
  loop at most every 1 s with news, at least every 5 s
    B->>V: patch: only the parts that changed
  end
  E->>B: an alert
  B->>V: patch at once
```

**In words:**

- One builder makes the snapshot for every open console on a member.
- With news from the engine it builds at most once a second. What is
  only read and never announced, such as counters and conntrack, it
  builds at least every five seconds.
- Each viewer gets the whole snapshot once (`/api/live`, server-sent
  events), then only the parts that changed.
- An alert, a link or route change, or a change of access goes out
  without waiting for the next round.
- The channel ends when the session does. A session that still has to
  set up its second factor gets none.[^live]

# What a viewer sees

The snapshot is cut per viewer. A part the viewer's permissions do not
reach (for example flows without view on firewall or interfaces) is left
out, and the filter is decided per subscriber.[^perm] Personal data, such
as who uses a device, is not in the live snapshot at all. It comes from
detail routes that check `view.personal`.

# In the browser

The views keep their state while data arrives:[^adr]

- **A table** keeps its sort, filter, scroll and selection. It freezes
  rows the operator is working on.
- **Pause** holds every view and hands over the newest state once on
  Resume.

# Citations

- `live`: [The live channel](https://github.com/dateo/testudo/blob/main/internal/web/live.go)
- `perm`: [Per-viewer filtering](https://github.com/dateo/testudo/blob/main/internal/web/consoleperm.go)
- `adr`: [ADR: UI state under live data](../decisions/0028-ui-state.md)

[^live]: The live channel
[^perm]: Per-viewer filtering
[^adr]: ADR: UI state under live data
