---
type: FAQ
title: "Where are the logs of the managed daemons?"
question: "Where are the logs of the managed daemons?"
description: "journalctl -u testudo for Testudo; the services under /var/lib/testudo/services, HA under /var/lib/testudo/ha."
status: draft
tags: [faq]
sources:
  - id: svcstage
    resource: "https://github.com/dateo/testudo/blob/main/internal/svcstage/stage.go"
    title: "The services stage"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Where are the logs of the managed daemons?

**Short answer:** journalctl -u testudo for Testudo; the services under /var/lib/testudo/services, HA under /var/lib/testudo/ha.

Testudo and its helper log to the journal (`journalctl -u testudo`). The services' logs are `/var/lib/testudo/services/<daemon>.log`, the HA daemons' in `/var/lib/testudo/ha`, strongSwan's in `/var/lib/testudo/ipsec/charon.log`, Suricata's in `journalctl -u testudo-ips` and `/var/lib/testudo/ips/eve.json`.[^svcstage]

**Read more:** [The managed daemons](../architecture/daemons.md).

# Citations

- `svcstage`: [The services stage](https://github.com/dateo/testudo/blob/main/internal/svcstage/stage.go)

[^svcstage]: The services stage
