---
type: Component
title: "internal/services/ianagen"
description: "Command ianagen reads the IANA Service Name and Transport Protocol Port Number Registry (CSV) and writes the compact table the services package embeds: one line per TCP or UDP assignment with a name, as \"proto\u003cTAB\u003efrom\u003cTAB\u003eto\u003cTAB\u003ename\u003cTAB\u003edescription\", gzipped, with a header naming the source, the time it was read and its terms."
resource: "testudo:go/internal/services/ianagen"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/services/ianagen/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/services/ianagen

## Responsibility

Command ianagen reads the IANA Service Name and Transport Protocol Port Number Registry (CSV) and writes the compact table the services package embeds: one line per TCP or UDP assignment with a name, as "proto<TAB>from<TAB>to<TAB>name<TAB>description", gzipped, with a header naming the source, the time it was read and its terms.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/services/ianagen` |
| Files | 1 |

[^package]: The package in the repository
