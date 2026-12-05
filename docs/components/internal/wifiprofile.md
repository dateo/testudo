---
type: Component
title: "internal/wifiprofile"
description: "Package wifiprofile builds what devices need to join an Enterprise Wi-Fi network of the model (docs/decisions/0037-wifi-access-point.md W13, W14)."
tags: [components, go, internal]
status: stable
timestamp: "2026-12-05T19:08:11Z"
resource: "testudo:go/internal/wifiprofile"
sources:
  - id: package
    resource: "https://github.com/dateo/testudo/blob/main/internal/wifiprofile/"
generated: { by: process:docgen, at: 2026-12-05T19:08:11Z }
---

# internal/wifiprofile

## Responsibility

Package wifiprofile builds what devices need to join an Enterprise Wi-Fi network of the model (docs/decisions/0037-wifi-access-point.md W13, W14).[^package]

| | |
| --- | --- |
| Package | `github.com/dateo/testudo/internal/wifiprofile` |
| Files | 1 |

## Uses

- [internal/confstore](confstore.md)
- [internal/model](model.md)
- [internal/nac](nac.md)

## Used by

- [internal/confapi](confapi.md)
- [internal/engine](engine.md)
- [internal/web](web.md)

## Technologies

- [go-pkcs12](../../technologies/go/go-pkcs12.md)

# Citations

- `package`: [internal/wifiprofile/](https://github.com/dateo/testudo/blob/main/internal/wifiprofile/)

[^package]: The package in the repository
