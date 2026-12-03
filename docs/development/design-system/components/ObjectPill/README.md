---
type: Design Rule
title: "ObjectPill"
description: "The one way an object reference looks anywhere: type icon, name, click opens it in the side sheet, hover shows its key facts."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# ObjectPill

The one way an object reference looks anywhere: type icon, name, click opens it in the side sheet, hover shows its key facts.

- Use for every reference in tables, pickers, side sheets, logs and charts: hosts, host groups, services, service groups, zones, interfaces, dynamic lists, identities, countries.
- The **type icon** tells the kind (table under Iconography in the brand book); the **name** is the object's display name. Literal values (an address typed into a rule) are pills too, with the `hash` icon and `data` mono text.
- Interfaces show the admin label first and the device name second in mono ("WAN 1 · eth0").
- Negated entries use `pill-neg` ("not Print servers"); removable pills in pickers carry `pill-x`.
- In table cells show at most three pills, then "+N more" (`pill-more`) which opens the full list.
- Hover card: kind, members or addresses, zone, where used (count), status. Middle-click opens the object in a new tab.
