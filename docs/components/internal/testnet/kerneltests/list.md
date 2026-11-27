---
type: Component
title: "internal/testnet/kerneltests/list"
description: "Command list prints the module's real-kernel tests for scripts/netns-tests.sh: \"pkgs \u003cpackage\u003e ...\" on the first line and \"pattern \u003c-run pattern\u003e\" on the second; with -v, one test a line."
resource: "testudo:go/internal/testnet/kerneltests/list"
sources:
  - id: package
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/testnet/kerneltests/list/"
generated: { by: process:docgen, at: 2026-11-27T06:29:13Z }
---

# internal/testnet/kerneltests/list

## Responsibility

Command list prints the module's real-kernel tests for scripts/netns-tests.sh: "pkgs <package> ..." on the first line and "pattern <-run pattern>" on the second; with -v, one test a line.[^package]

| | |
| --- | --- |
| Package | `github.com/noahzmr/testudo/internal/testnet/kerneltests/list` |
| Files | 1 |

## Uses

- [internal/testnet/kerneltests](../kerneltests.md)

[^package]: The package in the repository
