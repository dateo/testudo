---
type: Design Rule
title: "WorkflowEditor"
description: "The editor of an access policy's workflow: its steps as a flow from the person to the resource, a bypass around every guarded step, settings beside the canvas, and Try it."
status: draft
tags: [development, design-system, design-rule]
timestamp: "2026-12-07T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-07T00:00:00Z }
---

# WorkflowEditor

The editor of an access policy's **workflow**
([ADR 0043](../../../../decisions/0043-access-workflows-and-device-posture.md)).
The form uses it for the field with `widget=workflow`. Its code is
`internal/web/assets/components/workflow-editor.js`.

- **A flow, top to bottom.** *Person asks*, then one node per step, then
  *Access to the resource*, joined by edges. The order is the model, so
  the nodes stay in one line.
- **Fixed ends.** **Who** is first and **Grant** is last. They cannot be
  moved, guarded or switched off.
- **Every node reads as a sentence.** It shows its title, what it checks
  (*"through oidc, local, ldap"*, *"at most 4h"*) and chips for its guard
  (*"if signed in through local, ldap"*) and for *switched off*.
- **A bypass for a guard.** A guarded step gets a dashed edge around it,
  labelled *"otherwise: skip"*. The canvas shows every path a request can
  take, while the stored workflow stays a list.
- **An otherwise branch.** A guarded step whose people outside the guard
  get another check (`else`: signed in through, second factor or
  approval) shows that check as a node of its own beside the step, on a
  bypass labelled *otherwise*. **Try it** lights it for a person the guard
  leaves out. The panel sets it under **Otherwise**.
- **Add, move, remove.** The palette under the canvas adds a step where the
  usual order puts it, with one step of each kind. To move a step, drag it,
  use its arrow buttons, or press Alt+↑ / Alt+↓ on a focused node. **Remove
  step** is in the settings.
- **Settings beside the canvas.** Clicking a node (or Enter / Space on it)
  opens its fields in the panel on the right, using the form's own widgets
  (the ObjectPicker for users, groups and zones). The panel also holds the
  guard (**Only when signed in through**) and **Switched off**. Below 900 px
  the panel moves under the canvas. **Device** and **Time** steps take no
  guard: their panel says why instead. Their sentences read like *"a
  phone with ios 17.4 or newer, screen lock; reported in the last 1h"*
  and *"mon, tue, wed, thu, fri, 08:00–18:00 (Europe/Berlin), closed on
  the days of office-de-by"* when the time step names a holiday calendar.
- **Try it.** Choose a person and run the workflow, saved or not, against the
  live model (`POST /api/v1/access-policies/try`). Nodes are outlined pass
  (green), pending (amber) or fail (red); skipped and switched-off nodes
  fade. A device step that Try it cannot judge (no posture store on the
  node) is outlined green and dashed: the packet filter checks it per
  phone. The edges and the bypass on the person's path light up, and a line
  under the canvas says the verdict. Nothing is granted.
- **Errors on their node.** A server error for `steps[n]…` outlines node *n*
  in red and shows the message under the field.

Tokens only: borders, `--brand` for the selection, `--success`, `--warning`
and `--danger` for Try it, and `--fg-subtle` for the bypass.
