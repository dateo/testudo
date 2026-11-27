---
type: Technology
title: "Bubble Tea and Lip Gloss"
description: "The terminal UI: Bubble Tea's update loop, Lip Gloss's styles and the ANSI helpers."
tech: go:github.com/charmbracelet/bubbletea, go:github.com/charmbracelet/lipgloss, go:github.com/charmbracelet/x/ansi
status: draft
tags: [tui]
sources:
  - id: tui
    resource: "https://github.com/noahzmr/testudo/blob/main/internal/tui/"
    title: "The terminal UI"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Bubble Tea and Lip Gloss

Bubble Tea is a Go framework for terminal applications in the Elm architecture (model, update, view); Lip Gloss styles terminal text; x/ansi measures and cuts strings with escape codes.

## Why Testudo uses it

Testudo is terminal-native. Bubble Tea keeps rendering off the event path, so a slow view never blocks the collectors.

## How Testudo uses it

Every tab of the TUI is a Bubble Tea model fed by the engine's events.[^tui] See [the TUI](../../features/tui.md).

## Debugging

- A garbled screen: the terminal's `TERM` and its UTF-8 support.

## Upstream

- [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- [Lip Gloss](https://github.com/charmbracelet/lipgloss)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `github.com/charmbracelet/bubbletea` | v1.3.10 | MIT | `go.mod` |
| `github.com/charmbracelet/lipgloss` | v1.1.0 | MIT | `go.mod` |
| `github.com/charmbracelet/x/ansi` | v0.10.1 | MIT | `go.mod` |

This table is written by `make docs` from the repository.
<!-- /facts -->

[^tui]: The terminal UI
