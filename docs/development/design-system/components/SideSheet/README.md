---
type: Design Rule
title: "SideSheet"
description: "The inspector: object details, quick edits and wizards open in a panel docked to the right edge, beside the list, not as a modal over it."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# SideSheet

The inspector: object details, quick edits and wizards open in a panel docked to the right edge, beside the list, not as a modal over it.

**Placement.** Full height below the top bar (`100dvh` minus `topbar-h`), width `sheet-w` (560px, min 480px, resizable by its left edge, remembered per user), `bg-surface`, 1px `border` on the left and `shadow-lg`. **No scrim**: the list stays readable and clickable, the open row stays highlighted with `bg-selected`, and clicking another row switches the inspector. Below 900px it becomes full screen.

**Anatomy, top to bottom.**
- **Navigation bar** (44px): kind with icon, position ("1 of 42"), previous/next (also ↑ ↓ or J K), Open as page, Close.
- **Header**: name in 20px semibold, state badge; a fact line with the three or four facts that identify the object (address, zone, FQDN, last seen); the action row with **Edit** as the primary action and the object's most common next steps ("Create rule", "Show logs"), everything else in the overflow menu (Clone, Disable, Delete).
- **Tabs**: Overview, References (with count), Activity (live data and logs), History. No separate Settings tab: editing is a mode, not a place.
- **Body** in sections separated by hairlines, each with an uppercase `caption` heading and an optional link on the right:
  - *Properties* as a two-column property list (label `fg-muted` left, value right), the way Windows property pages read;
  - *Used by* as a compact list of reference kinds with counts and a chevron, derived references marked;
  - *Traffic* or another live summary with a sparkline and one headline figure.

**View and edit.** The inspector opens in **view mode** with no form controls and no footer. **Edit** switches the same panel to edit mode: fields become `FormField`s and `ObjectPicker`s, an "Editing" badge appears next to the name, and the footer appears with "Save to change set", Cancel and the unsaved-change count. Impact of the change ("affects 2 rules, 1 port forward") is shown at the field that causes it. Esc or Cancel leaves edit mode; closing with unsaved changes asks first.

**Wizards** use the same panel: steps in the header instead of tabs, Back / Next / Create in the footer.

**Behaviour.** Focus moves into the inspector on open and back to the row on close; the open object and mode are in the URL; the panel never scrolls the list; it slides in from the right in `duration-slide` (240 ms), without motion when reduced motion is asked for (audit G1: the token decides).

**Do not**: dim or block the list, put Save buttons in view mode, nest cards inside the inspector, or show more than four tabs.

**States.** Edit, wizard, discard confirmation, loading and error are shown on the SideSheetStates card: labels above fields, at most three things in the footer (primary, Cancel, status), every other action in the header's overflow menu, the discard question in the footer, never a browser dialog.
