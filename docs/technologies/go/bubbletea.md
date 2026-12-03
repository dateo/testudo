---
type: Technology
title: "Bubble Tea, Bubbles and Lip Gloss"
description: "The terminal UI: Bubble Tea's update loop, the Bubbles components, Lip Gloss's styles and the ANSI helpers."
tech: go:github.com/charmbracelet/bubbletea, go:github.com/charmbracelet/bubbles, go:github.com/charmbracelet/lipgloss, go:github.com/charmbracelet/x/ansi, go:github.com/muesli/termenv
status: draft
tags: [tui]
sources:
  - id: tui
    resource: "https://github.com/dateo/testudo/blob/main/internal/tui/"
    title: "The terminal UI"
  - id: console
    resource: "https://github.com/dateo/testudo/blob/main/internal/setupconsole/ui.go"
    title: "The setup console's screen"
timestamp: "2026-11-27T12:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T12:00:00Z }
---

# Bubble Tea, Bubbles and Lip Gloss

Bubble Tea is a Go framework for terminal applications in the Elm architecture (model, update, view); Bubbles are its components (table, text input, spinner, help); Lip Gloss styles terminal text; x/ansi measures and cuts strings with escape codes; termenv knows which colours a terminal has.

## Why Testudo uses it

Testudo is terminal-native. Bubble Tea keeps rendering off the event path, so a slow view never blocks the collectors.

## How Testudo uses it

Every tab of the TUI is a Bubble Tea model fed by the engine's events.[^tui] See [the TUI](../../features/tui.md).

The appliance's setup console ([testudo console](../../cli/console.md)) is one Bubble Tea model built from Bubbles: the ports in a table, the address and break-glass prompts in a text input, a spinner while an action runs, the keys in the help line.[^console] It runs on the Linux console of the box (tty1), so it keeps to that console's 16 colours (`termenv.ANSI`, whatever `TERM` says) and to the characters of its built-in font, code page 437: single-line box drawing, no rounded corners, no ellipsis, a `|/-\` spinner.

## Debugging

- A garbled screen: the terminal's `TERM` and its UTF-8 support.
- Odd characters on the box's screen: a glyph outside code page 437 (the Linux console's built-in font has no others).

## Upstream

- [Bubble Tea](https://github.com/charmbracelet/bubbletea)
- [Bubbles](https://github.com/charmbracelet/bubbles)
- [Lip Gloss](https://github.com/charmbracelet/lipgloss)

## Facts

<!-- facts -->
| Dependency | Version | Licence | Declared in |
| --- | --- | --- | --- |
| `github.com/charmbracelet/bubbletea` | v1.3.10 | MIT | `go.mod` |
| `github.com/charmbracelet/bubbles` | v1.0.0 | MIT | `go.mod` |
| `github.com/charmbracelet/lipgloss` | v1.1.0 | MIT | `go.mod` |
| `github.com/charmbracelet/x/ansi` | v0.11.6 | MIT | `go.mod` |
| `github.com/muesli/termenv` | v0.16.0 | MIT | `go.mod` |

This table is written by `make docs` from the repository.
<!-- /facts -->

# Citations

- `tui`: [The terminal UI](https://github.com/dateo/testudo/blob/main/internal/tui/)
- `console`: [The setup console's screen](https://github.com/dateo/testudo/blob/main/internal/setupconsole/ui.go)

[^tui]: The terminal UI
[^console]: The setup console's screen
