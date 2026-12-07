---
type: Component
title: "internal/mdm"
description: "Package mdm reads device records from an MDM (docs/decisions/0044-mdm-posture.md): Microsoft Intune through Microsoft Graph, and Jamf Pro."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-07T17:16:40Z"
resource: "testudo:go/internal/mdm"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/mdm/"
generated: { by: process:docgen, at: 2026-12-07T17:16:40Z }
---

# internal/mdm

## Responsibility

Package mdm reads device records from an MDM (docs/decisions/0044-mdm-posture.md): Microsoft Intune through Microsoft Graph, and Jamf Pro.[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/mdm` |
| Files | 3 |

## Uses

- [internal/model](model.md)

## Used by

- [internal/engine](engine.md)

# Citations

- `package`: [internal/mdm/](https://github.com/dateo/testudo/blob/main/internal/mdm/)

[^package]: The package in the repository
