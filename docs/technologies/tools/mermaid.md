---
type: Technology
title: "Mermaid"
description: "Diagrams written as text inside the Markdown, rendered by GitHub and most viewers."
tech: other:mermaid
status: draft
tags: [documentation, diagrams]
sources:
  - id: types
    resource: "https://github.com/dateo/testudo/blob/main/docs/okf-types.md"
    title: "The concept types and conventions"
timestamp: "2026-11-27T00:00:00Z"
generated: { by: docs-agent/1, at: 2026-11-27T00:00:00Z }
---

# Mermaid

Mermaid is a text syntax for flowcharts, sequence and state diagrams that renders in the browser.

## Why Testudo uses it

A diagram next to the text it explains, changed in the same commit, and readable as text in a diff.

## How Testudo uses it

Concepts embed Mermaid blocks; the documentation check requires every diagram to come with a paragraph that says the same in words.[^types]

## Debugging

- The Mermaid live editor shows the syntax error of a block that does not render.

## Upstream

- [Mermaid](https://mermaid.js.org/)

## Facts

<!-- facts -->
<!-- /facts -->

# Citations

- `types`: [The concept types and conventions](https://github.com/dateo/testudo/blob/main/docs/okf-types.md)

[^types]: The concept types and conventions
