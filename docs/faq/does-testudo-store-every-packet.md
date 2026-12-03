---
type: FAQ
title: "Does Testudo store every packet?"
question: "Does Testudo store every packet?"
description: "No: it stores flows and captures packets only on purpose, around an incident."
status: draft
tags: [faq]
sources:
  - id: tcpdump
    resource: "https://github.com/dateo/testudo/blob/main/internal/capture/tcpdump.go"
    title: "Running tcpdump"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Does Testudo store every packet?

**Short answer:** No: it stores flows and captures packets only on purpose, around an incident.

Testudo keeps flows (who talked to whom, how much, when), metrics and events, and writes packet captures only when an operator or an incident asks for one, limited in size.[^tcpdump]

**Read more:** [Flows](../explanations/flows.md).

# Citations

- `tcpdump`: [Running tcpdump](https://github.com/dateo/testudo/blob/main/internal/capture/tcpdump.go)

[^tcpdump]: Running tcpdump
