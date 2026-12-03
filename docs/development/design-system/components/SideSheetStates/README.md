---
type: Design Rule
title: "SideSheetStates"
description: "The states of the inspector beside its view mode: edit, wizard, discard confirmation, loading and error, all in the same panel with the same frame."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# SideSheetStates

The states of the inspector beside its view mode: edit, wizard, discard confirmation, loading and error, all in the same panel with the same frame.

- **Edit mode**: fields are `FormField`s with the label **above** the control (never a 150px label column), grouped under uppercase section headings (General, Match, then the rest collapsed under one "Logging, schedule, limits"-style disclosure that names what is inside). Closed choices of up to four options are a segmented control (Allow / Block / Reject), not a select. Placement and impact hints sit under the field they belong to.
- **Footer** holds at most three things: the primary action, Cancel, and a status (unsaved count, step). Every other action (Sync, Detach, Clone, Disable, Delete) lives in the header's overflow menu, Delete last and red. The footer never wraps into two rows.
- **Wizard**: the step list replaces the tabs in the header (done steps `success-soft`, the current step `brand`); footer Back on the left, "Step 2 of 4" and Next on the right, "Create" on the last step. Options that create related objects are checkboxes with a one-line consequence ("Allow Internet › DMZ to web-01 on HTTPS, logged").
- **Discard confirmation** replaces the footer content in place (`danger-soft` ground): the question with the count, "Keep editing" and "Discard". Never a browser dialog, never a modal over the sheet.
- **Loading**: a skeleton in the shape of the property list for the first load; on refresh the old content stays.
- **Error**: a `banner-danger` with cause and Retry at the top of the body; the frame, title and Close stay usable.
- **Enforcement** ("not applied on this node") is a badge next to the name plus one line in the Overview, never a block prepended above the content.
- Title in `font-sans` 18–20px semibold, never the condensed face.
