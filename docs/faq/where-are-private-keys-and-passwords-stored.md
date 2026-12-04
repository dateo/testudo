---
type: FAQ
title: "Where are private keys and passwords stored?"
question: "Where are private keys and passwords stored?"
description: "In the node's secret store; never in the model, the logs, snapshots or the database."
status: draft
tags: [faq]
sources:
  - id: wgpeer
    resource: "https://github.com/dateo/testudo/blob/main/internal/model/entities.go"
    title: "The WireGuard peer and its preshared_ref"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Where are private keys and passwords stored?

**Short answer:** In the node's secret store; never in the model, the logs, snapshots or the database.

Private and preshared keys, password hashes, TOTP secrets and credentials live in the node's secret store. The TOTP secret of a user from a directory or identity provider is kept there by source and name, so that user needs no user object. The model holds only references to them; a WireGuard peer, for example, has `preshared_ref`, never the key.[^wgpeer] A peer's key pair is made in the browser, and its configuration is shown once.

**Read more:** [The security model](../architecture/security-model.md).

# Citations

- `wgpeer`: [The WireGuard peer and its preshared_ref](https://github.com/dateo/testudo/blob/main/internal/model/entities.go)

[^wgpeer]: The WireGuard peer and its preshared_ref
