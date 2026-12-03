---
type: Design Rule
title: "PreviewCard"
description: "What an external data object is before you use it: what it contains, where it comes from and how fresh, your matches today, what uses it, and the one warning that matters; on hover, focus and in pickers."
status: draft
tags: [development, design-system, design-rule]
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# PreviewCard

See what you assign before you assign it (ADR 0032, E8). Every external
data object (a country, a region, a network, a threat list, a cloud range,
a category) shows the same card wherever it appears as a pill: in rule
tables, pickers, logs, flows and on its own page's references. The draft is
[Ext-PickerPreview](../../external-data/Ext-PickerPreview.dc.html).

## Content, top to bottom

| Row | Shows | Empty |
| --- | --- | --- |
| Title | the object's name and its key's short form (`DE`, `AS 3320`) | never |
| Subtitle | kind · publisher · licence | "no publisher given" when the source says none |
| Contains | entries per type, or a country's or network's addresses (IPv4, IPv6 /48s) | "nothing yet" while the first update runs |
| Updated | when its data last changed, and how often it is asked | "not yet updated" |
| Confidence | the source's confidence, when it states one | row hidden |
| Matches today | blocked, allowed and DNS-refused today | "no matches today" |
| Used by | how many objects, the first three by name | "not used" |
| Warning | at most one: held back, failed, stale, or "includes data centres" | row hidden |
| Attribution | the source's attribution text | never hidden when the card shows its data |
| Footer | "Open details", which opens `#/data/<key>` | never |

A warning is the most serious of: a version held back, the last update
failed, no update for three times its interval, and, for a country or
region, a hosting and cloud share above 5 % ("Includes data centres:
allowing it also allows servers rented there").

## Behaviour

- Opens 300 ms after the pointer rests on a pill, at once on keyboard
  focus. It does not open while a drag or a selection is in progress.
- Stays open while the pointer is over the pill or the card; closes 200 ms
  after it leaves both.
- In a picker the card sits beside the highlighted option and follows the
  arrow keys; it never covers the list.
- One card at a time.
- Data comes from `GET /api/v1/extdata/{key}/preview`, cached for 60
  seconds; while it loads the card shows its title and a quiet loading
  line, never a spinner over the whole card.

## Keyboard

| Key | Does |
| --- | --- |
| Tab onto a pill | opens its card |
| Enter | opens the details page |
| Escape | closes the card, focus stays on the pill |

## States

Loading, loaded, no data yet, error ("Could not be read" with a retry
link), and denied ("Needs firewall.extdata:view": the pill still shows,
the card says what grants it).

## Look

The card is a popover surface (`--surface-raised`, `--shadow-2`, radius
`--radius-m`), 320 px wide, in light and dark from the tokens. Numbers are
tabular. The warning row uses the warning tone, never colour alone: it has
its icon and words. The attribution line is small and muted but always
there.

## Do and don't

- Do give every external data pill `data-extkey`: the card attaches by
  itself.
- Don't put the card's facts into the pill: the pill names, the card
  explains.
- Don't open a second card from inside a card.
