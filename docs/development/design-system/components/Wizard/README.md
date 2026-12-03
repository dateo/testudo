---
type: Design Rule
title: "Wizard"
description: "A guided task that creates several related objects in one change set: it starts where the task begins, runs inside the SideSheet, shows everything it will create, and ends with links to the result."
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T10:57:35Z"
generated: { by: docs-agent/1, at: 2026-11-24T10:57:35Z }
---

# Wizard

A guided task that creates several related objects in one change set: it starts where the task begins, runs inside the SideSheet, shows everything it will create, and ends with links to the result.

**Entry points**, never a global "Wizards" button: the split part of the page's "New …" button (blank first, guided options below a separator, each with a one-line consequence), the empty state of the list, the row menu of the object it starts from ("Publish this server" on a host), and the command palette. Starting from a row prefills everything known about it.

**Steps.** Three to five, named by noun (Server, Access, Certificate, Review), shown as a stepper in the sheet header: done steps green with a check, the current one `brand`, the rest neutral. Done steps are clickable to go back; later steps are not. Each step asks one question in its first line ("Who may reach web-01 over HTTPS?").

**Inside a step**: FormFields with labels above, ObjectPickers that offer existing objects first, defaults derived from what is known (subnet, zone, gateway), and checkboxes for related objects with their consequence in one line ("Create the matching firewall rule: Allow Internet › DMZ to web-01 on HTTPS, logged"). Validation per step; Next stays enabled and lands on the first problem.

**Review step** (always last): every object as a row with icon, kind, name, its key facts and a **New** or **Reused** tag, then the diff of the change set, and the count in the footer ("3 new · 1 reused"). The primary action names what happens: "Create and apply".

**End.** A success state with what is now true ("web-01 is reachable from the internet"), where and when it was applied, the confirm countdown for connectivity-affecting changes, and links to each created object plus the obvious next check (Diagnose). Failure shows which object failed at which stage and keeps the wizard's input.

**Footer**: Back on the left, step count and Next on the right; Cancel asks before discarding entered data (footer confirmation, see SideSheetStates).

**Laws**: Goal-gradient (visible progress), Hick (one question per step), Tesler (system derives defaults), Peak-End (clear result), Zeigarnik (an abandoned wizard is offered again from the activity centre with its input kept).
