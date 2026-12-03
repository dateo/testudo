---
type: Reference
title: "AI research: candidate use cases"
description: "Candidate use cases for an assistant in Testudo, ranked."
status: draft
tags: [ai, research]
timestamp: "2026-11-26T18:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-26T18:00:00Z }
---

# AI research: candidate use cases

Ranked by value for Testudo's operators against risk and build cost.
"Data" lists what the assistant must read; "Permissions" the person's
rights it needs (the assistant never has more); "Risk" what goes wrong if
the model is wrong or manipulated. All use cases are read-only or
propose-only; nothing applies a change.

Scoring: value and risk High / Medium / Low; cost S / M / L (see
[reuse](reuse.md) for the scale). Rank weighs value first, then low risk,
then low cost.

| Rank | Use case | Goal | Value | Risk | Cost | Data | Permissions | Notes |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | **Documentation chatbot with sources** | Technical questions | High | Low | M | OKF bundle (concepts, trust and freshness fields) | none beyond a session | Needs P18's bundle. Prior art: verified citations (security-engine, molekai), grounded synthesis (cve-enrich). Offline-friendly: no installation data reaches the model |
| 2 | **Navigation** ("where do I change DHCP for VLAN 30?") | Navigate | High | Low | S–M | Route table, page catalogue, object search | view on the target area; the button opens only what the person may see | A `nav_target` surface: route + filters + object + tab. Prior art: AssetLink, openNode actions |
| 3 | **Explain this** (rule, flow, anomaly, NAC decision, log record, Diagnose result) | Technical questions / troubleshooting | High | Low–Medium | M | The object, its references, matching rule, counters, related records | view on the object's area; `view.personal` for identity fields | Entry point "Ask about this". Log records and hostnames are untrusted text: delimit + taint |
| 4 | **Guided troubleshooting with Diagnose** ("why can't A reach B?") | Troubleshooting | High | Medium | M–L | Diagnose, policy lookup, topology path, NAC trace, flows, logs, interface and gateway health, DNS/DHCP state | view on each area the tools touch; missing rights named in the answer | Answer checks: no "firewall blocks it" without a policy-lookup result; "undetermined" when a read failed. Needs P17 fixtures for evaluation |
| 5 | **Propose firewall rules, hosts or groups as a change set** | Configuration | High | Medium–High | L | Existing objects (hosts, groups, services, zones, aliases), rule order, policy lookup for shadowing, impact preview | the person's `firewall.rule` write (or the kind's perm) for the proposal to be acceptable; AI feature with `MayPropose`, risk ceiling ≥ `high` | `filter_rule` is `ai=read+propose, risk=high` → `NeedsPerson`. Proposal path: confapi validation, fwrender, `nft -c`, impact preview → draft change set; commit-confirm by the person |
| 6 | **Propose NAC policies, roles, scopes** ("printers on VLAN 30 by MAC") | Configuration | High | High | L | NAC policies, device classes, groups, VLANs, current sessions, NAC decision trace | NAC write perms; `view.personal` when users are involved | A wrong NAC policy can lock out devices fleet-wide; impact preview must show affected sessions. Last slice |
| 7 | **Configuration review** (unused, shadowed, overly permissive rules) | Configuration / troubleshooting | Medium–High | Low | M | Rules, hit counters (per object id), policy lookup, rule order | view on firewall | Largely deterministic analysis; the model explains and proposes cleanup as change sets. Good fit for small models |
| 8 | **Natural-language search across objects and logs** | Navigate | Medium | Low–Medium | M | Object search, log query, flows | view per area | Risk: query translation errors look like "no results"; show the generated filter so the person can edit it. Fits the command palette |
| 9 | **Incident and shift summaries** | Troubleshooting | Medium | Medium | M | Alerts, anomalies, change history, audit log, health | view on alerts, logs, audit | Summaries of many untrusted records → injection exposure; must cite record ids. Periodic summaries run as the person who asked, never as `system` |
| 10 | **Draft with assistant** next to "New rule"/"New policy" | Configuration | Medium | Medium | S (after 5/6) | as 5/6 | as 5/6 | UI entry point to 5 and 6, prefilled with the page's context |

## Not recommended (for now)

| Use case | Why not |
| --- | --- |
| Applying changes or confirming commits | Against the rule "AI proposes, never applies" |
| Endpoint actions (block host, kill session) | security-engine shows the approval machinery this needs; Testudo has no such action for AI and does not need one for the four goals |
| Autonomous scheduled agents acting on alerts | Nobody to review a proposal at the moment it is made; revisit after the interactive assistant |
| Code or script execution tools | security-engine's unsandboxed `script_run` shows the risk |
| OSINT or external lookups with personal data | skill-osint needed a GDPR rating per source; out of scope unless P16's catalogue covers it |

## Suggested slicing (matches Part 2's order)

1. Documentation Q&A with citations (1) — lowest risk, proves the loop,
   citations and evaluation.
2. Navigation (2) plus "Explain this" for static objects (3).
3. Troubleshooting with read tools (4), configuration review (7).
4. Firewall proposals (5, 10).
5. NAC proposals (6).

Search (8) and summaries (9) can join after slice 3; they reuse the same
read tools.
