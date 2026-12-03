---
type: Design Rule
title: "Laws of UX in Testudo"
description: "Every screen of the console, the TUI and the websites is checked against these laws."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# Laws of UX in Testudo

Every screen of the console, the TUI and the websites is checked against these laws. The left column names the law as collected by Jon Yablonski at lawsofux.com; the middle says it in one line; the right column is the rule it becomes here. A review names the law a change serves or breaks.

## Perception and grouping

| Law | In one line | In Testudo |
| --- | --- | --- |
| Law of Proximity | Things close together read as one group. | Gaps encode structure: `space-2` inside a control group, `space-3` between fields, `space-4` between cards, `space-6` between page sections. Never equal spacing everywhere. |
| Law of Common Region | A shared boundary makes a group. | A card or panel holds exactly one topic; the SideSheet sections are separated by hairlines, not nested cards. |
| Law of Similarity | Things that look alike are taken to be alike. | One look per meaning: every reference is an `ObjectPill`, every state a `StatusBadge`, Allow is always `verdict-allow` with `circle-check-big`. Two different things never share a look. |
| Law of Uniform Connectedness | Visually connected things read as related. | Rule sections connect their rows by a shared header row; the zone matrix and Sankey draw the relation instead of describing it. |
| Law of Prägnanz | People read the simplest form. | Charts use one encoding each (line, bar, Sankey); no 3D, no decorative shapes; the logo reads as tortoise and wall in one shape. |
| Von Restorff Effect | The one that differs is remembered. | Exactly one `btn-primary` per region; colour only for state, so a red Block or a warning banner stands out because nothing else is coloured. |
| Selective Attention | People see what relates to their goal and miss the rest. | The attention strip carries only what is not fine; problems appear where the admin already looks (the row, the field, the header), not in a separate page. |

## Memory and load

| Law | In one line | In Testudo |
| --- | --- | --- |
| Miller's Law | Working memory holds about seven items. | At most seven entries per sidebar group, four KPI tiles, four SideSheet tabs, three pills per table cell before "+N". |
| Chunking | Grouped information is easier to take in. | Long forms in titled groups with "Advanced" collapsed; addresses shown in their usual form (CIDR, ports as 443/TCP); rule tables sectioned by zone pair. |
| Working Memory | People hold little while doing a task. | Never make the admin remember a value from another page: the ObjectPicker searches everything, impact previews show consequences in place, the open list stays visible beside the SideSheet. |
| Cognitive Load | Every element costs attention. | Labels, not sentences; one primary action per region; no explanatory paragraphs on pages; help in the `?` popover. |
| Serial Position Effect | First and last items are remembered best. | Most-used entry first in each group; the default Block rule always last in the rule table; the primary action at the end of the toolbar and the sheet footer. |
| Zeigarnik Effect | Unfinished tasks stay in mind. | The change-set control in the top bar shows unsaved and unconfirmed changes until they are done; the activity centre keeps running jobs visible. |

## Decision and effort

| Law | In one line | In Testudo |
| --- | --- | --- |
| Hick's Law | More choices, slower decisions. | Progressive disclosure: basic fields first, the guided wizard offered beside "Blank", filters as chips added one at a time. |
| Choice Overload | Too many options overwhelm. | Templates for service groups and policy sets instead of empty forms; the picker shows the six best matches first and the count of the rest. |
| Fitts's Law | Big, close targets are faster to hit. | Controls at least `control-h-sm` (28px), whole rows and KPI tiles clickable, row menus at the row's end, destructive actions far from the primary one. |
| Tesler's Law | Some complexity cannot be removed, only moved. | The system carries it: defaults from the interface subnet, derived zones, generated rules shown with their owner, effective DNS/NTP sources shown with their origin. |
| Occam's Razor | Prefer the simplest solution that works. | One table, one sheet, one picker; a new component only when none of the existing ones fits, added to this guide first. |
| Pareto Principle | Most use comes from few features. | The daily tasks (rules, logs, sessions, diagnose) are one click from anywhere; rare settings live under System. |
| Goal-Gradient Effect | Motivation rises near the goal. | Wizards show their steps and how many are left; scans show addresses done and devices found. |
| Parkinson's Law | Tasks expand to the time given. | Wizards pre-fill what can be known; the commit-confirm countdown is visible and short; nothing asks for input it could derive. |

## Expectations and feel

| Law | In one line | In Testudo |
| --- | --- | --- |
| Jakob's Law | People expect your product to work like the ones they know. | Firewall and Windows admin habits: rule tables with sections and hit counts, right-click menus, double-click to open, Delete key, Ctrl+K, Allow/Block wording, subnet masks accepted. |
| Mental Model | People act on what they believe the system does. | Admin language from the Vocabulary, never kernel terms; "Applied / Pending / Failed" match what the engine really did. |
| Paradox of the Active User | People start using software without reading manuals. | Every page works without the docs: empty states name the next action, field errors say how to fix them, wizards sit where the task starts. |
| Postel's Law | Accept liberally, output strictly. | Inputs accept CIDR or mask, ranges, `8000:8100`, MACs in any notation; output is always one canonical form. |
| Doherty Threshold | Responses under 400 ms keep people in flow. | Navigation, filtering, opening the SideSheet and saving a draft answer within 400 ms; no spinner before 300 ms; stale data stays visible while refreshing. |
| Flow | Full focus needs clear goals, feedback and no interruptions. | No modal interruptions for non-destructive actions; toasts never cover the primary action; feedback appears at the place of the action. |
| Peak-End Rule | Experiences are judged by their peak and their end. | Every task ends clearly: the wizard summary links what was created, a commit shows "Applied", a scan ends with "12 new devices · Review". |
| Aesthetic-Usability Effect | Good-looking interfaces are perceived as easier. | Polish is not optional: aligned grids, filled overview rows, real icons, consistent radii. A rough screen loses trust in a security product. |
| Cognitive Bias | Systematic thinking errors shape decisions. | Show facts that counter them: rule hit counts before deleting "unused" rules, the effective access difference before changing a group, baselines on every KPI. |

Laws of UX: Jon Yablonski, lawsofux.com. The one-line summaries here are our own wording.
