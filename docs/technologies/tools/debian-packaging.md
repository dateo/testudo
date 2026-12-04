---
type: Technology
title: "Debian packaging"
description: "The .deb packages Testudo ships: testudo and testudo-radius, with their dependencies, systemd units and AppArmor profiles."
tech: other:debian-packaging
status: draft
tags: [packaging]
sources:
  - id: control
    resource: "https://github.com/dateo/testudo/blob/main/packaging/debian/control.in"
    title: "The package's control file"
  - id: build
    resource: "https://github.com/dateo/testudo/blob/main/scripts/build-deb.sh"
    title: "Building the package"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# Debian packaging

Debian packages carry files, dependencies and install scripts; `dpkg-deb` builds them.

## Why Testudo uses it

Debian and Ubuntu are the platforms; their package manager installs the daemons Testudo manages and keeps them updated.

## How Testudo uses it

`scripts/build-deb.sh` builds the binary and the package from `packaging/debian`; the control file's Depends, Recommends and Suggests are the daemons of this section.[^control][^build] The package's copyright file is `NOTICE` followed by the Apache-2.0 text of `LICENSE`; `/usr/share/doc/testudo` also holds the README, `NOTICE`, `TRADEMARKS.md` and the operating guide and how-tos.[^build] See [operating Testudo](../../operations/operating-testudo.md).

## Debugging

- `dpkg -I dist/testudo_*.deb` shows the control data; `dpkg -L testudo` what an installed package put where.

## Upstream

- [Debian Policy](https://www.debian.org/doc/debian-policy/)

## Facts

<!-- facts -->
<!-- /facts -->

# Citations

- `control`: [The package's control file](https://github.com/dateo/testudo/blob/main/packaging/debian/control.in)
- `build`: [Building the package](https://github.com/dateo/testudo/blob/main/scripts/build-deb.sh)

[^control]: The package's control file
[^build]: Building the package
