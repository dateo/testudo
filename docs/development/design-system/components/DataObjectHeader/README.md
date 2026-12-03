---
type: Design Rule
title: "DataObjectHeader"
description: "The header of every external data object's page: kind, name, health, publisher, licence, size, cadence and confidence in one row of facts."
status: draft
tags: [development, design-system, design-rule]
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# DataObjectHeader

The top of every page under `#/data/<key>` (ADR 0032, E8 and E9). The
drafts are [Ext-ThreatList](../../external-data/Ext-ThreatList.dc.html) and
[Ext-Country](../../external-data/Ext-Country.dc.html).

## Content

- **Kind** as a small label above the name (Threat list, Service ranges,
  Reference data, Operator list, IPS rule source, Region, Category,
  Country, Network).
- **Name**, the page's title.
- **Health** as a StatusBadge: Healthy, Waiting, Held back, Failed,
  Stale, with the reason on hover.
- **Facts** in one row, each a label over a value; a fact the source does
  not give is left out, never shown as a dash:
  publisher (linked to its homepage), licence, size (entries per type, or
  addresses), cadence ("every 12 h · updated 1 h ago"), confidence.
- **Description** below the row, with its origin as a small note: "from
  the source", "written for Testudo" or "written by an operator".
- **Actions** on the right: Look up, Export, and, for a source the user may
  update, Edit source and, when a version is held back, Accept held-back
  version (which asks to confirm).
- **Attribution** under the facts, small and muted.

## Behaviour

The header does not scroll away on wide screens (it sticks below the
context bar); on narrow screens the facts wrap and the actions move into a
menu.

## States

Loaded; loading (name and kind at once, facts as a quiet line); not found
("No such data object", with a link to the catalogue); denied.
