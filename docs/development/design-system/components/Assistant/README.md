---
type: Design Rule
title: "Assistant"
description: "The assistant pattern: a panel docked beside the page, the message types, proposals reviewed like any change, citations checked in code, visible uncertainty, and the A2UI catalog the assistant may compose from."
status: draft
tags: [development, design-system, design-rule]
timestamp: "2026-11-27T15:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T15:00:00Z }
---

# Assistant

The assistant answers questions about the console, the network and the
documentation, troubleshoots with read-only checks, and drafts changes for
a person to review ([ADR 0034](../../../../decisions/0034-ai-assistant.md)).
It never applies anything. Drafts, one per screen:
[the panel](../../assistant/Main.dc.html),
[a navigation answer](../../assistant/Navigate.dc.html),
[a documentation answer](../../assistant/DocsAnswer.dc.html),
[a rule proposal](../../assistant/RuleProposal.dc.html),
[a NAC proposal](../../assistant/NacProposal.dc.html) and
[troubleshooting](../../assistant/Troubleshoot.dc.html).

## The panel

- **Where:** a panel docked at the right of the content, in the SideSheet
  frame (`bg-surface`, `border`, `shadow-lg`), 440–560 px wide. It narrows
  the page rather than covering it, so the page stays usable. On a phone it
  takes the full width.
- **Opens** from the top bar's **Assistant** button (pressed while open),
  with Ctrl+J, and from the entry points below. Ctrl+J again or Escape
  closes it; focus returns to where it was.
- **Header:** "Assistant", the model badge, New conversation,
  Conversations, Close. The model badge says where answers come from:
  `Local model` (`success-soft`) or `Cloud model · no personal data`
  (`brand-soft`).
- **Context chips** above the composer: the page and the selection the
  assistant knows about, each removable. Nothing else from the page is
  sent.
- **Composer:** a text area with the label "Ask the assistant". Enter
  sends, Shift+Enter adds a line. A caption under it says where the model
  runs and that answers can be wrong.
- **Start state:** one sentence on what it can do, suggestions for the
  selection and the page (at most four), and recent conversations.

## Entry points

- **"Ask about this"** in the row menu of rules, flows, anomalies, NAC
  decisions, log records and Diagnose results. It opens the panel with that
  object as context and a suggested question.
- **"Draft with assistant"** next to "Create rule" and "Create policy".
- **The command palette:** text that is not a search hit offers "Ask the
  assistant: …".

## Message types

| Type | Looks like | Rule |
| --- | --- | --- |
| Question | right-aligned, `brand-soft`, `radius-lg` | the person's words, unchanged |
| Checks | a disclosure line ("Checked 3 things · …"), `caption` | every tool call, in order; expanded by default only in troubleshooting |
| Answer | plain text, `body`, objects as `ObjectPill`s | each fact carries a citation or an object from this turn's checks |
| Navigation | `NavigateButton`: title, then the path (Area › Page › Object › Tab) | the primary target is the one bordered in `brand` |
| Proposal | `ChangeSetReview` card | see below |
| Diagnosis | `DiagnoseResult` with `PathHop`s, then `EvidenceList` | the verdict uses the verdict tokens; the hop where it stops is marked |
| Clarifying question | a fieldset with a legend and choices (`ConfirmChoice`, form fields) | asked before a proposal when the request is ambiguous; the answer is shown under it |
| Not sure | `bg-subtle` note with an info icon, "Not in the documentation: …" | said instead of guessing |
| Not permitted | `warning-soft` note with a lock icon, naming the permission ("Changes: read") | never hidden |

## Proposals

- One card per proposal: a header ("Proposal", counts of new and changed
  objects, a `Checked` badge after validation and the dry run passed), the
  rule or policy as a sentence of pills, then the diff (`ConfigDiffRow`),
  the impact, and the footer.
- **Existing objects first.** A pill for an existing object is the normal
  `ObjectPill`. A new object has a dashed `brand` border and "new".
- **Impact** in words: what opens or moves, how many people, devices or
  hosts, what it hides or is hidden by, and any follow-up it needs ("the
  office cannot print until…", with "Draft that rule too").
- **Footer:** "Add to my draft" (primary), "Edit first" (opens the normal
  editor filled in), "Dismiss", and the caption "Nothing changes until you
  commit and confirm". "Add to my draft" is bound to the proposal's hash.

## Citations and sources

- A superscript number after the sentence, linked to its source below the
  answer.
- **A source row** shows the title, the concept ID (`data` style) and its
  trust: `Verified` (`success-soft`), or `Not reviewed` (`bg-subtle`),
  plus "older than its code" (`warning`) when the concept is stale.
- Objects and records are cited by their pill or row, which opens them.
- An ID that no check of this turn returned is shown as plain text,
  marked "not verified".

## Uncertainty

- Say what is unknown ("Not sure it reaches everyone: 2 members have no
  device bound").
- Name missing permissions.
- Show freshness where data can be old: "older than its code" on a
  source, the data's age on the external data it cites.
- Never fill a gap with a guess. Say "Not in the documentation" instead.

## Keyboard

| Key | Does |
| --- | --- |
| Ctrl+J | opens or closes the panel |
| Enter / Shift+Enter | sends / new line |
| Escape | closes the panel (a running answer keeps going; Stop is in the header) |
| Tab | moves through the answer's buttons and links in order |

## States

- **Off:** no endpoint is configured. The top bar shows no button, and
  people who may edit settings see "Set up the assistant" in Settings.
- **Switched off for the site:** the panel says so, and who can switch it
  on.
- **Answering:** the checks line fills in step by step, and Stop is
  shown. No spinner over the panel.
- **Model unreachable:** "The model at lab-gpu did not answer (timed out
  after 60 s). Nothing was sent elsewhere." with Retry.
- **Limit reached:** "You have used today's assistant budget (400,000
  tokens). It resets at midnight."
- **Output refused:** "The assistant produced something it may not show."
  The turn is logged.

## The A2UI catalog (dateo, v1)

What the assistant may compose, and nothing else: no free HTML, scripts,
styles, images or outside links. The catalog is generated from the props in
[index.d.ts](../index.d.ts).

| Component | Status |
| --- | --- |
| `Text` (Markdown subset, citations) | new |
| `ObjectPill`, `StatusBadge`, `KpiTile`, `KeyValue` | existing |
| `DataTable` (at most 50 rows, "Open in the console") | existing |
| `ChartPanel` (uPlot) | existing |
| `RuleSentence` | new |
| `ChangeSetReview` (with `ConfigDiffRow`) | new |
| `DiagnoseResult`, `TopologyMini`, `EvidenceList` | new |
| `PathHop` | existing |
| `NavigateButton` | new |
| `TextField`, `Choice`, `ObjectPicker` (clarifying questions) | existing form fields |
| `ConfirmChoice` | new |
| `Stack`, `Section` (layout) | new |

## References

The look follows this design system. Conversation patterns were compared
with A2UI's basic catalog, shadcn/ui and Libraries.dev (MIT parts only)
as references. Nothing is copied from them.
