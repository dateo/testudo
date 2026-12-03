---
type: Design Rule
title: "PropertyList"
description: "The body of a SideSheet in view mode: what an object is, as label and value pairs."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# PropertyList

The body of a SideSheet in view mode: what an object is, as label and value pairs.

- **Fact line**: under the name, the three or four values that identify the object (address, zone, ports) in `table` type, references as ObjectPills. Which fields are facts is a schema hint (`ui:"fact"`), not page code.
- **Sections**: then the remaining fields grouped as in the form, label in `label` type (`fg-muted`), value beside it; empty values are left out, not shown as "–".
- **Next actions**: what is usually done next with this kind ("Allow traffic to it", "Find it in Logs"), from the schema's actions, not hand-written per page.
