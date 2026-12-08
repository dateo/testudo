---
type: FAQ
title: "Can I have access to two resources at once?"
question: "Can I have access to two resources at once?"
description: "Yes: your grants are all in force at once, unless a policy makes their resources one at a time; then a later one waits, and its time starts when it comes into force."
status: draft
tags: [faq]
sources:
  - id: pam
    resource: "https://github.com/dateo/testudo/blob/main/internal/pam/pam.go"
    title: "Privileged access"
  - id: adr
    resource: "https://github.com/dateo/testudo/blob/main/docs/decisions/0045-grants-in-force-together.md"
    title: "ADR: grants in force together; exclusivity as a policy"
timestamp: "2026-12-05T23:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-05T23:00:00Z }
---

# Can I have access to two resources at once?

**Short answer:** Yes: your grants are all in force at once, unless a policy makes their resources one at a time.

Each grant opens its own resource for its own time, beside your other grants and your standing access.[^adr]

A policy can name resources that are one at a time. Then a later grant to one of them shows as *waiting*:

- it opens nothing and has no brokered session;
- the console and the app say which grant it waits for, and under which policy;
- its time does not run while it waits.

When the grant in its way ends, the waiting one comes into force with its full time and a new session.[^pam]

**Read more:** [Privileged access: several grants at once](../user/privileged-access.md#several-grants-at-once).

# Citations

- `pam`: [Privileged access](https://github.com/dateo/testudo/blob/main/internal/pam/pam.go)
- `adr`: [ADR: grants in force together](https://github.com/dateo/testudo/blob/main/docs/decisions/0045-grants-in-force-together.md)

[^pam]: Privileged access
[^adr]: ADR: grants in force together; exclusivity as a policy
