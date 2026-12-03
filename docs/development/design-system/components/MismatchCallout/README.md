---
type: Design Rule
title: "MismatchCallout"
description: "Where a device and Testudo disagree, said once and plainly: both sides (\"DESKTOP-7Q2K is a Clients host\" / \"the port now puts it in VLAN 30\"), the consequence (\"so the Clients rules no longer apply\"), and actions: a fix of Testudo's…"
status: stable
tags: [development, design-system, design-rule]
timestamp: "2026-11-24T13:25:16Z"
generated: { by: docs-agent/1, at: 2026-11-24T13:25:16Z }
---

# MismatchCallout

Where a device and Testudo disagree, said once and plainly: **both sides** ("DESKTOP-7Q2K is a Clients host" / "the port now puts it in VLAN 30"), **the consequence** ("so the Clients rules no longer apply"), and **actions**: a fix of Testudo's side (Update the host, Create a segment), the command to copy for the device (Testudo never sends it), and "Mark as intended". `warning` ground; `danger` when traffic is cut.
