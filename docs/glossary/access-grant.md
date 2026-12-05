---
type: Glossary Term
title: "Access grant"
description: "Time-limited access of a user to a resource, rendered into firewall rules for the user's devices (WireGuard peers, or their devices in the policy's zones) and removed, with its sessions, when it ends."
status: draft
tags: [glossary]
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Access grant

Time-limited access of a user to a resource, rendered into firewall rules for the user's devices (WireGuard peers, or their devices in the policy's zones) and removed, with its sessions, when it ends.

A user has one grant in force at a time: when a newer grant becomes active, the older one **waits**, with no rules and no sessions, until the newer one ends.

**Read more:** [Grant just-in-time access](../how-to/grant-just-in-time-access.md).
