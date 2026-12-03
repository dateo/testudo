---
type: FAQ
title: "Which operating systems does Testudo run on?"
question: "Which operating systems does Testudo run on?"
description: "Debian and Ubuntu with systemd and nftables; the package is built and tested on Debian 12 amd64."
status: draft
tags: [faq]
sources:
  - id: control
    resource: "https://github.com/dateo/testudo/blob/main/packaging/debian/control.in"
    title: "The package's control file"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Which operating systems does Testudo run on?

**Short answer:** Debian and Ubuntu with systemd and nftables; the package is built and tested on Debian 12 amd64.

Testudo is packaged as a .deb for Debian and Ubuntu with systemd and nftables; it is built and tested on Debian 12 (amd64).[^control] Fedora, Arch Linux and openSUSE may come later.

**Read more:** [Install Testudo](../operations/install.md).

# Citations

- `control`: [The package's control file](https://github.com/dateo/testudo/blob/main/packaging/debian/control.in)

[^control]: The package's control file
