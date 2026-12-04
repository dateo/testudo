---
type: Technology
title: "YAML (gopkg.in/yaml.v3)"
description: "YAML for Traefik's configuration, netplan files, the golden test cases and the documentation's frontmatter."
tech: go:gopkg.in/yaml.v3
status: draft
tags: [yaml]
sources:
  - id: lbrender
    resource: "https://github.com/dateo/testudo/blob/main/internal/lbrender/render.go"
    title: "The load-balancer renderer"
  - id: docgen
    resource: "https://github.com/dateo/testudo/blob/main/internal/docgen/docgen.go"
    title: "The documentation tool"
timestamp: "2026-12-04T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-12-04T00:00:00Z }
---

# YAML (gopkg.in/yaml.v3)

yaml.v3 encodes and decodes YAML in Go.

## Why Testudo uses it

Traefik and netplan read YAML; the documentation bundle's frontmatter is YAML.

## How Testudo uses it

The load-balancer renderer writes Traefik's files with it; docgen reads every concept's frontmatter with it, through `internal/okf`.[^lbrender][^docgen]

## Debugging

- A Traefik file that does not load: Traefik's log names the line.

## Upstream

- [go-yaml](https://github.com/go-yaml/yaml)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `gopkg.in/yaml.v3` | v3.0.1 | Apache-2.0 | `go.mod` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `lbrender`: [The load-balancer renderer](https://github.com/dateo/testudo/blob/main/internal/lbrender/render.go)
- `docgen`: [The documentation tool](https://github.com/dateo/testudo/blob/main/internal/docgen/docgen.go)

[^lbrender]: The load-balancer renderer
[^docgen]: The documentation tool
