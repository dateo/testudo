---
type: FAQ
title: "Can I edit the nftables rules by hand?"
question: "Can I edit the nftables rules by hand?"
description: "No: the table inet testudo is rendered from the model, and hand edits are removed by the drift check."
status: draft
tags: [faq]
sources:
  - id: fwstage
    resource: "https://github.com/dateo/testudo/blob/main/internal/fwstage/stage.go"
    title: "The firewall stage"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Can I edit the nftables rules by hand?

**Short answer:** No: the table inet testudo is rendered from the model, and hand edits are removed by the drift check.

Nothing mutates nftables behind the model. The firewall stage checks the kernel every 30 seconds and loads the model's table again when it differs, so a rule added to `inet testudo` by hand disappears.[^fwstage] Put the rule into the model, or let another tool use a table of its own.

**Read more:** [The kernel drifted from the model](../operations/runbooks/firewall-drift.md).

# Citations

- `fwstage`: [The firewall stage](https://github.com/dateo/testudo/blob/main/internal/fwstage/stage.go)

[^fwstage]: The firewall stage
