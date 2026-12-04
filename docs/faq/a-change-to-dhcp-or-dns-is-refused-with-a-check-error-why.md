---
type: FAQ
title: "A change to DHCP or DNS is refused with a check error. Why?"
question: "A change to DHCP or DNS is refused with a check error. Why?"
description: "Usually an AppArmor profile that was not reloaded; dmesg | grep DENIED shows it."
status: draft
tags: [faq]
sources:
  - id: svcstage
    resource: "https://github.com/dateo/testudo/blob/main/internal/svcstage/stage.go"
    title: "The services stage"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# A change to DHCP or DNS is refused with a check error. Why?

**Short answer:** Usually an AppArmor profile that was not reloaded; dmesg | grep DENIED shows it.

The services stage runs each daemon's own check first. Ubuntu and Debian confine Kea, Unbound, chronyd and charon with AppArmor; Testudo adds rules to their profiles, and a profile that was not reloaded refuses the files under `/run/testudo-svc`.[^svcstage]

**Read more:** [A service's configuration check is refused](../operations/runbooks/service-check-refused.md).

# Citations

- `svcstage`: [The services stage](https://github.com/dateo/testudo/blob/main/internal/svcstage/stage.go)

[^svcstage]: The services stage
