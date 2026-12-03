---
type: Reference
title: "Web console: how it answers"
description: "Audit for round 4 of the web console (2026-11-22): every way the console tells the operator what happened, what is loading, what is empty and what needs a decision."
status: deprecated
tags: [moved]
timestamp: "2026-11-22T17:34:25Z"
generated: { by: docs-agent/1, at: 2026-11-22T17:34:25Z }
---

# Web console: how it answers

Audit for round 4 of the web console (2026-11-22): every way the console
tells the operator what happened, what is loading, what is empty and what
needs a decision. The inventory at the end is collected from the code
(`internal/web/assets/*.js`) and lists each call with its file and line.
The concept that replaces all of it is in
[webui-concept-4.md](webui-concept-4.md#3-feedback-that-feels-finished).

## Summary

| Channel | Count | Where | Problem |
| --- | --- | --- | --- |
| Toasts | 107 calls, 62 of them errors | `app.js` 33, `config.js` 56, `rules.js` 19, `wizards.js` 1 | two implementations: `showToast` (live pages) hides after **3.5 s** and shows one message at a time, a new one replacing the last; `toast` (object pages) stacks and removes each after **6 s**. Errors vanish like successes. No Undo, no "copy details", no link to what happened. |
| Native `confirm()` | 10 | break glass, reset counter, end a connection, delete a capture, discard a change set, revert a record, start a cluster, end an override, remove a member, remove a second factor | the browser's dialog: no object named in a consistent place, no impact, no type-to-confirm for the dangerous ones (break glass, cluster member removal), and it blocks the page. |
| Loading text | 5 | "Loading…" in the side sheet tabs (`config.js`), "Testing…" on credentials, the Sankey's "Drawing the traffic…" | everything else shows nothing while it loads; `table.js` has the only skeleton (five bars). |
| Empty states | 72 free-form strings | `app.js` 27, `config.js` 14 and more | one line each, styles differ ("No leases yet.", "Nobody reported. Set up RADIUS accounting…", "No flows yet. Start the capture above."); none says whether the feature is off, filtered, missing a dependency or forbidden. |
| Progress for long work | none | nmap scan (up to 5 min, one toast "this can take a minute"), feed refreshes, imports, applies (countdown only), captures, backups | the request blocks; leaving the page loses the result. |
| Refresh | mixed | live tables keep their rows (`table.js` `hold-rows`); the object lists and the side sheet replace their body with "Loading…" or nothing on every reload | data blinks on each refresh outside the live tables. |
| Change feedback | every write | any object save starts the 60 s countdown, even a host description | small edits feel heavy; the result of a stage shows only as a toast. |

## What the operator sees, by situation

* **A save that worked.** The change applies at once and the header
  starts the countdown "confirm within 60 s"; a toast says "Saved". After
  confirming, nothing marks the rows that changed.
* **A save that failed.** `problem()` (`config.js:73`) turns the server's
  answer into a sentence with a next step (sign in again, reload, confirm
  the pending change first) — the right text — but it goes into a toast
  that disappears after 6 s.
* **A failed stage.** The apply answers 502; the toast says "see
  Changes"; the stage and its message are in the change record only.
* **A scan.** "Scan a network" (Devices) sends one request to
  `/api/device/nmap-scan` and waits up to five minutes. The page shows the
  toast "nmap scanning … (this can take a minute)", then "nmap found 1 host
  on 127.0.0.1". The hosts are folded into the device table without a
  mark; there is no list of scans, no progress, no cancel, and navigating
  away drops the answer (the scan finishes on the server and only its
  devices remain).
* **A destructive action.** The browser's `confirm()` with a sentence;
  "Break glass" is one click and an OK.
* **An empty page.** A sentence, sometimes with an action in words ("Start
  the capture above"), never as a button.

## Laws it breaks

* **Doherty threshold**: long requests block without a visible response;
  the scan is the worst at up to 300 s.
* **Zeigarnik effect**: unfinished work (scans, feed refreshes, pending
  changes) is not kept in view; only the pending change is, in the header.
* **Peak-end rule**: tasks end in a toast that disappears; the end of a
  scan or a wizard has no summary with links.
* **Error prevention / recovery (Nielsen 5, 9)**: errors disappear before
  they can be read in full; there is no Undo for reversible actions.
* **Consistency (Nielsen 4)**: two toast systems, three loading styles,
  72 empty-state sentences.

## Inventory

Collected by a script over `internal/web/assets/*.js` at commit
`1b5271a`; *error* means the call passes an error kind, `problem()` or a
"failed" text. Lines move; the text is what to search for.

### toast (107)

| File | Line | Variant | Text |
| --- | --- | --- | --- |
| app.js | 89 | error | String(e.message \|\| e), true); |
| app.js | 111 | info/success | capture started |
| app.js | 116 | info/success | capture stopped |
| app.js | 120 | info/success | flow table cleared |
| app.js | 128 | info/success | access requested |
| app.js | 138 | info/success | break-glass access active |
| app.js | 145 | info/success | grant approved and activated |
| app.js | 152 | info/success | grant denied |
| app.js | 160 | info/success | grant revoked |
| app.js | 176 | info/success | certificate issued for  |
| app.js | 183 | info/success | password changed |
| app.js | 198 | info/success | MFA disabled |
| app.js | 211 | info/success | counter reset |
| app.js | 225 | info/success | conntrack flow flushed |
| app.js | 241 | info/success | capture started |
| app.js | 245 | info/success | capture stopping… |
| app.js | 250 | info/success | capture removed |
| app.js | 254 | info/success | enter an IP or CIDR to scan |
| app.js | 255 | info/success | nmap scanning  |
| app.js | 260 | info/success | n |
| app.js | 265 | error | nmap scan failed:  |
| app.js | 288 | info/success | settings saved |
| app.js | 293 | info/success | baseline reset for  |
| app.js | 295 | error | baseline reset failed:  |
| app.js | 996 | info/success | Capturing ${c.src} ⇄ ${c.dst} for five minutes; the file is under TCPD |
| app.js | 1008 | error | ${addr} was not saved as a host |
| app.js | 1014 | info/success | ${addr} is the host ${h.name}; confirm within the countdown to keep it |
| app.js | 1019 | info/success | ${addr} is in ${g.name} already. |
| app.js | 1021 | error | ${addr} was not added to ${g.name} |
| app.js | 1023 | info/success | ${addr} added to ${g.name}; confirm within the countdown to keep it. |
| app.js | 1283 | info/success | Scanning  |
| app.js | 1286 | info/success |  offers  |
| config.js | 258 | error | Object not found |
| config.js | 427 | error | The change was not applied |
| config.js | 428 | info/success | ${title}: applied; confirm within the countdown to keep it. |
| config.js | 451 | info/success | Confirm the change in the bar above; the rules of ${obj.name} follow t |
| config.js | 456 | error | The rules of ${obj.name} could not be worked out |
| config.js | 457 | info/success | The rules of ${obj.name} are as the set says. |
| config.js | 524 | error | The templates could not be read. |
| config.js | 532 | error | The change could not be started |
| config.js | 542 | error | ${sv.name} could not be made |
| config.js | 546 | error | ${t.title} could not be made |
| config.js | 548 | error | ${t.title} was not applied |
| config.js | 550 | info/success | ${t.title}: ${members.length} services in one group; confirm within th |
| config.js | 569 | error | This node is not in the model yet; add it under Cluster & HA, then ado |
| config.js | 571 | error | ${i.name} could not be adopted |
| config.js | 573 | info/success | ${i.name} adopted; give it a zone and addresses when it should carry t |
| config.js | 688 | error | The rule could not be created |
| config.js | 689 | info/success | Rule created |
| config.js | 717 | error | The ${lc(title)} could not be filtered |
| config.js | 729 | error | ${form.title} ${id} no longer exists. |
| config.js | 750 | error | ${res.data.name} could not be detached |
| config.js | 823 | error | No change set could be made (HTTP ${cs.status}). |
| config.js | 831 | error | Nothing was deleted. ${failed.join( |
| config.js | 834 | error | Nothing was deleted: ${ap.data?.message \|\|  |
| config.js | 836 | info/success | Deleted ${what}; confirm within the countdown to keep it. |
| config.js | 887 | error | The change could not be started |
| config.js | 889 | error | err |
| config.js | 905 | info/success | ${e.name} added with its ${lc(e.key.value)}; confirm within the countd |
| config.js | 921 | error | ${e.name} needs ${e.token} |
| config.js | 1387 | error | Reverted |
| config.js | 1542 | error | Enter the ${lc(ask.textContent)} first |
| config.js | 1544 | error | The value could not be stored |
| config.js | 1547 | info/success | Value replaced |
| config.js | 1594 | error | Enter the domains first |
| config.js | 1596 | error | The certificate could not be issued |
| config.js | 1604 | error | Both the chain and the key are needed |
| config.js | 1606 | error | The certificate could not be imported |
| config.js | 1619 | error | The tunnel key could not be made |
| config.js | 1643 | error | err |
| config.js | 1647 | error | The preshared key could not be made |
| config.js | 1690 | info/success | Added to the change set |
| config.js | 1706 | info/success | Rolled back |
| config.js | 1713 | error | Change confirmed |
| config.js | 1732 | error | The change set could not be created (HTTP ${r.status}). |
| config.js | 1761 | error | Select at least one change set |
| config.js | 1787 | error | The change set could not be created (HTTP ${r.status}). |
| config.js | 1845 | error | The record could not be reverted |
| config.js | 1861 | error | The cluster did not take the change |
| config.js | 1960 | error | The rollout did not take the change |
| config.js | 1961 | info/success | Done |
| config.js | 1971 | error | The passwords differ |
| config.js | 2134 | error | Enter the secret first |
| config.js | 2136 | error | The secret could not be stored |
| config.js | 2151 | info/success | ${c.kind}  |
| config.js | 2170 | error | Change #${e.index} was rolled back: ${e.reason} |
| config.js | 2171 | error | Rollback of #${e.index} is incomplete: ${e.error} |
| rules.js | 133 | error | A tag is letters, digits, dot, dash, underscore. |
| rules.js | 143 | error | The change could not be started |
| rules.js | 146 | error | ${r.name} could not be changed |
| rules.js | 170 | error | The change could not be started |
| rules.js | 177 | error | The rules were not merged |
| rules.js | 382 | error | The firewall defaults could not be opened |
| rules.js | 417 | error | The rule could not be opened |
| rules.js | 464 | error | The change could not be started |
| rules.js | 465 | error | err |
| rules.js | 472 | info/success | Added to the change set; it lands at place ${at + 1}. |
| rules.js | 476 | info/success | Rule ${rule.name} added at place ${at + 1}; confirm within the countdo |
| rules.js | 539 | error | Could not start the change |
| rules.js | 542 | error | Could not move the rule |
| rules.js | 545 | error | Could not apply the new order |
| rules.js | 547 | info/success | Moved ${rule.name} |
| rules.js | 589 | error | The change could not be started |
| rules.js | 598 | error | The ports were not converted |
| rules.js | 601 | error | The service was not applied |
| rules.js | 603 | info/success | ${rule.name} uses the service ${name} now; confirm within the countdow |
| wizards.js | 117 | info/success | ${title}: applied; confirm the change |

### confirm (10)

| File | Line | Variant | Text |
| --- | --- | --- | --- |
| app.js | 133 | native confirm() | BREAK GLASS: immediate access without policy or approval, loudly logge |
| app.js | 204 | native confirm() | Reset counter on  |
| app.js | 216 | native confirm() | Flush  |
| app.js | 248 | native confirm() | Delete capture  |
| config.js | 1777 | native confirm() | Discard this change set? |
| config.js | 1843 | native confirm() | Revert record ${rec.index}? |
| config.js | 1875 | native confirm() | Make this node the first member of a new cluster? |
| config.js | 1899 | native confirm() | End the override? Its changes are shown above; make them again as a no |
| config.js | 1914 | native confirm() | Remove ${m.id} from the cluster? Its certificate is revoked. |
| config.js | 1978 | native confirm() | Remove ${obj.username}'s second factor? |

### loading (5)

| File | Line | Variant | Text |
| --- | --- | --- | --- |
| app.js | 1135 | text | Drawing the traffic… |
| app.js | 2148 | text | loading… |
| config.js | 1278 | text | Loading… |
| config.js | 1309 | text | Loading… |
| config.js | 1552 | text | Testing… |

### empty (72)

| File | Line | Variant | Text |
| --- | --- | --- | --- |
| app.js | 569 | free-form | No subsystems registered yet. |
| app.js | 569 | free-form | No subsystems registered yet. |
| app.js | 586 | free-form | No privileged changes to the host recorded. |
| app.js | 586 | free-form | No privileged changes to the host recorded. |
| app.js | 857 | free-form | No traffic yet. Start the capture under Flows. |
| app.js | 857 | free-form | No traffic yet. Start the capture under Flows. |
| app.js | 867 | free-form | No traffic with a known process yet. |
| app.js | 867 | free-form | No traffic with a known process yet. |
| app.js | 872 | free-form | No traffic matched to a service yet. |
| app.js | 872 | free-form | No traffic matched to a service yet. |
| app.js | 907 | free-form | Waiting for the first probe. |
| app.js | 933 | free-form | Waiting for the first query. |
| app.js | 1046 | free-form | No flows yet. Start the capture above. |
| app.js | 1046 | free-form | No flows yet. Start the capture above. |
| app.js | 1168 | free-form | No traffic counted yet. Connections show here as they carry data; the capture ad |
| app.js | 1169 | free-form | No connections yet. They show here as traffic passes. |
| app.js | 1292 | free-form | No devices discovered yet. Scan a network above. |
| app.js | 1292 | free-form | No devices discovered yet. Scan a network above. |
| app.js | 1339 | free-form | No neighbours learned yet. Reading them needs CAP_NET_ADMIN. |
| app.js | 1339 | free-form | No neighbours learned yet. Reading them needs CAP_NET_ADMIN. |
| app.js | 1535 | free-form | Nobody reported. Set up RADIUS accounting or give WireGuard peers a user. |
| app.js | 1562 | free-form | Nothing logged yet. Switch logging on for a rule, or the policy |
| app.js | 1562 | free-form | Nothing logged yet. Switch logging on for a rule, or the policy |
| app.js | 1581 | free-form | No routes in the kernel. |
| app.js | 1581 | free-form | No routes in the kernel. |
| app.js | 1690 | free-form | No grants yet. Request access above; a policy under Access policies says who may |
| app.js | 1690 | free-form | No grants yet. Request access above; a policy under Access policies says who may |
| app.js | 1724 | free-form | No access events yet. |
| app.js | 1724 | free-form | No access events yet. |
| app.js | 1811 | free-form | No rules on this node. Add them under Rules. |
| app.js | 1811 | free-form | No rules on this node. Add them under Rules. |
| app.js | 1827 | free-form | No nftables tables loaded. |
| app.js | 1827 | free-form | No nftables tables loaded. |
| app.js | 1856 | free-form | No kernel rules visible. |
| app.js | 1856 | free-form | No kernel rules visible. |
| app.js | 1874 | free-form | No NAT rules on this node. Add them under NAT rules. |
| app.js | 1874 | free-form | No NAT rules on this node. Add them under NAT rules. |
| app.js | 1962 | free-form | No connections in the table. |
| app.js | 1962 | free-form | No connections in the table. |
| app.js | 1990 | free-form | No captures yet. Start one above. |
| app.js | 1990 | free-form | No captures yet. Start one above. |
| app.js | 2010 | free-form | No open alerts. |
| app.js | 2010 | free-form | No open alerts. |
| app.js | 2067 | free-form | No sessions recorded yet. |
| app.js | 2067 | free-form | No sessions recorded yet. |
| app.js | 2101 | free-form | No anomalies were recorded in this session. |
| app.js | 2101 | free-form | No anomalies were recorded in this session. |
| app.js | 2111 | free-form | No snapshots were taken in this session. |
| app.js | 2111 | free-form | No snapshots were taken in this session. |
| config.js | 252 | free-form | Nothing you may read here. |
| config.js | 512 | free-form | No longer matched:  |
| config.js | 685 | free-form | No filter rule lets clients reach: ${closed.map(h => h.name).join( |
| config.js | 690 | free-form | No filter rule lets clients reach: ${closed.map(h => h.name).join( |
| config.js | 705 | free-form | No ${lc(title)} yet. |
| config.js | 705 | free-form | No ${lc(title)} yet. |
| config.js | 823 | free-form | No change set could be made (HTTP ${cs.status}). |
| config.js | 1377 | free-form | No recorded changes. |
| config.js | 1460 | free-form | No client configuration. |
| config.js | 1559 | free-form | Nothing uses it yet, so there is nothing to try it with. |
| config.js | 1778 | free-form | No longer applies:  |
| config.js | 1948 | free-form | No connection was seen at more than one member in the last minutes. Flow capture |
| config.js | 1965 | free-form | No password yet: this user cannot log in. |
| config.js | 1966 | free-form | No second factor. |
| config.js | 2033 | free-form | No leases yet. |
| config.js | 2072 | free-form | No tunnels: no other site shares an uplink color with this member. |
| dashboard.js | 285 | free-form | No traffic yet. |
| dashboard.js | 291 | free-form | No rule has matched yet. |
| rules.js | 166 | free-form | No rule of this direction differs from it in only one part. |
| rules.js | 328 | free-form | No rules yet. Create the first one; it lands at the top. |
| table.js | 463 | free-form | No column is called ${t.field} |
| table.js | 532 | free-form | No values |
| table.js | 731 | free-form | No rows match the filter. |
