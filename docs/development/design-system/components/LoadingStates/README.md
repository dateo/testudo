---
type: Design Rule
title: "LoadingStates"
description: "How the console waits: choose by expected duration, keep the layout still, keep old data visible, and say what is happening."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# LoadingStates

How the console waits: choose by expected duration, keep the layout still, keep old data visible, and say what is happening.

**By duration** (Doherty threshold):
- **Under 300ms**: show nothing; keep the current screen. A flashing spinner is worse than none.
- **300ms to 2s**: a skeleton in the final shape on first load (table rows in the real column widths, KPI tiles at their height, charts as their axes); on refresh keep the old data and show "Updating · last 10:42:07".
- **2s to 10s**: progress with named steps ("Applied on fw-fra-01 · Applying on fw-fra-02 · Health check") or a percentage; Cancel when the server can stop.
- **Over 10s**: a background job in the activity centre with progress, remaining time and Cancel; the admin keeps working; a toast with a link when it ends.

**Rules**
- **No layout shift**: skeletons and states reserve the final size; content replaces them in place.
- **Old data stays** while refreshing; never blank a table, chart or KPI that already had values.
- **Buttons** keep their width when busy, swap the icon for a spinning `loader-circle`, say what happens ("Applying…") and block double submit.
- **Indeterminate** bars only when no measure exists; switch to a real percentage as soon as one does.
- **Skeleton** uses `bg-subtle` → `bg-sunken` shimmer at 1.4s; static under reduced motion; `aria-busy="true"` on the region and a polite live-region announcement when content arrives.
- **Timeouts** become an error state with the cause and Retry (see Feedback), not an endless spinner.
- One loading indicator per region; never a full-page spinner over the console after the first load.
